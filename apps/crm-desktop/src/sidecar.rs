//! Caller Whale's Skip Tracing service (service/ at the repository root, Python) as a managed child process speaking JSON lines on stdin/stdout,
//! the same bridge as Caller Whale's own desktop host (Caller Whale's own src-tauri/src/sidecar.rs), cut down to the commands the CRM sends.

use serde_json::{json, Value};
use std::io::{BufRead, BufReader, Write};
use std::path::{Path, PathBuf};
use std::process::{Child, ChildStdin, Command, Stdio};
use std::sync::mpsc::{self, Receiver, RecvTimeoutError};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Mutex;
use std::time::{Duration, Instant};

/// Long work runs as a job and answers at once; a service silent for this long is hung.
const ANSWER_WITHIN: Duration = Duration::from_secs(180);

/// How long the engine gets to finish and tidy up once its input is closed, before it is killed.
const EXIT_WITHIN: Duration = Duration::from_secs(5);

/// The only commands the CRM's Skip Tracing page sends. Anything else (opening arbitrary folders, importing files by
/// path, deleting lists) stays out of reach of the window.
pub const ALLOWED: &[&str] = &[
    "health.check",
    "project.open_workspace",
    "dataset.import_content",
    "job.get",
    "job.cancel",
    "skiptrace.suggest",
    "skiptrace.statuses",
    "skiptrace.save_settings",
    "skiptrace.scan",
    "skiptrace.review",
    "skiptrace.apply",
    "skiptrace.repeats",
    "geo.zip_centres",
    "geo.locate",
    "geo.located",
    "skiptrace.model_status",
];

pub struct Sidecar {
    child: Child,
    stdin: Option<ChildStdin>,
    lines: Receiver<std::io::Result<String>>,
    next_id: u64,
    /// Set when a request got no answer in time: a hung engine is still inside that request, so it is killed at once rather than
    /// given EXIT_WITHIN, in which it could still finish work the caller was told had failed (and would retry).
    hung: bool,
}

impl Sidecar {
    /// Stops the engine. Its input is closed first, so it ends its read loop and exits by itself: the packaged engine is a one-file
    /// executable that unpacks itself into a temporary folder and runs a second process from it, and only an engine that exits by
    /// itself removes that folder and lets go of its executable. Killing it outright leaves both behind (hundreds of megabytes on
    /// every restart, and an executable the updater cannot replace). An engine still running after EXIT_WITHIN is killed.
    pub fn stop(&mut self) {
        drop(self.stdin.take());
        let deadline = Instant::now() + EXIT_WITHIN;
        while Instant::now() < deadline {
            match self.child.try_wait() {
                Ok(Some(_)) => return,
                Ok(None) => std::thread::sleep(Duration::from_millis(50)),
                Err(_) => break,
            }
        }
        self.kill();
    }

    /// Kills the engine and every process it started: the one-file executable's unpacked second process outlives a kill of the
    /// first alone, and keeps the executable and its folder in use.
    pub fn kill(&mut self) {
        let pid = self.child.id().to_string();
        #[cfg(windows)]
        {
            use std::os::windows::process::CommandExt;
            const CREATE_NO_WINDOW: u32 = 0x0800_0000;
            let _ = Command::new("taskkill").args(["/PID", &pid, "/T", "/F"]).creation_flags(CREATE_NO_WINDOW).status();
        }
        #[cfg(unix)]
        {
            // The engine leads its own process group (see spawn), so the group's id is its own.
            let _ = Command::new("kill").args(["-KILL", "--", &format!("-{pid}")]).status();
        }
        let _ = self.child.kill();
        let _ = self.child.wait();
    }
}

#[derive(Default)]
pub struct ServiceBridge {
    pub process: Mutex<Option<Sidecar>>,
    /// Bundled resource directory in packaged builds; `None` in development.
    pub resources: Mutex<Option<PathBuf>>,
    /// Set while an update installs: the engine stays stopped, so the installer can replace its executable.
    pub updating: AtomicBool,
}

impl ServiceBridge {
    /// Stops the engine for an update and keeps it stopped until `resume` (the update failed) or the app restarts.
    pub fn hold_for_update(&self) -> Result<(), String> {
        self.updating.store(true, Ordering::SeqCst);
        if let Some(mut process) = self.process.lock().map_err(|_| "The engine is busy")?.take() {
            process.stop();
        }
        Ok(())
    }

    pub fn resume(&self) {
        self.updating.store(false, Ordering::SeqCst);
    }
}

/// The service folder in development: `CALLERWHALE_SERVICE_ROOT`, else `engines/skip-engine`.
fn service_root() -> PathBuf {
    std::env::var_os("CALLERWHALE_SERVICE_ROOT")
        .map(PathBuf::from)
        .unwrap_or_else(|| PathBuf::from(concat!(env!("CARGO_MANIFEST_DIR"), "/../../engines/skip-engine")))
}

fn service_executable(resources: &Path) -> PathBuf {
    resources.join("service").join(if cfg!(windows) { "callerwhale-service.exe" } else { "callerwhale-service" })
}

const MISSING: &str = "The Skip Tracing engine is missing from this installation. Reinstall Caller Whale.";

pub fn spawn(resources: Option<&Path>) -> Result<Sidecar, String> {
    let mut command = match resources {
        // A packaged app runs only its bundled engine: never a source checkout or a Python named by the environment.
        Some(resources) => {
            let executable = service_executable(resources);
            if !executable.is_file() {
                return Err(MISSING.into());
            }
            let mut command = Command::new(executable);
            command.arg("--resources").arg(resources).current_dir(resources);
            command
        }
        // Only a development build runs the engine from a source checkout. A release build without its bundled engine (or whose
        // bundle could not be found) reports it missing.
        None if !cfg!(debug_assertions) => return Err(MISSING.into()),
        None => {
            let root = service_root().canonicalize().map_err(|e| format!("Caller Whale's Skip Tracing service was not found: {e}"))?;
            let python = std::env::var("CALLERWHALE_PYTHON").unwrap_or_else(|_| "python".into());
            let mut command = Command::new(python);
            command.args(["-m", "callerwhale_service.server", "--resources"]).arg(&root).env("PYTHONPATH", &root).current_dir(&root);
            command
        }
    };
    command.env("PYTHONUTF8", "1").stdin(Stdio::piped()).stdout(Stdio::piped()).stderr(Stdio::inherit());
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        const CREATE_NO_WINDOW: u32 = 0x0800_0000;
        command.creation_flags(CREATE_NO_WINDOW);
    }
    #[cfg(unix)]
    {
        use std::os::unix::process::CommandExt;
        command.process_group(0);
    }
    let mut child = command.spawn().map_err(|e| format!("Could not start the Skip Tracing engine: {e}. Install Python 3.11+ or set CALLERWHALE_PYTHON."))?;
    let stdin = child.stdin.take().ok_or("service stdin unavailable")?;
    let stdout = BufReader::new(child.stdout.take().ok_or("service stdout unavailable")?);
    let (sender, lines) = mpsc::channel();
    std::thread::spawn(move || {
        for line in stdout.lines() {
            if sender.send(line).is_err() {
                break;
            }
        }
    });
    Ok(Sidecar { child, stdin: Some(stdin), lines, next_id: 0, hung: false })
}

const UPDATING: &str = "Caller Whale is installing an update. Skip Tracing is back once it restarts.";

pub fn is_allowed(command: &str) -> bool {
    ALLOWED.contains(&command)
}

fn roundtrip(sidecar: &mut Sidecar, command: &str, payload: &Value) -> Result<Value, String> {
    sidecar.next_id += 1;
    let request = json!({ "id": sidecar.next_id, "schema_version": 1, "command": command, "payload": payload });
    let stdin = sidecar.stdin.as_mut().ok_or("The Skip Tracing engine is stopping")?;
    writeln!(stdin, "{request}").map_err(|e| e.to_string())?;
    stdin.flush().map_err(|e| e.to_string())?;
    let line = match sidecar.lines.recv_timeout(ANSWER_WITHIN) {
        Ok(line) => line.map_err(|e| e.to_string())?,
        Err(RecvTimeoutError::Timeout) => {
            sidecar.hung = true;
            return Err("The Skip Tracing engine did not answer in time, so it was restarted. Try again.".into());
        }
        Err(RecvTimeoutError::Disconnected) => return Err("The Skip Tracing engine stopped unexpectedly".into()),
    };
    let response: Value = serde_json::from_str(&line).map_err(|e| format!("Invalid service response: {e}"))?;
    if response.get("id").and_then(Value::as_u64) != Some(sidecar.next_id) {
        return Err("Service response did not match the request".into());
    }
    Ok(response)
}

pub fn call(bridge: &ServiceBridge, command: &str, payload: Value) -> Result<Value, String> {
    if !is_allowed(command) {
        return Err("That command is not available to the CRM".into());
    }
    if !payload.is_object() {
        return Err("Command payload must be an object".into());
    }
    let resources = bridge.resources.lock().map_err(|_| "service bridge poisoned")?.clone();
    let mut guard = bridge.process.lock().map_err(|_| "service bridge poisoned")?;
    // Checked under the lock, so a call that was waiting while an update stopped the engine does not start it again.
    if bridge.updating.load(Ordering::SeqCst) {
        return Err(UPDATING.into());
    }
    if guard.is_none() {
        *guard = Some(spawn(resources.as_deref())?);
    }
    let result = roundtrip(guard.as_mut().expect("sidecar present"), command, &payload);
    if result.is_err() {
        // Drop a broken process; the next call restarts it and durable job state is recovered from SQLite.
        if let Some(mut dead) = guard.take() {
            if dead.hung {
                dead.kill();
            } else {
                dead.stop();
            }
        }
    }
    result
}

#[tauri::command(async)]
pub fn service_call(bridge: tauri::State<'_, ServiceBridge>, command: String, payload: Option<Value>) -> Result<Value, String> {
    call(&bridge, &command, payload.unwrap_or_else(|| json!({})))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_skip_tracing_commands_pass() {
        assert!(is_allowed("skiptrace.scan"));
        assert!(is_allowed("project.open_workspace"));
        assert!(!is_allowed("project.open"));
        assert!(!is_allowed("dataset.import"));
        assert!(!is_allowed("dataset.delete"));
        assert!(!is_allowed("../etc.passwd"));
    }

    /// DAT-07 review: stopping the engine closes its input and lets it exit by itself (which is what lets the packaged one-file engine
    /// remove its unpacked folder), and kills only an engine that does not.
    #[test]
    fn stopping_lets_the_engine_exit_by_itself() {
        let bridge = ServiceBridge::default();
        call(&bridge, "health.check", json!({})).expect("python service starts");
        let mut sidecar = bridge.process.lock().unwrap().take().expect("running");
        let started = Instant::now();
        sidecar.stop();
        let status = sidecar.child.try_wait().expect("status").expect("exited");
        assert!(status.success(), "the engine should end by itself when its input closes, not be killed: {status:?}");
        assert!(started.elapsed() < EXIT_WITHIN, "it should not have needed the kill");
    }

    /// DAT-07 review: once an update has stopped the engine, no call starts it again until the update is given up.
    #[test]
    fn an_update_keeps_the_engine_stopped() {
        let bridge = ServiceBridge::default();
        call(&bridge, "health.check", json!({})).expect("python service starts");
        bridge.hold_for_update().unwrap();
        assert!(bridge.process.lock().unwrap().is_none());
        let error = call(&bridge, "health.check", json!({})).err().expect("refused while updating");
        assert!(error.contains("installing an update"), "{error}");
        assert!(bridge.process.lock().unwrap().is_none(), "the engine must not be started again");
        bridge.resume();
        call(&bridge, "health.check", json!({})).expect("back after the update is given up");
        bridge.process.lock().unwrap().take().unwrap().stop();
    }

    /// DAT-07 review: a kill ends the processes the engine started too, not only the engine.
    #[cfg(unix)]
    #[test]
    fn killing_the_engine_ends_what_it_started() {
        let bridge = ServiceBridge::default();
        call(&bridge, "health.check", json!({})).expect("python service starts");
        let mut sidecar = bridge.process.lock().unwrap().take().expect("running");
        let pid = sidecar.child.id();
        // A process in the engine's group that ignores its input, as the one-file executable's second process does.
        let worker = Command::new("python3")
            .args(["-c", "import os,sys,time; os.setpgid(0, int(sys.argv[1])); print(os.getpid(), flush=True); time.sleep(30)", &pid.to_string()])
            .stdout(Stdio::piped())
            .spawn()
            .expect("worker");
        let mut out = String::new();
        BufReader::new(worker.stdout.unwrap()).read_line(&mut out).unwrap();
        let worker_pid = out.trim().to_string();
        assert!(!worker_pid.is_empty(), "the worker could not join the engine's process group: the engine must lead its own");
        sidecar.kill();
        std::thread::sleep(Duration::from_millis(200));
        let alive = Command::new("kill").args(["-0", &worker_pid]).status().unwrap().success();
        let state = std::fs::read_to_string(format!("/proc/{worker_pid}/stat")).unwrap_or_default();
        assert!(!alive || state.contains(") Z"), "a process in the engine's group outlived the kill");
    }

    #[test]
    fn a_packaged_app_runs_only_its_bundled_engine() {
        let empty = std::env::temp_dir().join(format!("cw-no-engine-{}", std::process::id()));
        std::fs::create_dir_all(empty.join("service")).unwrap();
        let error = spawn(Some(&empty)).err().expect("no fallback to a source checkout");
        assert!(error.contains("missing from this installation"), "{error}");
        let _ = std::fs::remove_dir_all(&empty);
    }

    #[test]
    fn the_engine_answers_through_the_bridge() {
        let bridge = ServiceBridge::default();
        let answer = call(&bridge, "health.check", json!({})).expect("python service starts");
        assert_eq!(answer["ok"], json!(true));
        assert!(call(&bridge, "project.open", json!({ "path": "C:/" })).is_err());
        assert!(call(&bridge, "health.check", json!([])).is_err());
    }
}
