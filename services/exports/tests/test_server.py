import contextlib
import io
import json
import re
import os
import sys
import threading
import unittest
import urllib.error
import urllib.parse
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
import pdf  # noqa: E402
import server  # noqa: E402

EXPORT = (
    "name,phone,email,stage,verdict,address,city,region,zip,do_not_call,created_at,next_action,calls_blocked\n"
    "Pat Seller,(512) 555-0101,pat@example.test,New,,1 Oak St,Austin,TX,78701,false,2026-12-01T00:00:00Z,Call back Friday,false\n"
    "'=Sum Owner,(512) 555-0102,,Contacted,,,,,,false,2026-12-01T00:00:00Z,,false\n"
    "No Calls,(512) 555-0103,,New,,9 Elm St,Austin,TX,78702,true,2026-12-01T00:00:00Z,,false\n"
    "Blocked Number,(512) 555-0104,,New,,,,,,false,2026-12-01T00:00:00Z,,true\n"
    "\"'\tTab Owner\",(512) 555-0105,,New,,,,,,false,2026-12-01T00:00:00Z,,false\n"
    "' =Spaced Owner,(512) 555-0106,,New,,,,,,false,2026-12-01T00:00:00Z,,false\n"
)


class FakeCRM(BaseHTTPRequestHandler):
    """crm-core as the exports service sees it: it checks nothing but records what it was asked."""

    asked: list = []
    refuse = False
    cut = ""
    totals = None  # bytes to answer for the totals instead of the usual

    def do_GET(self) -> None:  # noqa: N802
        path, _, query = self.path.partition("?")
        FakeCRM.asked.append((path, dict(urllib.parse.parse_qsl(query)), self.headers.get("authorization"), self.headers.get("x-callerwhale-org")))
        if FakeCRM.refuse:
            body, status, kind = json.dumps({"error": "The owner has not allowed team leads to export."}).encode(), 403, "application/json"
        elif path == "/api/v1/leads/export":
            body, status, kind = EXPORT.encode(), 200, "text/csv"
        elif path == "/api/v1/reports/totals" and FakeCRM.totals is not None:
            body, status, kind = FakeCRM.totals, 200, "application/json"
        elif path == "/api/v1/reports/totals":
            body = json.dumps({"agency": "Blue Door Homes", "team": "North", "client": "", "period": "Week of 30 November 2026", "time_zone": "America/Chicago",
                               "totals": {"calls": 1234, "reached": 300, "appointments": 12, "deals_won": 3, "deals_value": 45000.5}}).encode()
            status, kind = 200, "application/json"
        else:
            body, status, kind = b"{}", 404, "application/json"
        self.send_response(status)
        if FakeCRM.cut and path == "/api/v1/leads/export":
            self.send_header("x-export-cut-at", FakeCRM.cut)
        self.send_header("content-type", kind)
        self.send_header("content-length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args) -> None:
        pass


def text_of(body: bytes) -> str:
    return body.decode("latin-1")


class QuietHandler(server.Handler):
    def log_message(self, format: str, *args) -> None:  # noqa: A002
        pass  # request lines would split the "... ok" results that CI reads


class ServerTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.crm = ThreadingHTTPServer(("127.0.0.1", 0), FakeCRM)
        threading.Thread(target=cls.crm.serve_forever, daemon=True).start()
        os.environ["CRM_URL"] = f"http://127.0.0.1:{cls.crm.server_address[1]}"
        os.environ["CORS_ORIGINS"] = "https://app.callerwhale.com"
        cls.httpd = ThreadingHTTPServer(("127.0.0.1", 0), QuietHandler)
        cls.base = f"http://127.0.0.1:{cls.httpd.server_address[1]}"
        threading.Thread(target=cls.httpd.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls) -> None:
        cls.httpd.shutdown()
        cls.crm.shutdown()

    def setUp(self) -> None:
        FakeCRM.asked, FakeCRM.refuse, FakeCRM.cut, FakeCRM.totals = [], False, "", None

    def get(self, path: str, token: str = "Bearer abc", origin: str = ""):
        headers = {"x-callerwhale-org": "org-1"}
        if token:
            headers["authorization"] = token
        if origin:
            headers["origin"] = origin
        try:
            with urllib.request.urlopen(urllib.request.Request(self.base + path, headers=headers)) as res:
                return res.status, res.headers, res.read()
        except urllib.error.HTTPError as e:
            with e:
                return e.code, e.headers, e.read()

    def test_health_names_the_service(self) -> None:
        status, _, body = self.get("/healthz", token="")
        self.assertEqual((status, json.loads(body)), (200, {"ok": True, "service": "exports"}))

    def test_call_list_pdf_leaves_out_do_not_call_and_blocked_numbers(self) -> None:
        status, headers, body = self.get("/api/v1/files/call-list?team_id=t1", origin="https://app.callerwhale.com")
        self.assertEqual(status, 200)
        self.assertTrue(body.startswith(b"%PDF-1.4") and body.rstrip().endswith(b"%%EOF"))
        text = text_of(body)
        for seen in ("Call list", "Pat Seller", r"\(512\) 555-0101", "Call back Friday", "=Sum Owner"):
            self.assertIn(seen, text)
        for hidden in ("No Calls", "Blocked Number", "pat@example.test"):
            self.assertNotIn(hidden, text)
        self.assertIn('filename="call-list.pdf"', headers["Content-Disposition"])
        self.assertEqual(headers["Access-Control-Allow-Origin"], "https://app.callerwhale.com")
        # The person's own sign-in and agency went to crm-core, which records the export as a call list.
        self.assertEqual(FakeCRM.asked, [("/api/v1/leads/export", {"team_id": "t1", "kind": "call_list"}, "Bearer abc", "org-1")])

    def test_call_list_csv_keeps_formulas_as_text(self) -> None:
        status, headers, body = self.get("/api/v1/files/call-list?format=csv")
        self.assertEqual(status, 200)
        lines = body.decode().splitlines()
        self.assertEqual(lines[0], "name,phone,stage,next_action")
        self.assertEqual(lines[1:], ["Pat Seller,(512) 555-0101,New,Call back Friday", "'=Sum Owner,(512) 555-0102,Contacted,",
                                     "'\tTab Owner,(512) 555-0105,New,", "' =Spaced Owner,(512) 555-0106,New,"])

    def test_a_cut_export_says_so_and_cells_come_back_as_they_were(self) -> None:
        # CRM-35 review: crm-core's mark on a cell starting with a tab, or with spaces before a formula, is taken off as for = + - @
        # (one ' only in the CSV this service writes, none in the PDF), and a cut export's header is passed on.
        _, headers, body = self.get("/api/v1/files/call-list", origin="https://app.callerwhale.com")
        text = text_of(body)
        self.assertIn("Tab Owner", text)
        self.assertNotIn("'", text.split("Tab Owner")[0][-3:])
        self.assertNotIn("x-export-cut-at", {k.lower() for k in headers.keys()})
        FakeCRM.cut = "200000"
        _, headers, body = self.get("/api/v1/files/call-list", origin="https://app.callerwhale.com")
        self.assertEqual(headers["X-Export-Cut-At"], "200000")
        self.assertIn("x-export-cut-at", headers["Access-Control-Expose-Headers"])
        self.assertIn("first 200,000 leads were exported", text_of(body))
        _, headers, _ = self.get("/api/v1/files/mail-list?format=csv")
        self.assertEqual(headers["X-Export-Cut-At"], "200000")

    def test_mail_list_has_the_leads_with_an_address(self) -> None:
        _, _, body = self.get("/api/v1/files/mail-list?format=csv")
        self.assertEqual(body.decode().splitlines()[1:], ["Pat Seller,1 Oak St,Austin,TX,78701", "No Calls,9 Elm St,Austin,TX,78702"])
        self.assertEqual(FakeCRM.asked[-1][1]["kind"], "mail_list")
        status, _, labels = self.get("/api/v1/files/mail-list")
        self.assertEqual(status, 200)
        self.assertIn("Austin, TX 78701", text_of(labels))
        self.assertNotIn("Sum Owner", text_of(labels))

    def test_report_is_totals_only(self) -> None:
        status, headers, body = self.get("/api/v1/files/report?period=week&team_id=t1")
        self.assertEqual(status, 200)
        text = text_of(body)
        for seen in ("Results", "Blue Door Homes", "Week of 30 November 2026", "Team: North", "1,234", "$45,000.50"):
            self.assertIn(seen, text)
        self.assertEqual(FakeCRM.asked[-1][:2], ("/api/v1/reports/totals", {"period": "week", "team_id": "t1"}))
        self.assertEqual(self.get("/api/v1/files/report?period=day")[0], 400)

    def test_crm_refusals_come_back_and_nobody_unsigned_is_answered(self) -> None:
        FakeCRM.refuse = True
        status, _, body = self.get("/api/v1/files/call-list")
        self.assertEqual((status, json.loads(body)["error"]), (403, "The owner has not allowed team leads to export."))
        FakeCRM.asked = []
        self.assertEqual(self.get("/api/v1/files/call-list", token="")[0], 401)
        self.assertEqual(self.get("/api/v1/files/call-list?format=xlsx")[0], 400)
        self.assertEqual(FakeCRM.asked, [])

    def test_every_cut_is_said_and_an_odd_crm_answer_gets_a_reply(self) -> None:
        # CRM-36 review: a mail-list PDF past its most labels was cut without a word, a call list cut both ways said one cut only,
        # a total crm-core left empty failed the report, and any answer the service could not read left the person with no reply.
        rows, server.PDF_ROWS = server.PDF_ROWS, 1
        try:
            FakeCRM.cut = "200000"
            _, _, body = self.get("/api/v1/files/mail-list")
            self.assertIn("These labels are the first 1 of 2 addresses; the CSV has them all.", text_of(body))
            self.assertIn("first 200,000 leads were exported", text_of(body))
            self.assertIn("1 Oak St", text_of(body))
            self.assertNotIn("9 Elm St", text_of(body))  # the label past the cut is left out, not only said to be
            _, _, body = self.get("/api/v1/files/call-list")
            text = text_of(body)
            self.assertIn("The first 1 of 4 leads", text)
            self.assertIn("Pat Seller", text)
            self.assertNotIn("Sum Owner", text)
            # Both cuts and the do-not-call line are on the page: the note wraps instead of running off its right edge.
            lines = re.findall(r"\(((?:[^()\\]|\\.)*)\) Tj", text)
            said = " ".join(lines)
            self.assertIn("first 200,000 leads were exported. Do-not-call and blocked numbers are left out.", said)
            for line in lines:
                self.assertLessEqual(len(line), 113, line)  # 532 points of 9-point Helvetica
        finally:
            server.PDF_ROWS = rows
        FakeCRM.totals = json.dumps({"agency": "Blue Door Homes", "period": "Week of 30 November 2026", "totals": {"calls": None, "deals_value": None}}).encode()
        status, _, body = self.get("/api/v1/files/report?period=week")
        self.assertEqual(status, 200)
        self.assertIn("$0.00", text_of(body))
        self.assertRegex(text_of(body), r"\(Calls\) Tj ET\s*BT [^()]*\(0\) Tj")
        # A figure that is there but is not a number is no 0: the file is not made from it (CRM-36 review).
        for odd in ({"calls": "lots"}, {"deals_value": "n/a"}):
            FakeCRM.totals = json.dumps({"totals": odd}).encode()
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(self.get("/api/v1/files/report?period=week")[0], 502)
        FakeCRM.totals, FakeCRM.cut = None, "soon"
        try:
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(self.get("/api/v1/files/call-list")[0], 502)
        finally:
            FakeCRM.cut = ""
        FakeCRM.totals = b"not json"
        with contextlib.redirect_stdout(io.StringIO()) as logged:
            status, _, body = self.get("/api/v1/files/report?period=week")
        self.assertEqual((status, "could not be made" in json.loads(body)["error"]), (502, True))
        self.assertIn("JSONDecodeError", logged.getvalue())

    def test_a_long_list_runs_over_pages(self) -> None:
        body = pdf.table("Call list", "x", [("Name", 200)], [[f"Lead {i}"] for i in range(120)])
        self.assertIn(b"/Count 3", body)
        self.assertIn(b"Page 3 of 3", body)


if __name__ == "__main__":
    unittest.main()
