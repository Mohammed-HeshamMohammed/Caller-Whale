"""Exports (CRM-36): call lists, mail lists and report files, as PDF or CSV. Standard library only.

It keeps no data and reads no database. Each file is made from what crm-core answers the person asking: their own sign-in and
agency are passed on to crm-core, which checks them, decides what they may take out (the same rules as the leads CSV: the owner
and admins any leads, a team lead their own team when the owner allows it) and records every export with its kind. A refusal
from crm-core comes back as it is.

  GET /api/v1/files/call-list?team_id=&format=pdf|csv   leads to call: name, phone, stage, next action; no do-not-call or
                                                        blocked number
  GET /api/v1/files/mail-list?team_id=&format=pdf|csv   name and mailing address of each lead that has one; PDF as labels
  GET /api/v1/files/report?period=week|month&team_id=&client_id=   the last full week's or month's totals, as a PDF page

Settings: PORT (8117), CRM_URL (crm-core on the private network), CORS_ORIGINS (the pages that may call it from a browser).
"""
import csv
import io
import json
import os
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pdf

SERVICE = "exports"
VERSION = "1.0.0"
CRM_TIMEOUT = 60  # seconds: a big agency's export takes a while, but a stuck crm-core must not hold this service
PDF_ROWS = 10_000  # a PDF stops here and says so; the CSV has every row
FORMULA = tuple("=+-@")
LEADING = tuple("\t\r")  # a tab or a carriage return first is a formula too, as crm-core reads it (CRM-35 review)


class Refused(Exception):
    def __init__(self, status: int, body: bytes, content_type: str = "application/json; charset=utf-8") -> None:
        super().__init__(status)
        self.status, self.body, self.content_type = status, body, content_type


def refuse(status: int, message: str) -> Refused:
    return Refused(status, json.dumps({"error": message}).encode())


def crm_url() -> str:
    return os.environ.get("CRM_URL", "").rstrip("/")


def origins() -> set[str]:
    return {o.strip() for o in os.environ.get("CORS_ORIGINS", "").split(",") if o.strip()}


def ask_crm(path: str, query: dict, headers: dict) -> bytes:
    """crm-core's answer for the person asking (their sign-in and agency passed on); a refusal is raised as it came."""
    return ask_crm_with_headers(path, query, headers)[0]


def ask_crm_with_headers(path: str, query: dict, headers: dict) -> tuple[bytes, dict]:
    """ask_crm's answer, with the headers crm-core sent with it."""
    base = crm_url()
    if not base:
        raise refuse(503, "Exports are not set up on this server yet.")
    query = {k: v for k, v in query.items() if v}
    url = base + path + ("?" + urllib.parse.urlencode(query) if query else "")
    req = urllib.request.Request(url, headers={k: v for k, v in headers.items() if v})
    try:
        with urllib.request.urlopen(req, timeout=CRM_TIMEOUT) as res:
            return res.read(), {k.lower(): v for k, v in res.headers.items()}
    except urllib.error.HTTPError as e:
        raise Refused(e.code, e.read(), e.headers.get("content-type", "application/json; charset=utf-8")) from None
    except (urllib.error.URLError, TimeoutError, OSError):
        raise refuse(503, "The CRM cannot be reached right now. Try again in a moment.") from None


def formula_like(cell: str) -> bool:
    """Whether a spreadsheet may read a cell as a formula: = + - @ first (after any spaces), or a tab or a carriage return first."""
    return cell.startswith(LEADING) or cell.lstrip(" ").startswith(FORMULA)


def plain(cell: str) -> str:
    """A cell as it was: crm-core starts a formula-like cell with ' so a spreadsheet keeps it as text."""
    return cell[1:] if cell.startswith("'") and formula_like(cell[1:]) else cell


def safe(cell: str) -> str:
    """A cell for a CSV this service writes: one that starts like a formula is kept as text."""
    return "'" + cell if formula_like(cell) else cell


def leads(query: dict, headers: dict, kind: str) -> tuple[list[dict], dict]:
    """The leads crm-core lets the person take out, and the headers to pass on: a cut export says so (CRM-35 review)."""
    raw, answer = ask_crm_with_headers("/api/v1/leads/export", {"team_id": query.get("team_id", ""), "kind": kind}, headers)
    extra = {"x-export-cut-at": answer["x-export-cut-at"]} if answer.get("x-export-cut-at") else {}
    return [{k: plain(v or "") for k, v in row.items()} for row in csv.DictReader(io.StringIO(raw.decode("utf-8")))], extra


def as_csv(header: list[str], rows: list[list[str]]) -> bytes:
    out = io.StringIO()
    w = csv.writer(out)
    w.writerow(header)
    for row in rows:
        w.writerow([safe(c) for c in row])
    return out.getvalue().encode("utf-8")


def today() -> str:
    return datetime.now(timezone.utc).strftime("%d %B %Y").lstrip("0")


def call_list(query: dict, headers: dict) -> tuple[str, str, bytes, dict]:
    found, extra = leads(query, headers, "call_list")
    rows = [[r["name"], r["phone"], r["stage"], r.get("next_action", "")] for r in found
            if r.get("do_not_call") != "true" and r.get("calls_blocked") != "true" and r.get("phone")]
    header = ["name", "phone", "stage", "next_action"]
    if query.get("format") == "csv":
        return "call-list.csv", "text/csv; charset=utf-8", as_csv(header, rows), extra
    # Each cut is said, both when crm-core's export and this PDF are cut (CRM-36 review).
    note = f"{len(rows)} leads, {today()}."
    if len(rows) > PDF_ROWS:
        note = f"The first {PDF_ROWS:,} of {len(rows):,} leads, {today()}; the CSV has them all."
        rows = rows[:PDF_ROWS]
    if extra:
        note += f" Only the agency's first {cut_at(extra):,} leads were exported."
    note += " Do-not-call and blocked numbers are left out."
    body = pdf.table("Call list", note, [("Name", 170), ("Phone", 110), ("Stage", 90), ("Next action", 162)], rows)
    return "call-list.pdf", "application/pdf", body, extra


def mail_list(query: dict, headers: dict) -> tuple[str, str, bytes, dict]:
    found, extra = leads(query, headers, "mail_list")
    rows = [[r["name"], r["address"], r["city"], r["region"], r["zip"]] for r in found if r.get("address")]
    if query.get("format") == "csv":
        return "mail-list.csv", "text/csv; charset=utf-8", as_csv(["name", "address", "city", "region", "zip"], rows), extra
    addresses = [[name, address, ", ".join(p for p in [city, f"{region} {zip_}".strip()] if p)] for name, address, city, region, zip_ in rows[:PDF_ROWS]]
    # A sheet of labels has no room for a note, so a cut list starts with a page saying so; it was cut without a word (CRM-36 review).
    notes = []
    if len(rows) > PDF_ROWS:
        notes.append(f"These labels are the first {PDF_ROWS:,} of {len(rows):,} addresses; the CSV has them all.")
    if extra:
        notes.append(f"Only the agency's first {cut_at(extra):,} leads were exported.")
    return "mail-list.pdf", "application/pdf", pdf.labels(addresses, notes), extra


def cut_at(extra: dict) -> int:
    return number(extra.get("x-export-cut-at"))


# A missing or empty figure from crm-core is 0 (int(None) failed the whole report); one that is there but is not a number
# raises, so the person gets the 503 rather than a file with a false figure in it (CRM-36 review).
def number(value) -> int:
    return 0 if value is None or value == "" else int(value)


def money(value) -> str:
    return f"${(0.0 if value is None or value == '' else float(value)):,.2f}"


def report(query: dict, headers: dict) -> tuple[str, str, bytes, dict]:
    if query.get("period") not in ("week", "month"):
        raise refuse(400, "period is week or month.")
    data = json.loads(ask_crm("/api/v1/reports/totals", {k: query.get(k, "") for k in ("period", "team_id", "client_id")}, headers))
    t = data.get("totals") or {}
    covers = [data.get("agency") or "Your agency", data.get("period", "")]
    if data.get("team"):
        covers.append("Team: " + data["team"])
    if data.get("client"):
        covers.append("Client: " + data["client"])
    covers.append("Times in " + data.get("time_zone", "UTC"))
    figures = [("Calls", f"{number(t.get('calls')):,}"), ("Reached", f"{number(t.get('reached')):,}"),
               ("Appointments set", f"{number(t.get('appointments')):,}"), ("Deals won", f"{number(t.get('deals_won')):,}"),
               ("Value of deals won", money(t.get("deals_value")))]
    return "report.pdf", "application/pdf", pdf.report("Results", covers, figures), {}


FILES = {"/api/v1/files/call-list": call_list, "/api/v1/files/mail-list": mail_list, "/api/v1/files/report": report}


def route(method: str, path: str, query: dict, headers: dict) -> tuple[int, str, bytes, dict]:
    """The status, content type, body and extra headers for a request."""
    if method == "GET" and path == "/healthz":
        return 200, "application/json", json.dumps({"ok": True, "service": SERVICE}).encode(), {}
    if method == "GET" and path == "/version":
        return 200, "application/json", json.dumps({"service": SERVICE, "version": VERSION}).encode(), {}
    make = FILES.get(path)
    if make is None or method != "GET":
        return 404, "application/json", json.dumps({"error": "Not found."}).encode(), {}
    if not headers.get("authorization", "").lower().startswith("bearer "):
        return 401, "application/json", json.dumps({"error": "Sign in first."}).encode(), {}
    if query.get("format", "pdf") not in ("pdf", "csv"):
        return 400, "application/json", json.dumps({"error": "format is pdf or csv."}).encode(), {}
    try:
        name, content_type, body, extra = make(query, headers)
    except Refused as r:
        return r.status, r.content_type, r.body, {}
    except Exception as e:  # noqa: BLE001: an answer crm-core should not have sent; without this the person got no reply at all
        print(json.dumps({"level": "WARN", "message": f"exports {path}: {type(e).__name__}: {e}"}), flush=True)
        # 503, not 502: Cloudflare puts its own page in place of a 502, and the browser never sees these words.
        return 503, "application/json", json.dumps({"error": "The file could not be made from what the CRM sent. Try again, or tell support."}).encode(), {}
    return 200, content_type, body, {"content-disposition": f'attachment; filename="{name}"', **extra}


class Handler(BaseHTTPRequestHandler):
    def _cors(self) -> None:
        # The setting's own text goes out, never what the caller sent.
        if origin := next((o for o in origins() if o == self.headers.get("origin")), ""):
            self.send_header("access-control-allow-origin", origin)
            self.send_header("vary", "Origin")
            self.send_header("access-control-expose-headers", "content-disposition, x-export-cut-at")

    def do_OPTIONS(self) -> None:  # noqa: N802 (the name the standard library calls)
        self._cw_started = time.perf_counter()
        self.send_response(204 if self.headers.get("origin", "") in origins() else 404)
        self._cors()
        self.send_header("access-control-allow-methods", "GET, OPTIONS")
        self.send_header("access-control-allow-headers", "authorization, x-callerwhale-org")
        self.send_header("access-control-max-age", "600")
        self.end_headers()

    def _reply(self, method: str) -> None:
        self._cw_started = time.perf_counter()
        path, _, raw_query = self.path.partition("?")
        query = {k: v[-1] for k, v in urllib.parse.parse_qs(raw_query).items()}
        passed = {"authorization": self.headers.get("authorization", ""), "x-callerwhale-org": self.headers.get("x-callerwhale-org", "")}
        status, content_type, body, extra = route(method, path, query, passed)
        self.send_response(status)
        self._cors()
        self.send_header("content-type", content_type)
        self.send_header("content-length", str(len(body)))
        self.send_header("cache-control", "no-store")
        self.send_header("x-content-type-options", "nosniff")
        for k, v in extra.items():
            self.send_header(k, v)
        self.end_headers()
        self.wfile.write(body)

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
    port = int(os.environ.get("PORT", "8117"))
    server = ThreadingHTTPServer(("0.0.0.0", port), Handler)
    print(f"{SERVICE} listening on http://localhost:{port}")
    server.serve_forever()


if __name__ == "__main__":
    main()
