"""The service against a stand-in crm-core over HTTP, with the real engine (engines/skip-engine)."""
import io
import json
import os
import sys
import tempfile
import threading
import time
import unittest
import uuid
import zipfile
import urllib.error
import urllib.request
from datetime import date, timedelta
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import checks  # noqa: E402
import parts  # noqa: E402
import server  # noqa: E402

ORG, OTHER_ORG = "aaaaaaaa-0000-4000-8000-000000000001", "aaaaaaaa-0000-4000-8000-000000000002"
PHONES, OWNERS, EMPTY, BIG, LONG = (f"bbbbbbbb-0000-4000-8000-00000000000{n}" for n in (1, 2, 3, 4, 5))
PEOPLE = {"alice": ("user-a", ORG, ["import"]), "dana": ("user-d", ORG, ["review"]), "bob": ("user-b", ORG, ["edit"]), "carol": ("user-c", OTHER_ORG, ["import"])}


def lead(n, name, phone="", address="", last_call=None, details=None, days=10, **more):
    return {"id": f"cccccccc-0000-4000-8000-{n:012d}", "name": name, "phone": phone, "email": "", "verdict": "Unverified", "do_not_call": False, "team_id": None,
            "contacts": {}, "last_call": {"meaning": last_call, "on": str(date.today() - timedelta(days=days))} if last_call else None, "property": {"address": address, "city": "Tampa", "region": "FL", "postal_code": "33602", "details": details or {}}, **more}


LISTS = {
    PHONES: [
        lead(1, "Sarah Johnson", "(813) 274-6610", "1842 Palm Avenue", "reached"),
        lead(2, "Michael Bennett", "(813) 274-6621", "620 Willow Street", "wrong_number"),
        lead(3, "Nora Diaz", "(813) 555-0104", "77 Bay Road"),
        lead(4, "Owen Price", "", "4 Oak Court"),
        lead(5, "Ruth Lane", "(813) 274-6688", "9 Cedar Way", "do_not_call"),
        lead(6, "Already Blocked", "(813) 274-6699", "11 Cedar Way", "reached", do_not_call=True, verdict="Do not call"),
        lead(7, "Two Phones", "(813) 274-6633", "15 Elm St", "disconnected", contacts={"phones": [{"number": "(813) 274-6633"}, {"number": "(813) 274-6644"}]}),
        lead(8, "Sarah Johnson", "(813) 274-6610", "1842 Palm Avenue"),
        lead(9, "=HYPERLINK(1), \"quoted\"\nnext line", "(813) 274-6655", "19 Elm St"),
        lead(10, "Reached Lately", "(813) 274-6656", "21 Elm St", "reached"),
        lead(11, "Reached Long Ago", "(813) 274-6657", "23 Elm St", "reached", days=400),
    ],
    OWNERS: [
        lead(1, "Pat Lee", "", "1 First St", details={"vacancy": "Yes"}),
        lead(2, "Pat Lee", "", "1 First St"),
        lead(3, "Tampa Housing Authority", "", "8 Second St"),
        lead(4, "Kim Fox", "", "9 Third St"),
    ],
    EMPTY: [],
    # What one lead says about another, far apart in the list: the same lead again, a wrong number, a do-not-call, an office's number.
    LONG: [
        lead(1, "Sarah Johnson", "(813) 274-6610", "1842 Palm Avenue"),
        lead(2, "Michael Bennett", "(813) 274-6621", "620 Willow Street", "wrong_number"),
        lead(3, "Ruth Lane", "(813) 274-6688", "9 Cedar Way", "do_not_call"),
        *[lead(n, f"Person{chr(65 + n)} Family{chr(65 + n)}", f"(813) 274-7{n:03d}", f"{n * 10} Elm St") for n in range(4, 24)],
        *[lead(n, f"Office{chr(65 + n)} Staff{chr(65 + n)}", "(813) 274-6600", f"{n * 10} Oak St", "wrong_number" if n == 24 else None) for n in range(24, 36)],
        lead(36, "Ana Other", "+1 813 274 6621", "5 Bay Road"),
        lead(37, "Luis Other", "8132746688", "6 Bay Road"),
        lead(38, "Johnson Sarah", "(813) 274-6699", "1842 Palm Ave"),
        lead(39, "Nobody Home", "", "7 Bay Road"),
    ],
}


class Core(BaseHTTPRequestHandler):
    """What the service asks of crm-core: /api/v1/me, check-leads, credits and /sync/push."""
    pushed: list = []
    broken = False
    expired: set = set()
    slow = 0.0
    charges: list = []  # what was asked of the agency's credits
    credits_left = True

    def _send(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("content-length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _who(self):
        token = self.headers.get("authorization", "").removeprefix("Bearer ")
        name = token.split(".")[0]
        if token in Core.expired or name not in PEOPLE:
            self._send(401, {"error": {"code": "unauthorized", "message": "Sign in again."}})
            return None
        return PEOPLE[name]

    def do_GET(self):  # noqa: N802
        if not (who := self._who()):
            return
        path, _, query = self.path.partition("?")
        if path == "/api/v1/me":
            self._send(200, {"organization_id": who[1], "user": {"id": who[0]}, "capabilities": who[2]})
            return
        time.sleep(Core.slow)
        project = path.split("/")[4]
        asked = dict(part.split("=") for part in query.split("&"))
        if project == BIG:
            self._send(200, {"total": checks.MAX_LEADS + 1, "leads": LISTS[PHONES][:1], "next": ""})
            return
        found = [item for item in LISTS[project] if item["id"] > asked["after"]][:4]  # small pages, so a list takes several
        answer = {"leads": found, "next": found[-1]["id"] if len(found) == 4 else ""}
        self._send(200, answer if asked["after"] else {**answer, "total": len(LISTS[project])})

    def do_POST(self):  # noqa: N802
        body = json.loads(self.rfile.read(int(self.headers["content-length"])))
        if not self._who():
            return
        if self.path == "/api/v1/credits/use":
            Core.charges.append(body)
            if Core.credits_left:
                self._send(200, {"ok": True})
            else:
                self._send(402, {"error": {"code": "limit_reached", "message": "Not enough skip tracing credits left this period: 0 left, and this needs 11."}})
            return
        results = []
        for op in body["operations"]:
            seen = any(op["id"] == old["id"] for old in Core.pushed)
            if not seen:
                Core.pushed.append(op)
            results.append({"id": op["id"], "status": "duplicate", "original_status": "applied"} if seen else {"id": op["id"], "status": "applied"})
        if Core.broken:  # applied, but the answer never arrives
            self._send(500, {"error": {"code": "internal", "message": "Something went wrong on our side."}})
            return
        self._send(200, {"results": results})

    def log_message(self, *args):
        pass


class Quiet(server.Handler):
    def log_message(self, *args):
        pass


def serve(handler):
    running = ThreadingHTTPServer(("127.0.0.1", 0), handler)
    threading.Thread(target=running.serve_forever, daemon=True).start()
    return running, f"http://127.0.0.1:{running.server_port}"


class TestChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp, cls.own = tempfile.tempdir, tempfile.TemporaryDirectory()
        tempfile.tempdir = cls.own.name  # never the folders of another check on this computer
        cls.core, url = serve(Core)
        os.environ.update(CORE_URL=url, CORS_ORIGINS="https://app.example.com")
        cls.service, cls.url = serve(Quiet)

    @classmethod
    def tearDownClass(cls):
        for running in (cls.core, cls.service):
            running.shutdown()
            running.server_close()
        cls.forget_all()
        tempfile.tempdir = cls.temp
        cls.own.cleanup()

    @staticmethod
    def forget_all():
        with server.CHECKS.lock:
            for check in [c for c in server.CHECKS.known.values() if c.state not in (*checks.OPEN, "saving")]:
                server.CHECKS.forget(check)

    def setUp(self):
        self.forget_all()
        Core.pushed, Core.broken, Core.expired, Core.slow, Core.charges, Core.credits_left = [], False, set(), 0.0, [], True

    def ask(self, method, path, body=None, who="alice", org=ORG):
        request = urllib.request.Request(self.url + path, method=method, data=None if body is None else json.dumps(body).encode(),
                                         headers={"x-callerwhale-org": org, "origin": "https://app.example.com", **({"authorization": f"Bearer {who}"} if who else {})})
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                return response.status, json.load(response)
        except urllib.error.HTTPError as error:
            with error:
                return error.code, json.load(error)

    def until(self, check_id, *states, who="alice"):
        for _ in range(1200):
            status, check = self.ask("GET", f"{server.BASE}/{check_id}", who=who)
            self.assertEqual(status, 200, check)
            if check["state"] in states:
                return check
            time.sleep(0.05)
        self.fail(f"the check stayed {check}")

    def check(self, project, **options):
        status, check = self.ask("POST", server.BASE, {"project_id": project, **options})
        self.assertEqual(status, 202, check)
        return self.until(check["id"], "done", "failed")

    def test_a_whole_list_is_checked_and_its_verdicts_saved(self):
        check = self.check(PHONES)
        self.assertEqual((check["state"], check["rows"], check["no_phones"]), ("done", 11, False), check)
        page = self.ask("GET", f"{server.BASE}/{check['id']}/rows")[1]
        verdicts = {int(row["id"][-12:]): row["verdict"] for row in page["rows"]}
        self.assertEqual(verdicts[2], "Wrong number")
        self.assertEqual(verdicts[3], "Wrong number", "a reserved 555-01xx number is not callable")
        self.assertEqual(verdicts[4], "No phone")
        self.assertEqual(verdicts[5], "Do not call")
        self.assertEqual(verdicts[6], "Do not call", "a lead marked do not call stays so, whatever its number says")
        self.assertEqual(verdicts[7], "Unverified", "its second number is still worth a call")
        self.assertIn("Possible duplicate", (verdicts[1], verdicts[8]))
        self.assertEqual((verdicts[10], verdicts[11]), ("Ready to call", "Needs review"), "an answer counts by how long ago it was")
        why = next(row["why"] for row in page["rows"] if row["name"] == "Reached Lately")
        self.assertTrue(str(date.today() - timedelta(days=10)) in why and "T00:00" not in why, why)
        self.assertEqual(verdicts[9], "Unverified", "a name with commas, quotes and a new line moves no other lead's result")
        self.assertEqual(check["counts"], {v: list(verdicts.values()).count(v) for v in verdicts.values()})
        self.assertEqual(set(page["rows"][0]), {"id", "name", "verdict", "why"}, "no phone numbers leave in the results")

        self.assertEqual(self.ask("POST", f"{server.BASE}/{check['id']}/save")[0], 202)
        saved = self.until(check["id"], "saved")
        changed = {int(op["payload"]["id"][-12:]): op for op in Core.pushed}
        self.assertEqual(set(changed), {n for n, v in verdicts.items() if v != "Unverified"} - {6}, "only changed verdicts, never a blocked lead")
        self.assertEqual(saved["saved"], {"changed": len(changed), "kept": 0})
        self.assertEqual((changed[5]["kind"], changed[5]["payload"]["base"]), ("lead.verdict", "Unverified"))
        self.assertEqual(self.ask("POST", f"{server.BASE}/{check['id']}/save")[0], 409, "a saved check is not saved again")

    def test_a_save_that_fails_can_be_finished_without_applying_twice(self):
        check = self.check(PHONES)
        Core.broken = True
        self.ask("POST", f"{server.BASE}/{check['id']}/save")
        self.assertIn("Save again", self.until(check["id"], "done")["error"])
        applied = len(Core.pushed)
        Core.broken = False
        self.ask("POST", f"{server.BASE}/{check['id']}/save")
        self.assertEqual(self.until(check["id"], "saved")["saved"], {"changed": applied, "kept": 0})
        self.assertEqual(len(Core.pushed), applied, "every verdict was sent again under its first id")

    def test_a_list_without_numbers_is_told_by_owner(self):
        check = self.check(OWNERS)
        self.assertEqual((check["state"], check["no_phones"]), ("done", True), check)
        self.assertEqual(check["owners"]["vacant"], 1)
        rows = self.ask("GET", f"{server.BASE}/{check['id']}/rows")[1]["rows"]
        self.assertEqual({row["name"]: row["verdict"] for row in rows if row["name"] != "Pat Lee"}, {"Tampa Housing Authority": "Not a lead", "Kim Fox": "No phone"})
        self.assertEqual(sorted(row["verdict"] for row in rows if row["name"] == "Pat Lee"), ["No phone", "Possible duplicate"])
        self.assertEqual(self.check(OWNERS, duplicates=False)["counts"], {"No phone": 4})

    def test_a_long_list_is_checked_in_parts_with_the_same_result(self):
        whole = self.check(LONG)
        rows = self.ask("GET", f"{server.BASE}/{whole['id']}/rows")[1]["rows"]
        size, checks.PART_LEADS = checks.PART_LEADS, 6
        try:
            inside = self.check(LONG)
            owners = self.check(OWNERS)
        finally:
            checks.PART_LEADS = size
        self.assertEqual((inside["state"], inside["rows"], inside["counts"]), ("done", 39, whole["counts"]), inside)
        in_parts = self.ask("GET", f"{server.BASE}/{inside['id']}/rows")[1]["rows"]
        self.assertEqual({r["id"]: r["verdict"] for r in in_parts}, {r["id"]: r["verdict"] for r in rows})
        verdicts = {int(r["id"][-12:]): r["verdict"] for r in in_parts}
        self.assertEqual((verdicts[36], verdicts[37]), ("Wrong number", "Do not call"), "a call to the same number counts wherever its lead is in the list")
        self.assertEqual({verdicts[n] for n in range(24, 36)}, {"Wrong number"}, "also for a number on more leads than a part takes")
        self.assertIn("Possible duplicate", (verdicts[1], verdicts[38]))
        self.assertEqual(owners["counts"], {"No phone": 2, "Possible duplicate": 1, "Not a lead": 1})

    def test_a_reason_names_the_rows_of_the_whole_list(self):
        self.assertEqual(parts.whole_list_rows("Duplicate of row 2; rows 3, 4 have a phone this row does not", [10, 20, 30]), "Duplicate of row 12; rows 22, 32 have a phone this row does not")

    def test_nobody_reaches_anothers_check(self):
        check = self.check(PHONES)
        path = f"{server.BASE}/{check['id']}"
        for who, org, want in ((None, ORG, 401), ("nobody", ORG, 401), ("bob", ORG, 403), ("dana", ORG, 404), ("carol", OTHER_ORG, 404), ("carol", ORG, 403), ("alice", "x", 400)):
            for method, at in (("GET", path), ("GET", path + "/rows"), ("POST", path + "/save"), ("POST", path + "/cancel")):
                self.assertEqual(self.ask(method, at, who=who, org=org)[0], want, (who, org, at))
        self.assertIsNone(self.ask("GET", f"{server.BASE}?project_id={PHONES}", who="dana")[1]["check"])
        self.assertEqual(self.ask("GET", f"{server.BASE}?project_id={PHONES}")[1]["check"]["id"], check["id"], "its own person finds it again")

    def test_a_workspace_runs_a_few_checks_and_each_can_be_cancelled(self):
        Core.slow = 0.5
        check = self.ask("POST", server.BASE, {"project_id": PHONES})[1]
        status, refused = self.ask("POST", server.BASE, {"project_id": PHONES})
        self.assertEqual((status, refused["error"]["message"]), (409, "This list is already being checked. Wait for it to finish, or cancel it."))
        more = [(self.ask("POST", server.BASE, {"project_id": project}, who="dana")[1]["id"], "dana") for project in (PHONES, OWNERS)]
        status, refused = self.ask("POST", server.BASE, {"project_id": LONG}, who="dana")
        self.assertEqual((status, refused["error"]["code"]), (409, "check_running"), "three are running")
        self.assertEqual(self.ask("POST", f"{server.BASE}/{check['id']}/cancel")[1]["state"], "cancelled")
        self.assertEqual(self.ask("POST", f"{server.BASE}/{check['id']}/save")[0], 409)
        Core.slow = 0.0
        for check_id, who in more:
            self.assertEqual(self.until(check_id, "done", "failed", who=who)["state"], "done", "the others go on")

    def test_a_short_list_does_not_wait_behind_a_long_one(self):
        held = checks.Check(OTHER_ORG, "someone", LONG, "")
        checks.LONG.take(held)  # as if another agency's long list was being checked
        try:
            with patch.object(checks, "SHORT_LEADS", 11):
                long = self.ask("POST", server.BASE, {"project_id": LONG})[1]
                self.assertEqual(self.check(PHONES)["state"], "done", "11 leads: a short list")
                waiting = self.until(long["id"], "queued")
                self.assertEqual((waiting["state"], waiting["ahead"]), ("queued", 1))
        finally:
            checks.LONG.leave(held)
        self.assertEqual(self.until(long["id"], "done", "failed")["state"], "done")
        self.assertEqual((checks.LONG.running, checks.LONG.line, checks.SHORT.running), ([], [], []))

    def test_no_workspace_holds_up_the_queue(self):
        lane = checks.Lane(1)
        one, two, three, other = (checks.Check(org, "u", str(n), "") for n, org in enumerate((ORG, ORG, ORG, OTHER_ORG)))
        lane.running, lane.line = [one], [two, three, other]
        self.assertEqual(lane.order(), [other, two, three])
        self.assertEqual([lane.ahead(c) for c in (two, three, other, one)], [2, 3, 1, 0])

    def test_results_wait_to_be_saved_also_through_a_restart(self):
        check = self.check(PHONES)
        rows = self.ask("GET", f"{server.BASE}/{check['id']}/rows")[1]
        known = server.CHECKS.known[check["id"]]
        known.touched -= 6 * 24 * 3600  # days later
        self.assertEqual(self.ask("GET", f"{server.BASE}?project_id={PHONES}")[1]["check"]["id"], check["id"])

        def restart():
            for old in server.CHECKS.known.values():
                if old.results:
                    old.results.db.close()
            server.CHECKS.known = {}
            (checks.results_folder() / "half.making").write_text("half written")
            server.CHECKS.restore()

        restart()
        found = self.ask("GET", f"{server.BASE}?project_id={PHONES}")[1]["check"]
        self.assertEqual({k: found[k] for k in ("id", "state", "rows", "counts", "error")}, {k: check[k] for k in ("id", "state", "rows", "counts", "error")})
        self.assertEqual(self.ask("GET", f"{server.BASE}/{check['id']}/rows")[1], rows)
        self.assertEqual(self.ask("GET", f"{server.BASE}/{check['id']}", who="dana")[0], 404, "still only their own")
        self.assertFalse((checks.results_folder() / "half.making").exists())
        # Stopped in the middle of saving: it goes on, and applies nothing twice.
        with patch.object(checks, "SAVE_BATCH", 2):
            Core.broken = True
            self.ask("POST", f"{server.BASE}/{check['id']}/save")
            self.until(check["id"], "done")
            Core.broken = False
            restart()
            self.ask("POST", f"{server.BASE}/{check['id']}/save")
            saved = self.until(check["id"], "saved")
        self.assertEqual(saved["saved"]["kept"], 0)
        self.assertEqual(len({op["id"] for op in Core.pushed}), len(Core.pushed))
        restart()
        self.assertEqual(self.ask("GET", f"{server.BASE}?project_id={PHONES}")[1]["check"]["state"], "saved")
        # An hour after it was saved, and a week after one that never was, nothing is left of either.
        kept = self.check(OWNERS)
        for check_id, late in ((check["id"], server.KEEP_SECONDS + 1), (kept["id"], server.KEEP_UNSAVED_SECONDS + 1)):
            server.CHECKS.known[check_id].touched -= late
            self.assertEqual(self.ask("GET", f"{server.BASE}/{check_id}")[0], 404)
            self.assertFalse((checks.results_folder() / f"{check_id}.sqlite3").exists())

    def test_a_place_that_cannot_be_written_to_does_not_stop_a_check(self):
        with tempfile.NamedTemporaryFile() as taken, patch.dict(os.environ, RESULTS_DIR=taken.name):  # a file where the folder should be
            self.assertEqual(self.check(PHONES)["state"], "done")
        with tempfile.TemporaryDirectory() as volume, patch.dict(os.environ, RESULTS_DIR=volume):
            self.assertEqual(checks.results_folder(), Path(volume))

    def test_too_many_results_push_out_saved_ones_first(self):
        first, second = self.check(PHONES), self.check(OWNERS)
        self.ask("POST", f"{server.BASE}/{second['id']}/save")
        self.until(second["id"], "saved")
        with patch.object(server, "KEEP_RESULTS", 1):
            self.assertEqual(self.ask("GET", f"{server.BASE}/{first['id']}")[0], 200)
        self.assertEqual(list(server.CHECKS.known), [first["id"]])

    def test_a_list_is_paid_for_once_until_it_brings_results(self):
        Core.credits_left = False
        refused = self.check(PHONES)
        self.assertEqual((refused["state"], refused["error"]), ("failed", "Not enough skip tracing credits left this period: 0 left, and this needs 11."))
        Core.credits_left = True
        with patch.object(checks, "run_part", side_effect=RuntimeError):
            broken = self.check(PHONES)
        self.assertEqual(broken["state"], "failed")
        done = self.check(PHONES)
        self.assertEqual(done["state"], "done")
        self.check(PHONES)
        asked = [charge["request_id"] for charge in Core.charges]
        self.assertNotEqual(asked[0], asked[1], "a refused charge took nothing")
        self.assertEqual(asked[1], asked[2], "the check that failed was paid for")
        self.assertNotEqual(asked[2], asked[3], "a new check of a list that had results")
        self.assertTrue(all(charge["credits"] == 11 for charge in Core.charges))

    def test_a_sign_in_that_ran_out_is_replaced_by_the_pages_newer_one(self):
        Core.slow = 0.3
        check = self.ask("POST", server.BASE, {"project_id": PHONES}, who="alice.1")[1]
        Core.expired = {"alice.1"}
        self.assertEqual(self.until(check["id"], "done", "failed", who="alice.2")["state"], "done")

    def test_what_cannot_be_checked_says_why(self):
        self.assertIn("no leads", self.check(EMPTY)["error"])
        self.assertIn("split the list", self.check(BIG)["error"])
        for body in ({}, {"project_id": "x"}, {"project_id": PHONES, "region": "FR"}, {"project_id": PHONES, "duplicates": "yes"}):
            self.assertEqual(self.ask("POST", server.BASE, body)[0], 400, body)

    def test_nothing_of_a_list_stays_behind(self):
        stopped = Path(tempfile.mkdtemp(prefix=checks.FOLDER))  # as a check leaves it when its container is stopped
        (stopped / "list.csv").write_text("Owner name")
        checks.remove_leftovers()
        self.assertFalse(stopped.exists())
        self.check(PHONES)
        for _ in range(100):
            left = list(Path(tempfile.gettempdir()).glob(checks.FOLDER + "*"))
            if not left:
                break
            time.sleep(0.05)
        self.assertEqual(left, [])

    def send(self, kind, name, data, who="alice", org=ORG, offset=0, key=None):
        key = key or str(uuid.uuid4())
        request = urllib.request.Request(f"{self.url}{server.FILES}?id={key}&kind={kind}&name={name}&offset={offset}", method="POST", data=data,
                                         headers={"x-callerwhale-org": org, "authorization": f"Bearer {who}", "content-type": "application/octet-stream"})
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                return response.status, {**json.load(response), "key": key}
        except urllib.error.HTTPError as error:
            with error:
                return error.code, json.load(error)

    def test_the_agencys_registry_and_number_blocks_are_checked(self):
        zipped = io.BytesIO()
        with zipfile.ZipFile(zipped, "w") as archive:
            archive.writestr("813.txt", "813,2746610\n")  # Sarah Johnson, whom the call log says can be called
        data = zipped.getvalue()
        status, first = self.send("dnc_registry", "registry.zip", data[:20])
        self.assertEqual(status, 200, first)
        self.assertEqual(self.send("dnc_registry", "registry.zip", data[20:], offset=20, key=first["key"])[1]["size"], len(data))
        # Only 813-274 is given out, so 555 and nothing else is flagged; Two Phones' second number is in the block too.
        blocks = self.send("nanpa_blocks", "blocks.txt", b"NPA-NXX\tUse\n813-555\tUT\n813-274\tVC\n")[1]["key"]
        check = self.check(PHONES, files=[first["key"], blocks])
        self.assertEqual(check["state"], "done", check)
        self.assertEqual((check["registry"], check["blocks"]), ({"area_codes": ["813"], "numbers": 1}, 1))
        rows = {int(row["id"][-12:]): row for row in self.ask("GET", f"{server.BASE}/{check['id']}/rows")[1]["rows"]}
        self.assertEqual(rows[1]["verdict"], "Do not call", rows[1])
        self.assertIn("DNC", rows[1]["why"])
        self.assertEqual(rows[10]["verdict"], "Ready to call", "a call that reached someone outweighs a block that looks unused")
        self.assertIn("not assigned to any carrier", rows[9]["why"])
        # Another check of the same list knows nothing of those files.
        again = self.check(PHONES)
        self.assertEqual((again["registry"], again["blocks"]), (None, 0))
        self.assertEqual(list(Path(tempfile.gettempdir()).glob(checks.FOLDER + "file-*")), [])

    def test_files_belong_to_who_sent_them_and_a_wrong_one_costs_nothing(self):
        self.assertEqual(self.send("dnc_registry", "a.exe", b"x")[0], 400)
        self.assertEqual(self.send("dnc_registry", "a.txt", b"x", offset=5)[0], 409)
        key = self.send("dnc_registry", "a.txt", b"no numbers here\n")[1]["key"]
        for who, org in (("carol", OTHER_ORG), ("dana", ORG)):
            self.assertEqual(self.ask("POST", server.BASE, {"project_id": PHONES, "files": [key]}, who=who, org=org)[0], 400)
            self.assertEqual(self.send("dnc_registry", "a.txt", b"8132746610\n", who=who, org=org, key=key)[0], 404)
        check = self.check(PHONES, files=[key])
        self.assertEqual(check["state"], "failed", check)
        self.assertIn("No ten-digit phone numbers", check["error"])

    def test_health_needs_no_sign_in_and_answers_the_page_origin(self):
        self.assertEqual(server.route("GET", "/healthz", {}, {}, b""), (200, {"ok": True, "service": "skip-tracing"}))
        request = urllib.request.Request(self.url + server.BASE, method="OPTIONS", headers={"origin": "https://app.example.com"})
        with urllib.request.urlopen(request) as response:
            self.assertEqual(response.headers["access-control-allow-origin"], "https://app.example.com")


class TestTheSameAsThePage(unittest.TestCase):
    def test_the_headings_are_the_pages(self):
        page = (Path(__file__).resolve().parents[3] / "apps/crm/src/remote/lead-list.ts").read_text(encoding="utf-8")
        for heading, _ in checks.COLUMNS:
            if heading != "Call date" and not heading.startswith(("Phone ", "Owner 2", "Owner 3", "Owner 4")):
                self.assertIn(f'["{heading}",', page)

    def test_a_reason_never_shows_a_number(self):
        for number in ("+18132746610", "(813) 274-6610", "813-274-6610", "813.274.6610", "+44 20 7946 0958"):
            self.assertEqual(checks.in_words(f"Also {number}, seen before"), "Also a number, seen before")
        self.assertEqual(checks.in_words("reached · 2026-12-05T00:00:00+00:00 · list"), "reached · 2026-12-05")

    def test_verdicts_are_read_as_the_page_reads_them(self):
        base = {"Phone (verdict)": "corroborated", "Phone (why)": "", "Best phone": "+18132746610", "Best phone verdict": "corroborated"}
        for raw, want in (({}, "No phone"), (base, "Ready to call"), ({**base, "Best phone verdict": "unverified"}, "Unverified"),
                          ({**base, "Best phone verdict": "suspicious"}, "Needs review"), ({**base, "Phone evidence warnings": "old"}, "Needs review"),
                          ({**base, "Duplicate status": "Possible repeat of row 2"}, "Possible duplicate"), ({**base, "Best phone": ""}, "Wrong number"),
                          ({**base, "Best phone": "", "Phone (why)": "Do not call"}, "Do not call"), ({**base, "Best phone": "", "Best phone permission": "DNC"}, "Do not call")):
            self.assertEqual(checks.crm_verdict(raw), want, raw)


if __name__ == "__main__":
    unittest.main()
