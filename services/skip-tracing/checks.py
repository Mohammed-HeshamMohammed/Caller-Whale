"""One Skip Tracing check of a CRM list (DAT-11): read the whole list, run the engine, keep the results until they are saved.

The engine is the desktop app's own (engines/skip-engine), run as a process of its own for each check, with a folder of its own that is
removed afterwards: two agencies' leads are never in one process or one database, and a check that goes wrong takes nothing with it.
What the page does for a check on the desktop (apps/crm/src/engine.ts: engineConfig, crmVerdict, checkRepeats) is done here in Python;
change both together.
"""
from __future__ import annotations

import csv
import json
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import uuid
import zipfile
from pathlib import Path

import parts

# In the image the engine sits beside this file (Dockerfile); in the repository it is engines/skip-engine.
HERE = Path(__file__).resolve().parent
ENGINE = Path(os.environ.get("SKIP_ENGINE_ROOT") or (HERE / "engine" if (HERE / "engine").is_dir() else HERE.parents[1] / "engines" / "skip-engine"))
MAX_LEADS = int(os.environ.get("MAX_LEADS", "500000"))
PART_LEADS = int(os.environ.get("PART_LEADS", "25000"))  # checked together; a longer list is checked in parts (parts.py)
MAX_SECONDS = 1800  # a step of a part that takes longer than this is stopped
PAGE = 1000
SAVE_BATCH = 200
OPEN = ("queued", "reading", "checking")  # not finished yet
BLOCKED = "Do not call"

OUTCOMES = ("wrong_number", "wrong_person", "disconnected", "do_not_call", "reached", "voicemail", "no_answer")  # call_events.meaning
REGIONS = ("US", "CA", "GB")
# The files a person may bring to a check, and how big each kind may be once unzipped. A registry number takes the engine 4 bytes while
# it reads the file; the container has 2 GB.
EVIDENCE = {"dnc_registry": 500 << 20, "nanpa_blocks": 100 << 20}
EVIDENCE_KEPT = ("dnc-registry", "nanpa-blocks.json")  # what the engine keeps of them, under its app data folder


class CheckError(Exception):
    """A check that could not finish, with a sentence for the person."""


class Cancelled(Exception):
    pass


def text(value: object) -> str:
    return "" if value is None else str(value).strip()


def _other_phones(lead: dict) -> list[str]:
    return [text(item.get("number")) for item in (lead.get("contacts") or {}).get("phones") or [] if item.get("number") and item.get("number") != lead.get("phone")]


def _owner(n: int):
    return lambda lead: (((lead.get("contacts") or {}).get("owners") or []) + [""] * 4)[n]


def _phone(n: int):
    return lambda lead: (_other_phones(lead) + [""] * 5)[n]


def _property(field: str):
    return lambda lead: (lead.get("property") or {}).get(field)


def _detail(field: str):
    return lambda lead: ((lead.get("property") or {}).get("details") or {}).get(field)


# The same headings as apps/crm/src/remote/lead-list.ts, for the columns a check reads.
COLUMNS = [
    ("Owner name", lambda lead: _owner(0)(lead) or lead.get("name")),
    *[(f"Owner {n} full name", _owner(n - 1)) for n in (2, 3, 4)],
    ("Phone", lambda lead: lead.get("phone")),
    *[(f"Phone {n}", _phone(n - 2)) for n in (2, 3, 4, 5, 6)],
    ("Email", lambda lead: lead.get("email")),
    ("Property address", _property("address")),
    ("Unit", _property("unit")),
    ("City", _property("city")),
    ("State", _property("region")),
    ("ZIP", _property("postal_code")),
    ("Country", _property("country")),
    ("County", _detail("county")),
    ("Parcel number", _property("parcel")),
    ("Owner occupied", _detail("owner_occupied")),
    ("Vacant", _detail("vacancy")),
    # What calling the lead's own number came to, as the CRM recorded it; a lead marked do not call says so whatever its last call was.
    ("Call outcome", lambda lead: "do_not_call" if lead.get("do_not_call") else (lead.get("last_call") or {}).get("meaning")),
    ("Call date", lambda lead: (lead.get("last_call") or {}).get("on")),
]
PHONES = ["Phone", "Phone 2", "Phone 3", "Phone 4", "Phone 5", "Phone 6"]
ROLES = {"name_column": "Owner name", "address_column": "Property address", "city_column": "City", "state_column": "State", "zip_column": "ZIP",
         "parcel_column": "Parcel number", "owner_occupied_column": "Owner occupied", "vacant_column": "Vacant"}


def row_of(lead: dict) -> list[str]:
    return [text(value(lead)) for _, value in COLUMNS]


def engine_config(suggested: dict, filled: set[str], region: str, duplicates: bool, outcomes: bool) -> dict:
    """engineConfig of engine.ts for a list of CRM leads: every number is the lead's own, whoever else owns the property."""
    phones = [column for column in PHONES if column in filled]
    config = {**suggested, "phone_columns": phones, "region": region, "find_duplicates": duplicates,
              **{role: column if column in filled else None for role, column in ROLES.items()},
              "first_name_column": None, "last_name_column": None, "phone_owner_map": {column: 0 for column in phones}, "outcome": None, "call_date_column": None}
    if outcomes and "Phone" in phones and "Call outcome" in filled:
        config["outcome"] = {"column": "Call outcome", "called_column": phones[0], "map": {kind: [kind] for kind in OUTCOMES}}
        config["call_date_column"] = "Call date" if "Call date" in filled else None  # without it every answer would need a look
    return config


def crm_verdict(raw: dict) -> str:
    """crmVerdict of engine.ts: blocked numbers stay blocked; a repeat is only named when nothing blocks it."""
    why = "; ".join(str(value or "") for key, value in raw.items() if key.endswith(" (why)"))
    if not any(value for key, value in raw.items() if key.endswith(" (verdict)")):
        return "No phone"
    best, status = raw.get("Best phone"), str(raw.get("Duplicate status") or "")
    evidence = (str(raw.get("Best phone permission") or "") + " " + why).lower()
    if not best:
        return BLOCKED if "do not call" in evidence or "dnc" in evidence else "Wrong number"
    if status.startswith(("Duplicate", "Possible")):
        return "Possible duplicate"
    if raw.get("Best phone verdict") == "corroborated" and not raw.get("Phone evidence warnings"):
        return "Ready to call"
    if raw.get("Best phone verdict") == "suspicious" or raw.get("Phone evidence warnings"):
        return "Needs review"
    return "Unverified"


_NUMBER = re.compile(r"(?!\d{4}-\d\d-\d\d)\+?\(?\d(?:[\s().-]{0,2}\d){9,14}")


def in_words(why: str) -> str:
    """The engine's reason without what only its own files need: the time of a call the CRM sends as a day, and the file's name. Never with
    a phone number: some people who check lists see numbers masked (D163)."""
    why = _NUMBER.sub("a number", why)
    return re.sub(r"(\d{4}-\d\d-\d\d)T00:00:00\+00:00", r"\1", why).replace(" · list", "").replace("(this file)", "(this list)")


def repeat_result(item: dict) -> dict:
    """checkRepeats of engine.ts: a row of a list without phone numbers."""
    repeat = item["status"].startswith(("Duplicate", "Possible"))
    same = item.get("same_owner") or ""
    if repeat:
        verdict, why = "Possible duplicate", item["why"] or item["status"]
    elif item["government"]:
        verdict, why = "Not a lead", "Government owner: not a lead"
    else:
        verdict = "No phone"
        why = f"Same owner as {same[0].lower() + same[1:]} of the list · a different property" if same else "No phone number in this list"
    return {"verdict": verdict, "why": why, "score": item.get("score") or 0, "reasons": item.get("reasons") or []}


FOLDER = "callerwhale-check-"


def remove(folder: Path) -> None:
    """A check's folder holds a list: it goes, also where the system keeps a file of the engine that just ended for a moment."""
    for _ in range(50):
        shutil.rmtree(folder, ignore_errors=True)
        if not folder.exists():
            return
        time.sleep(0.1)
    print(json.dumps({"level": "ERROR", "message": "a check's folder could not be removed", "folder": folder.name}), flush=True)


def remove_leftovers() -> None:
    """At the start of the service: the folders of checks that were running when it was last stopped."""
    for folder in Path(tempfile.gettempdir()).glob(FOLDER + "*"):
        remove(folder)


class Engine:
    """One engine process in a folder of its own. `close` ends it and removes the folder, whatever state it is in."""

    def __init__(self) -> None:
        self.folder = Path(tempfile.mkdtemp(prefix=FOLDER))
        env = {key: os.environ[key] for key in ("PATH", "SYSTEMROOT", "APPDATA", "TEMP", "TMP", "LANG", "VIRTUAL_ENV") if key in os.environ}
        env.update(CALLERWHALE_APP_DATA=str(self.folder), CALLERWHALE_LOG_FILE="0", CALLERWHALE_STATUS_MODEL_DOWNLOAD="0", PYTHONPATH=str(ENGINE), PYTHONUTF8="1", HOME=str(self.folder))
        try:
            self.process = subprocess.Popen([sys.executable, "-m", "callerwhale_service.server", "--resources", str(ENGINE)], cwd=self.folder, env=env,
                                            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, encoding="utf-8")
        except BaseException:
            remove(self.folder)
            raise

    def call(self, command: str, payload: dict) -> dict:
        try:
            self.process.stdin.write(json.dumps({"schema_version": 1, "command": command, "payload": payload}) + "\n")
            self.process.stdin.flush()
            line = self.process.stdout.readline()
        except (OSError, ValueError):
            line = ""
        if not line:
            raise CheckError("The check stopped before it finished. Try again.")
        answer = json.loads(line)
        if not answer["ok"]:
            raise CheckError(answer["error"]["message"])
        return answer["result"]

    def stop(self) -> None:
        self.process.kill()

    def close(self) -> None:
        self.process.kill()
        self.process.wait()
        for pipe in (self.process.stdin, self.process.stdout):
            try:
                pipe.close()
            except OSError:
                pass
        remove(self.folder)

    def scan_rows(self, job_id: str):
        """Every checked row of a finished scan, read from the engine's own database: its review command gives 100 at a time."""
        database = next(self.folder.rglob("dataforge.sqlite3"))
        store = sqlite3.connect(database)
        try:
            for number, raw in store.execute("SELECT row_number, raw_json FROM skiptrace_scan_rows WHERE job_id = ? ORDER BY row_number", (job_id,)):
                yield number, json.loads(raw)
        finally:
            store.close()


def unpacked(path: Path) -> int:
    """How big a file is once unzipped, as the zip says; the engine reads no more than that of each member."""
    if path.suffix != ".zip":
        return path.stat().st_size
    try:
        with zipfile.ZipFile(path) as archive:
            return sum(member.file_size for member in archive.infolist())
    except zipfile.BadZipFile:
        raise CheckError("One of your zip files cannot be opened. Download it again.") from None


class Check:
    def __init__(self, org: str, user: str, project: str, token: str, *, region: str = "US", duplicates: bool = True, outcomes: bool = True, files: list[tuple[str, Path]] | None = None) -> None:
        self.files = files or []  # (kind, path) of the person's registry and block files, each in a folder of its own; gone after the check
        self.registry: dict | None = None  # which area codes their registry files held
        self.blocks = 0  # how many area codes their number block files held
        self.id, self.org, self.user, self.project = str(uuid.uuid4()), org, user, project
        self.token = token  # the person's own sign-in, replaced by a newer one each time their page asks; never logged or written
        self.region, self.duplicates, self.outcomes = region, duplicates, outcomes
        self.state, self.error = "queued", ""
        self.stage, self.done, self.total = "queued", 0, 0
        self.owners: dict[str, int] | None = None  # only for a list without phone numbers
        self.results: parts.Results | None = None
        self.saved = {"changed": 0, "kept": 0}
        self.saved_to = 0  # the place of the last result the CRM has answered for
        self.touched = self.created = time.time()
        self.cancelled = threading.Event()
        self.lock = threading.Lock()  # the state changes that a request and the worker could both make
        self.engine: Engine | None = None

    def view(self) -> dict:
        return {"id": self.id, "project_id": self.project, "state": self.state, "error": self.error, "stage": self.stage, "done": self.done,
                "total": self.total, "rows": self.results.count if self.results else 0, "counts": self.results.counts if self.results else {}, "no_phones": self.owners is not None, "owners": self.owners,
                "saved": self.saved, "registry": self.registry, "blocks": self.blocks}

    def rows(self, offset: int, limit: int) -> list[dict]:
        return self.results.rows(offset, limit) if self.results else []

    def step(self, stage: str, done: int = 0, total: int = 0) -> None:
        self.checkpoint()
        self.stage, self.done, self.total = stage, done, total

    def checkpoint(self) -> None:
        if self.cancelled.is_set():
            raise Cancelled()

    def cancel(self) -> bool:
        with self.lock:
            if self.state not in OPEN:
                return False
            self.state = "cancelled"
        self.cancelled.set()
        if engine := self.engine:
            engine.stop()
        return True

    def discard_files(self) -> None:
        for _, path in self.files:
            remove(path.parent)
        self.files = []

    def finish(self, state: str, error: str = "") -> None:
        with self.lock:
            if self.state != "cancelled":
                self.state, self.error = state, error


def read_leads(check: Check, crm, folder: Path) -> tuple[parts.Leads, bool]:
    """Every lead of the list the person sees, page by page, as the CRM has it now; and whether any of them has a phone number."""
    headings = [heading for heading, _ in COLUMNS]
    leads = parts.Leads(folder, headings, PHONES, ENGINE)
    columns = [headings.index(heading) for heading in PHONES]
    after, total, phones = "", 0, False
    try:
        while True:
            page = crm(check, "GET", f"/internal/v1/projects/{check.project}/check-leads?limit={PAGE}&after={after}")
            total = page.get("total", total)
            if total > MAX_LEADS:
                raise CheckError(f"This list has {total:,} leads. A check takes up to {MAX_LEADS:,}; split the list and check each part.")
            found = [(lead["id"], text(lead.get("name")), lead.get("verdict") or "Unverified", bool(lead.get("do_not_call")), row_of(lead)) for lead in page["leads"]]
            leads.add(found, split=total > PART_LEADS)
            phones = phones or any(cells[column] for *_, cells in found for column in columns)
            check.step("reading_leads", leads.count, max(total, leads.count))
            if not (after := page["next"]):
                return leads, phones
    except BaseException:
        leads.close()
        raise


# How far a part is once each of its steps begins and ends, for one bar over all parts.
SHARES = {"checking_phones": (0.1, 0.6), "finding_duplicates": (0.6, 1.0)}


def follow(check: Check, engine: Engine, job_id: str, part: tuple[int, int] | None = None) -> dict:
    """Waits for a job of the engine. `part` is how many leads were checked before this part and how many it has, when there are several."""
    seen, until = 0, time.monotonic() + MAX_SECONDS
    while True:
        job = engine.call("job.get", {"job_id": job_id, "after_event_id": seen})
        for event in job["events"]:
            seen = max(seen, event["id"])
            if stage := event["payload"].get("stage"):
                done, total = event["payload"].get("completed") or 0, event["payload"].get("total") or 0
                if part:
                    begins, ends = SHARES.get(stage, (0.0, 0.1))
                    far = part[0] + int(part[1] * (begins + (ends - begins) * (done / total if total else 0)))
                    check.step("checking_parts", max(far, check.done), check.total)
                else:
                    check.step(stage, done, total)
        if job["state"] == "completed":
            return job["result"]
        if job["state"] in ("failed", "cancelled"):
            raise CheckError(job["error"] or "The check stopped before it finished. Try again.")
        if time.monotonic() > until:
            raise CheckError("The check took too long and was stopped. Split the list and check each part.")
        if check.cancelled.wait(0.2):
            raise Cancelled()


def read_evidence(check: Check, folder: Path) -> Path:
    """Reads the person's registry and block files once, with the engine, and keeps what it made of them for each part's engine."""
    for kind, limit in EVIDENCE.items():
        if sum(unpacked(path) for found, path in check.files if found == kind) > limit:
            raise CheckError(f"Those files are too big for one check: {limit >> 20} MB unzipped at most. Choose fewer area codes, or check in the desktop app.")
    engine = check.engine = Engine()
    try:
        check.checkpoint()
        engine.call("project.open_workspace", {"name": "check"})
        for kind, path in check.files:
            follow(check, engine, engine.call(f"{kind}.import", {"path": str(path)})["job_id"])
        registry = engine.call("dnc_registry.status", {})
        if registry["area_codes"]:
            check.registry = {"area_codes": [code["area_code"] for code in registry["area_codes"]], "numbers": registry["numbers"]}
        check.blocks = engine.call("nanpa_blocks.status", {})["area_codes"]
        kept = folder / "evidence"
        kept.mkdir()
        for name in EVIDENCE_KEPT:
            source = engine.folder / "Caller Whale" / name
            if source.is_dir():
                shutil.copytree(source, kept / name)
            elif source.is_file():
                shutil.copy(source, kept / name)
        return kept
    finally:
        engine.close()
        check.engine = None


def run(check: Check, crm) -> None:
    """The whole check, start to end. Never raises: how it went is in the check's state."""
    folder, leads = None, None
    try:
        with check.lock:
            if check.state != "queued":
                return  # cancelled while it waited: its files go below
            check.state = "reading"
        folder = Path(tempfile.mkdtemp(prefix=FOLDER))
        evidence = read_evidence(check, folder) if check.files else None  # first: a wrong file costs no credits
        check.discard_files()
        leads, phones = read_leads(check, crm, folder)
        if not leads.count:
            raise CheckError("This list has no leads you can see.")
        crm(check, "POST", "/api/v1/credits/use", {"kind": "skip_trace", "credits": leads.count, "request_id": check.id, "detail": "List check"})
        with check.lock:
            if check.state == "cancelled":
                raise Cancelled()
            check.state = "checking"
        check.step("reading_file")
        if not phones:
            check.owners = {}
        count = leads.split(PART_LEADS, check.checkpoint)
        if count > 1:
            check.step("checking_parts", 0, leads.count)
        before = 0
        for part in range(count):
            before += run_part(check, leads, part, phones, before if count > 1 else None, evidence)
        check.checkpoint()
        # A list without numbers is reviewed best owner first, a phone check with what can be called first.
        order = {verdict: n for n, verdict in enumerate(("Ready to call", "Unverified", "Needs review", "Possible duplicate", "Wrong number", BLOCKED))}
        ranks = " ".join(f"WHEN '{verdict}' THEN {n}" for verdict, n in order.items())
        check.results = parts.Results(leads, f"CASE verdict {ranks} ELSE 9 END" if phones else "score DESC")
        check.finish("done")
    except Cancelled:
        check.finish("cancelled")
    except CheckError as error:
        check.finish("failed", str(error))
    except Exception as error:  # noqa: BLE001: the worker goes on to the next check; the kind of error is logged, never its text (it may hold a lead)
        print(json.dumps({"level": "WARN", "message": "a check failed", "check": check.id, "error": type(error).__name__}), flush=True)
        check.finish("failed", "The check could not finish. Try again.")
    finally:
        check.discard_files()
        if leads:
            leads.close()
        if folder:
            remove(folder)
        check.touched = time.time()


def run_part(check: Check, leads: parts.Leads, part: int, phones: bool, before: int | None, evidence: Path | None = None) -> int:
    """Checks one part in an engine of its own and keeps what it found. Answers how many leads it was. `before` is how many were checked
    already, or None when the list is one part."""
    numbers, rows, own = leads.part(part)
    headings = [heading for heading, _ in COLUMNS]
    filled = {heading for at, heading in enumerate(headings) if any(row[at] for row in rows)}
    if phones and not filled.intersection(PHONES):
        found = {}  # only these leads have no number
        missing = {"verdict": "No phone", "why": ""}
    else:
        engine = check.engine = Engine()
        try:
            check.checkpoint()  # cancelled while the engine was starting
            source = engine.folder / "list.csv"
            with open(source, "w", encoding="utf-8", newline="") as out:
                csv.writer(out).writerows([headings, *rows])
            del rows
            here = None if before is None else (before, own)
            if evidence:
                shutil.copytree(evidence, engine.folder / "Caller Whale", dirs_exist_ok=True)
            engine.call("project.open_workspace", {"name": "check"})
            dataset = follow(check, engine, engine.call("dataset.import", {"path": str(source), "allow_duplicate": True})["job_id"], here)["dataset_id"]
            config = engine_config(engine.call("skiptrace.suggest", {"dataset_id": dataset, "region": check.region})["config"], filled, check.region, check.duplicates, check.outcomes)
            found = phone_results(check, engine, dataset, config, here) if phones else owner_results(check, engine, dataset, config, len(numbers), here)
        finally:
            engine.close()
            check.engine = None
        # A row the engine left out was not checked: say so, never guess.
        missing = {"verdict": "Unverified", "why": "This lead could not be checked"}
    blocked = {n for n, in leads.db.execute("SELECT n FROM leads WHERE part = ? AND blocked", (part,))}
    results = []
    for index in range(own):
        result, n = found.get(index + 2) or missing, numbers[index]
        if n in blocked:
            result = {"verdict": BLOCKED, "why": "This lead is marked do not call"}
        score, reasons = result.get("score", 0), result.get("reasons")
        why = f"Score {score}: {', '.join(reasons)}" if reasons else result["why"]
        results.append((result["verdict"], why if before is None else parts.whole_list_rows(why, numbers), score, n))
    leads.keep(results)
    return own


def phone_results(check: Check, engine: Engine, dataset: str, config: dict, part: tuple[int, int] | None) -> dict[int, dict]:
    saved = engine.call("skiptrace.save_settings", {"dataset_id": dataset, "config": config})
    job = engine.call("skiptrace.scan", {"dataset_id": dataset, "config": saved})["job_id"]
    follow(check, engine, job, part)
    found = {}
    for number, raw in engine.scan_rows(job):
        why = raw.get("Best phone why") or raw.get(saved["phone_columns"][0] + " (why)") or raw.get("Duplicate status") or ""
        found[number] = {"verdict": crm_verdict(raw), "why": in_words(why)}
        if number % 1000 == 0:
            check.checkpoint()
    return found


def owner_results(check: Check, engine: Engine, dataset: str, config: dict, count: int, part: tuple[int, int] | None) -> dict[int, dict]:
    if not check.duplicates:
        return {number: {"verdict": "No phone", "why": "No phone number in this list"} for number in range(2, count + 2)}
    found = follow(check, engine, engine.call("skiptrace.repeats", {"dataset_id": dataset, "config": config})["job_id"], part)
    for key in ("owners", "same_owner", "absentee", "out_of_state", "vacant", "government"):
        check.owners[key] = check.owners.get(key, 0) + int(found.get(key) or 0)
    return {item["row_number"]: repeat_result(item) for item in found["results"]}


def save(check: Check, crm) -> None:
    """Sends the changed verdicts to the CRM, which applies its own rules to each: a do-not-call is never lifted, a verdict changed
    since the check is kept. Saving again after a failure goes on where it broke off, and each one has the same id every time, so none is
    applied twice."""
    try:
        check.stage, check.total = "saving", check.results.to_change()
        while batch := check.results.changes(check.saved_to, SAVE_BATCH):
            answer = crm(check, "POST", "/sync/push", {"operations": [
                {"id": str(uuid.uuid5(uuid.UUID(check.id), lead)), "kind": "lead.verdict", "payload": {"id": lead, "verdict": verdict, "base": before}}
                for _, lead, verdict, before in batch]})
            for result in answer["results"]:
                fine = result["status"] == "applied" or (result["status"] == "duplicate" and result.get("original_status", "applied") == "applied")
                check.saved["changed" if fine else "kept"] += 1
            check.saved_to = batch[-1][0]
            check.done = check.saved["changed"] + check.saved["kept"]
        check.finish("saved")
    except CheckError as error:
        check.finish("done", f"{error} Save again to finish.")
    except Exception as error:  # noqa: BLE001
        print(json.dumps({"level": "WARN", "message": "a check could not be saved", "check": check.id, "error": type(error).__name__}), flush=True)
        check.finish("done", "The verdicts could not all be saved. Save again to finish.")
    finally:
        check.touched = time.time()
