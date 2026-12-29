"""Skip Tracing on the server (DAT-11): checks a CRM list's phone numbers with the desktop app's own engine (engines/skip-engine).

A signed-in person's page asks through the gateway, which sends /api/v1/skip-tracing/ here. Their own sign-in and agency are passed on
to crm-core for everything: who they are and whether they may check lists (/api/v1/me), the list's leads (only those they see), and the
verdicts they save. The list's copy is removed when the check ends, and so are the files the person brought: each agency's registry is its
own (D363). Its results (lead ids, names and verdicts, no numbers) wait in a file for a week, or for an hour once saved. A restart loses
only the checks that are running; the page says so and the person runs them again.

  GET  /api/v1/skip-tracing/checks?project_id=   the person's latest check of that list: {"check": {...} or null}
  POST /api/v1/skip-tracing/files?id=&kind=&name=&offset=  a piece (8 MB at most) of the person's own do-not-call registry or NANPA file
  POST /api/v1/skip-tracing/checks               {project_id, region, duplicates, outcomes, files}: starts one, with those files
  GET  /api/v1/skip-tracing/checks/{id}          how it is going, and its counts
  GET  /api/v1/skip-tracing/checks/{id}/rows?offset=   its results, 100 at a time, 3,000 at most (the rest are on the leads once saved)
  POST /api/v1/skip-tracing/checks/{id}/cancel
  POST /api/v1/skip-tracing/checks/{id}/save     gives the leads their verdicts, under the CRM's own rules

Settings: PORT (8128), CORE_URL (crm-core on the private network), CORS_ORIGINS, CHECKS_AT_ONCE (1), SHORT_CHECKS_AT_ONCE (2), RESULTS_DIR,
MAX_LEADS, PART_LEADS.
"""
import hashlib
import json
import os
import re
import sqlite3
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import checks

SERVICE = "skip-tracing"
VERSION = "1.0.0"
BASE = "/api/v1/skip-tracing/checks"
FILES = "/api/v1/skip-tracing/files"
CHUNK = 8 << 20  # the most of a file one request brings
MAX_FILES, MAX_UPLOADED = 10, 1 << 30  # what one workspace may have waiting for its next check
SUFFIXES = {"dnc_registry": (".txt", ".csv", ".zip", ".xml", ".dat"), "nanpa_blocks": (".txt", ".csv", ".zip", ".tsv", ".dat")}
KEEP_SECONDS = 3600
KEEP_UNSAVED_SECONDS = 7 * 24 * 3600  # results nobody saved yet
KEEP_RESULTS, KEEP_BYTES = 300, 5 << 30  # the most kept in all; past that the oldest go, saved ones first
MAX_WAITING = 20
WORKSPACE_CHECKS = 3  # running or waiting at the same time
ROWS_PAGE = 100
ROWS_SHOWN = 3000  # as many leads as a browser holds anyway: results are for review, not a way to take a whole list out
ME_SECONDS = 30
ID = re.compile(r"^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$", re.I)


class APIError(Exception):
    def __init__(self, status: int, message: str, code: str = "bad_request") -> None:
        super().__init__(message)
        self.status, self.code = status, code


def core(token: str, org: str, method: str, path: str, body: dict | None = None, timeout: int = 120) -> dict:
    """crm-core's answer to the person whose sign-in this is; its refusals come back as they are."""
    headers = {"Authorization": token, "x-callerwhale-org": org, **({"Content-Type": "application/json"} if body is not None else {})}
    request = urllib.request.Request(os.environ.get("CORE_URL", "http://crm-core:8107").rstrip("/") + path, method=method, headers=headers,
                                     data=None if body is None else json.dumps(body).encode())
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return json.load(response)
    except urllib.error.HTTPError as error:
        try:
            detail = json.load(error)["error"]
            message, code = detail["message"], detail["code"]
        except (ValueError, KeyError, TypeError):
            message, code = "The CRM refused this request.", "refused"
        raise APIError(error.code, message, code) from None
    except (urllib.error.URLError, OSError):
        raise APIError(503, "The CRM is not answering. Try again shortly.", "core_unavailable") from None


def core_for(check: checks.Check, method: str, path: str, body: dict | None = None) -> dict:
    """What a running check asks crm-core. A sign-in lasts minutes: one that ran out is asked again with the newer one the page brings."""
    for attempt in range(4):
        token = check.token
        try:
            return core(token, check.org, method, path, body)
        except APIError as error:
            if attempt == 3 or error.status not in (401, 503):
                raise checks.CheckError("Your sign-in ended. Open this page again." if error.status == 401 else str(error)) from None
        for _ in range(20):  # up to 10 seconds for the page's next question, or for crm-core to come back
            if check.cancelled.wait(0.5):
                raise checks.Cancelled()
            if check.token != token:
                break
    raise AssertionError("unreachable")


class Upload:
    """A registry or number block file a person is bringing to their next check: on disk in a folder of its own, never shared."""

    def __init__(self, org: str, user: str, kind: str, suffix: str) -> None:
        self.org, self.user, self.kind, self.size, self.touched = org, user, kind, 0, time.time()
        self.path = Path(tempfile.mkdtemp(prefix=checks.FOLDER + "file-")) / f"upload{suffix}"


class Checks:
    """The checks this service knows. Each runs in a thread of its own and waits its turn in a lane (checks.Lane)."""

    def __init__(self) -> None:
        self.lock = threading.Lock()
        self.known: dict[str, checks.Check] = {}
        self.people: dict[str, tuple[float, dict]] = {}
        self.uploads: dict[str, Upload] = {}

    def restore(self) -> None:
        """At the start of the service: the results that were waiting to be saved when it last stopped."""
        with self.lock:
            self.known = {check.id: check for check in checks.kept_checks()}
            self.sweep()

    def forget(self, check: checks.Check) -> None:
        del self.known[check.id]
        if check.results:
            check.results.discard()

    def person(self, token: str, org: str) -> dict:
        """Who is asking, as crm-core says; kept half a minute, for a page follows its check every second or two."""
        if not token.lower().startswith("bearer "):
            raise APIError(401, "Sign in again.", "unauthorized")
        if not ID.fullmatch(org):
            raise APIError(400, "Choose a workspace (x-callerwhale-org).")
        key, now = hashlib.sha256(f"{org} {token}".encode()).hexdigest(), time.time()
        with self.lock:
            self.people = {k: v for k, v in self.people.items() if v[0] > now}
            if key in self.people:
                return self.people[key][1]
        me = core(token, org, "GET", "/api/v1/me", timeout=12)
        if str(me.get("organization_id")).lower() != org.lower():
            raise APIError(403, "Choose a workspace you can access.", "forbidden")
        if not {"import", "review"} & set(me.get("capabilities") or []):
            raise APIError(403, "Your role cannot check lists.", "forbidden")
        with self.lock:
            self.people[key] = (now + ME_SECONDS, me)
        return me

    def start(self, me: dict, token: str, body: dict) -> checks.Check:
        project, region = body.get("project_id"), body.get("region", "US")
        if not isinstance(project, str) or not ID.fullmatch(project):
            raise APIError(400, "Choose a list.")
        if region not in checks.REGIONS:
            raise APIError(400, "Choose the United States, Canada or the United Kingdom.")
        options = {name: body.get(name, True) for name in ("duplicates", "outcomes")}
        if any(type(value) is not bool for value in options.values()):
            raise APIError(400, "Say whether to look for repeats and use call outcomes.")
        files = body.get("files", [])
        if not isinstance(files, list) or len(files) > MAX_FILES or not all(isinstance(f, str) for f in files):
            raise APIError(400, "Choose your files again.")
        check = checks.Check(me["organization_id"], me["user"]["id"], project, token, region=region, **options)
        with self.lock:
            self.sweep()
            open_ = [c for c in self.known.values() if c.state in checks.OPEN]
            if sum(c.org == check.org for c in open_) >= WORKSPACE_CHECKS:
                raise APIError(409, f"Your workspace already has {WORKSPACE_CHECKS} checks running. Wait for one to finish, or cancel one.", "check_running")
            if len(open_) >= MAX_WAITING:
                raise APIError(429, "Many checks are waiting right now. Try again in a few minutes.", "busy")
            mine = [self.uploads.get(f) for f in dict.fromkeys(files)]
            if any(u is None or (u.org, u.user) != (check.org, check.user) for u in mine):
                raise APIError(400, "Your files are no longer here. Choose them again.", "files_gone")
            # One result per person and list: the new check replaces the old one, unless that one is being saved.
            for old in [c for c in self.known.values() if (c.org, c.user, c.project) == (check.org, check.user, project)]:
                if old.state == "saving":
                    raise APIError(409, "The last check of this list is still being saved.", "saving")
                if old.state in checks.OPEN:
                    raise APIError(409, "This list is already being checked. Wait for it to finish, or cancel it.", "check_running")
                if old.state in ("failed", "cancelled"):
                    check.paid = old.paid  # it took the list's credits and brought nothing: this one takes none
                self.forget(old)
            self.known[check.id] = check
            check.files = [(u.kind, u.path) for u in mine]
            for f in files:
                self.uploads.pop(f, None)
        threading.Thread(target=checks.run, args=(check, core_for), daemon=True).start()
        return check

    def sweep(self) -> None:
        """Forgets what nobody looked at for an hour, and results not saved yet after a week. Called with the lock held."""
        now = time.time()
        until = now - KEEP_SECONDS
        idle = [c for c in self.known.values() if c.state not in (*checks.OPEN, "saving")]
        for check in [c for c in idle if c.touched < (now - KEEP_UNSAVED_SECONDS if c.state == "done" else until)]:
            self.forget(check)
            idle.remove(check)
        kept = sorted((c for c in idle if c.results), key=lambda c: (c.state == "saved", -c.touched))  # the first to go last
        room = KEEP_BYTES - sum(c.results.size for c in kept)
        while len(kept) > KEEP_RESULTS or room < 0:
            room += kept[-1].results.size
            self.forget(kept.pop())
        for key in [k for k, u in self.uploads.items() if u.touched < until]:
            checks.remove(self.uploads.pop(key).path.parent)

    def add_chunk(self, me: dict, query: dict, data: bytes) -> dict:
        """Puts one piece of a file where it belongs; sending a piece again is harmless."""
        key, kind, offset = query.get("id", "").lower(), query.get("kind", ""), query.get("offset", "")
        suffix = Path(query.get("name", "")).suffix.lower()
        if not ID.fullmatch(key) or kind not in SUFFIXES or not offset.isdecimal() or not data:
            raise APIError(400, "Choose your files again.")
        if suffix not in SUFFIXES[kind]:
            raise APIError(400, f"That file should end in {', '.join(SUFFIXES[kind])}.")
        org, offset = me["organization_id"], int(offset)
        with self.lock:
            self.sweep()
            upload = self.uploads.get(key)
            if upload and (upload.org, upload.user, upload.kind) != (org, me["user"]["id"], kind):
                raise APIError(404, "Choose your files again.", "not_found")
            theirs = [u for u in self.uploads.values() if u.org == org]
            if offset > (upload.size if upload else 0):
                raise APIError(409, "A piece of the file went missing. Choose it again.", "files_gone")
            if (not upload and len(theirs) >= MAX_FILES) or sum(u.size for u in theirs if u is not upload) + offset + len(data) > MAX_UPLOADED:
                raise APIError(413, "Too many or too large files are waiting. Run a check with fewer.")
            if not upload:
                upload = self.uploads[key] = Upload(org, me["user"]["id"], kind, suffix)
            with open(upload.path, "r+b" if upload.path.exists() else "wb") as out:
                out.seek(offset)
                out.write(data)
                out.truncate()
            upload.size, upload.touched = offset + len(data), time.time()
            return {"id": key, "size": upload.size}

    def mine(self, me: dict, token: str, check_id: str) -> checks.Check:
        """A check of the person asking, in the workspace they work in; anyone else's does not exist for them."""
        with self.lock:
            self.sweep()
            check = self.known.get(check_id.lower())
        if check is None or (check.org, check.user) != (me["organization_id"], me["user"]["id"]):
            raise APIError(404, "That check is no longer here. Run it again.", "not_found")
        check.token, check.touched = token, time.time()
        return check

    def latest(self, me: dict, token: str, project: str) -> checks.Check | None:
        with self.lock:
            self.sweep()
            found = [c for c in self.known.values() if (c.org, c.user, c.project) == (me["organization_id"], me["user"]["id"], project)]
        return self.mine(me, token, found[-1].id) if found else None

    def view(self, check: checks.Check) -> dict:
        answer = check.view()
        if check.state == "queued" and (lane := check.lane):
            answer["ahead"] = lane.ahead(check)
        return answer

    def save(self, check: checks.Check) -> None:
        with check.lock:
            if check.state != "done":
                raise APIError(409, "This check has no results to save.", "not_done")
            check.state, check.error = "saving", ""
        threading.Thread(target=checks.save, args=(check, core_for), daemon=True).start()


CHECKS = Checks()


def route(method: str, path: str, query: dict, headers: dict, body: bytes) -> tuple[int, dict]:
    """The status and JSON body for a request."""
    if method == "GET" and path == "/healthz":
        return 200, {"ok": True, "service": SERVICE}
    if method == "GET" and path == "/version":
        return 200, {"service": SERVICE, "version": VERSION}
    if path != FILES and path != BASE and not path.startswith(BASE + "/"):
        raise APIError(404, "Not found.", "not_found")
    token = headers["authorization"]
    me = CHECKS.person(token, headers["x-callerwhale-org"])
    if path == FILES:
        if method != "POST":
            raise APIError(404, "Not found.", "not_found")
        return 200, CHECKS.add_chunk(me, query, body)
    if path == BASE:
        if method == "GET":
            check = CHECKS.latest(me, token, query.get("project_id", ""))
            return 200, {"check": CHECKS.view(check) if check else None}
        try:
            asked = json.loads(body or b"{}")
        except (ValueError, RecursionError):
            asked = None
        if not isinstance(asked, dict):
            raise APIError(400, "Send a valid JSON body.")
        return 202, CHECKS.view(CHECKS.start(me, token, asked))
    check_id, _, action = path[len(BASE) + 1:].partition("/")
    check = CHECKS.mine(me, token, check_id)
    if (method, action) == ("GET", ""):
        return 200, CHECKS.view(check)
    if (method, action) == ("GET", "rows"):
        offset = int(query["offset"]) if query.get("offset", "").isdecimal() else 0
        total = check.results.count if check.results else 0
        shown = min(total, ROWS_SHOWN)
        try:
            rows = check.rows(offset, min(ROWS_PAGE, max(0, shown - offset)))
        except sqlite3.ProgrammingError:  # let go of since it was found, a moment ago
            raise APIError(404, "That check is no longer here. Run it again.", "not_found") from None
        return 200, {"rows": rows, "shown": shown, "total": total}
    if (method, action) == ("POST", "cancel"):
        check.cancel()
        return 200, CHECKS.view(check)
    if (method, action) == ("POST", "save"):
        CHECKS.save(check)
        return 202, CHECKS.view(check)
    raise APIError(404, "Not found.", "not_found")


def origins() -> set[str]:
    return {o.strip() for o in os.environ.get("CORS_ORIGINS", "").split(",") if o.strip()}


class Handler(BaseHTTPRequestHandler):
    timeout = 60  # a sender that stalls for a minute is cut off

    def _cors(self) -> None:
        # The setting's own text goes out, never what the caller sent.
        if origin := next((o for o in origins() if o == self.headers.get("origin")), ""):
            self.send_header("access-control-allow-origin", origin)
            self.send_header("vary", "Origin")

    def do_OPTIONS(self) -> None:  # noqa: N802 (the name the standard library calls)
        self._cw_started = time.perf_counter()
        self.send_response(204 if self.headers.get("origin", "") in origins() else 404)
        self._cors()
        self.send_header("access-control-allow-methods", "GET, POST, OPTIONS")
        self.send_header("access-control-allow-headers", "authorization, content-type, x-callerwhale-org")
        self.send_header("access-control-max-age", "600")
        self.end_headers()

    def _reply(self, method: str) -> None:
        self._cw_started = time.perf_counter()
        path, _, raw_query = self.path.partition("?")
        query = {k: v[-1] for k, v in urllib.parse.parse_qs(raw_query).items()}
        try:
            length = self.headers.get("content-length") or "0"
            if not length.isdecimal() or int(length) > (CHUNK if path == FILES else 65536):
                raise APIError(413, "That request is too large.")
            body = self.rfile.read(int(length))
            passed = {name: self.headers.get(name, "") for name in ("authorization", "x-callerwhale-org")}
            status, answer = route(method, path, query, passed, body)
        except APIError as error:
            status, answer = error.status, {"error": {"code": error.code, "message": str(error)}}
        except Exception as error:  # noqa: BLE001: the person gets an answer; the log gets the kind of error, never a lead or a token
            print(json.dumps({"level": "WARN", "message": "a request failed", "path": path, "error": type(error).__name__}), flush=True)
            status, answer = 500, {"error": {"code": "internal", "message": "Something went wrong on our side."}}
        data = json.dumps(answer).encode()
        self.send_response(status)
        self._cors()
        self.send_header("content-type", "application/json; charset=utf-8")
        self.send_header("content-length", str(len(data)))
        self.send_header("cache-control", "no-store")
        self.send_header("x-content-type-options", "nosniff")
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self) -> None:  # noqa: N802
        self._reply("GET")

    def do_POST(self) -> None:  # noqa: N802
        self._reply("POST")

    def log_message(self, format: str, *args) -> None:  # noqa: A002
        if format.startswith('"%s" %s %s') and len(args) >= 2:
            status = int(args[1])
            path = self.path.split("?", 1)[0].split("#", 1)[0]
            if path == "/healthz" and status < 400:
                return
            print(json.dumps({"cw_event": "request", "method": self.command, "path": path,
                              "status": status, "duration_seconds": max(0, time.perf_counter() - getattr(self, "_cw_started", time.perf_counter()))}), flush=True)
        else:
            print(json.dumps({"level": "WARN", "message": format % args}), flush=True)


def main() -> None:
    port = int(os.environ.get("PORT", "8128"))
    checks.remove_leftovers()
    CHECKS.restore()
    wanted = os.environ.get("RESULTS_DIR")
    if wanted and checks.results_folder() != Path(wanted):
        print(json.dumps({"level": "WARN", "message": "RESULTS_DIR cannot be written to: a new version of this service will lose unsaved results"}), flush=True)
    server = ThreadingHTTPServer(("0.0.0.0", port), Handler)
    print(f"{SERVICE} listening on http://localhost:{port}", flush=True)
    server.serve_forever()


if __name__ == "__main__":
    main()
