"""Upload pieces must exist on worker storage before the job can be queued."""
import hashlib
import io
import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
import upload_api  # noqa: E402

JOB_ID = "11111111-1111-4111-8111-111111111111"
ORG_ID = "22222222-2222-4222-8222-222222222222"
USER_ID = "33333333-3333-4333-8333-333333333333"


class FakeConnection:
    def __init__(self, size):
        self.job = {"id": JOB_ID, "status": "uploading", "filename": "owners.csv", "size": size, "total_chunks": 1}
        self.pieces = {}
        self.queued = False

    def __enter__(self):
        return self

    def __exit__(self, *_):
        return False

    def commit(self):
        pass

    def execute(self, query, args):
        if query.startswith("INSERT INTO importing.chunks"):
            self.pieces[args[1]] = {"n": args[1], "size": args[2]}
        elif query.startswith("UPDATE importing.jobs SET status"):
            self.job["status"] = "failed" if "'failed'" in query else "queued"
            self.queued = "'queued'" in query
        elif query.startswith("SELECT n, size"):
            return FakeResult(list(self.pieces.values()))
        elif query.startswith("SELECT id::text, org_id::text"):
            return FakeResult([])  # nothing ahead in the queue
        elif query.startswith("SELECT id::text"):
            return FakeResult([self.job])
        elif query.startswith(("SELECT count(*) AS n", "SELECT coalesce(sum(size)")):
            return FakeResult([{"n": 0}])
        elif query.startswith("UPDATE importing.jobs SET project_id"):
            self.project = args[0]
        elif query.startswith("INSERT INTO importing.jobs"):
            self.inserted = args
            return FakeResult([{"id": JOB_ID}])
        return FakeResult([])


class FakeResult:
    def __init__(self, rows):
        self.rows = rows

    def fetchone(self):
        return self.rows[0] if self.rows else None

    def fetchall(self):
        return self.rows

    def __iter__(self):
        return iter(self.rows)


class Handler:
    def __init__(self, data, digest=None):
        self.rfile = io.BytesIO(data)
        self.headers = {"Content-Length": str(len(data)), "x-chunk-sha256": digest or hashlib.sha256(data).hexdigest()}


class UploadTest(unittest.TestCase):
    def test_a_list_the_disk_could_not_hold_is_refused(self):
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}),                 patch.object(upload_api.shutil, "disk_usage", return_value=type("U", (), {"free": 1 << 20})()):
            with self.assertRaises(upload_api.APIError) as caught:
                upload_api.check_space(10 << 20)
        self.assertEqual(caught.exception.status, 507)

    def test_a_full_disk_while_a_piece_arrives_is_a_clear_refusal(self):
        import errno

        class Full(Handler):
            def __init__(self):
                super().__init__(b"abc")
                self.rfile = type("R", (), {"read": lambda self, n: (_ for _ in ()).throw(OSError(errno.ENOSPC, "full"))})()

        conn = FakeConnection(3)
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}),                 patch.object(upload_api, "database", return_value=conn),                 patch.object(upload_api, "get_job", side_effect=lambda *_: dict(conn.job)):
            with self.assertRaises(upload_api.APIError) as caught:
                upload_api.chunk(Full(), {"organization_id": ORG_ID, "user": {"id": USER_ID}}, JOB_ID, "0")
        self.assertEqual(caught.exception.status, 507)

    def test_start_creates_project_through_core_and_job_in_worker_database(self):
        body = json.dumps({"filename": "owners.csv", "size": 42, "name": "Owners"}).encode()
        handler = Handler(body)
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"], "team_ids": []}
        conn = FakeConnection(42)
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}), \
                patch.object(upload_api, "database", return_value=conn), \
                patch.object(upload_api, "core_request", return_value={"id": ORG_ID}) as core:
            with patch.object(upload_api, "get_job", side_effect=lambda *_: dict(conn.job)):
                job = upload_api.start(handler, me)
                self.assertEqual(job["id"], JOB_ID)
                self.assertEqual(job["received"], [])
                self.assertTrue((Path(tmp) / JOB_ID).is_dir())
                self.assertEqual([call.args[1:] for call in core.call_args_list], [("GET", "/api/v1/imports/allowed"), ("POST", "/api/v1/projects", {"name": "Owners"})])

    def test_a_plan_without_room_refuses_before_anything_is_kept(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"], "team_ids": []}
        body = {"filename": "owners.csv", "size": 42, "name": "Owners"}
        full = upload_api.APIError(402, "Your plan brings in 5 lists a month and this month's are used.", "limit_reached")
        with patch.object(upload_api, "core_request", side_effect=full) as core, patch.object(upload_api, "database") as database:
            with self.assertRaises(upload_api.APIError) as caught:
                upload_api.start(Handler(json.dumps(body).encode()), me)
        self.assertEqual((caught.exception.status, caught.exception.code), (402, "limit_reached"))
        self.assertEqual(core.call_count, 1)
        database.assert_not_called()

    def test_a_crm_that_does_not_know_the_question_yet_does_not_stop_a_list(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"], "team_ids": []}
        conn = FakeConnection(42)
        answers = [upload_api.APIError(404, "The CRM refused this request."), {"id": ORG_ID}]
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}), \
                patch.object(upload_api, "database", return_value=conn), \
                patch.object(upload_api, "core_request", side_effect=answers), \
                patch.object(upload_api, "get_job", side_effect=lambda *_: dict(conn.job)):
            job = upload_api.start(Handler(json.dumps({"filename": "owners.csv", "size": 42, "name": "Owners"}).encode()), me)
        self.assertEqual(job["id"], JOB_ID)

    def test_an_agency_the_carriers_have_not_verified_cannot_start_an_import(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"], "carrier": {"may_import": False}}
        with self.assertRaises(upload_api.APIError) as caught:
            upload_api.start(Handler(b"{}"), me)
        self.assertEqual((caught.exception.status, caught.exception.code), (403, "carrier_check"))

    def test_only_worker_owned_complete_pieces_can_be_queued(self):
        data = b"name,phone\nPat,555-0100\n"
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"]}
        conn = FakeConnection(len(data))
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}), \
                patch.object(upload_api, "database", return_value=conn):
            with patch.object(upload_api, "get_job", side_effect=lambda *_: dict(conn.job)):
                with self.assertRaises(upload_api.APIError):
                    upload_api.complete(me, JOB_ID)
                with self.assertRaises(upload_api.APIError) as damaged:
                    upload_api.chunk(Handler(data, hashlib.sha256(b"wrong").hexdigest()), me, JOB_ID, "0")
                self.assertEqual(damaged.exception.status, 422)
                self.assertEqual(list(Path(tmp).rglob("*.part")), [])
                self.assertEqual(upload_api.chunk(Handler(data), me, JOB_ID, "0"), {"n": 0, "stored": True})
                piece = Path(tmp) / JOB_ID / "0.part"
                self.assertEqual(piece.read_bytes(), data)
                self.assertEqual(upload_api.reply(conn, me, JOB_ID)["received"], [0])
                piece.unlink()
                self.assertEqual(upload_api.reply(conn, me, JOB_ID)["received"], [])
                with self.assertRaises(upload_api.APIError):
                    upload_api.complete(me, JOB_ID)
                self.assertFalse(conn.queued)
                piece.write_bytes(data)
                piece.write_bytes(b"MZ" + data[2:])  # a program with a list's name
                with self.assertRaises(upload_api.APIError) as program:
                    upload_api.complete(me, JOB_ID)
                self.assertEqual((program.exception.status, program.exception.code), (400, "not_a_list"))
                self.assertFalse(conn.queued)
                self.assertEqual(conn.job["status"], "failed")
                self.assertFalse(piece.exists())
                conn.job["status"] = "uploading"
                piece.parent.mkdir()
                piece.write_bytes(data)
                self.assertEqual(upload_api.complete(me, JOB_ID)["status"], "queued")
                self.assertTrue(conn.queued)

    def test_a_file_is_the_list_its_name_says(self):
        xls = b"\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"
        for extension, top in ((".csv", b"name,phone\n"), (".csv", "\ufeffاسم,هاتف".encode()), (".csv", "name,phone".encode("utf-16")), (".txt", "José".encode("cp1252")),
                               (".xlsx", b"PK\x03\x04rest"), (".xls", xls), (".xls", b"\x09\x08\x10\x00")):
            self.assertEqual(upload_api.not_a_list(extension, top), "", (extension, top))
        for extension, top in ((".csv", b"MZ\x90\x00"), (".csv", b"PK\x03\x04"), (".txt", b"%PDF-1.7"), (".csv", b"\x7fELF"), (".csv", b"a,b\n\x00\x01"), (".csv", xls),
                               (".xlsx", b"MZ\x90"), (".xlsx", b"<html>"), (".xlsx", xls), (".xls", b"<html><table>"), (".xls", b"PK\x03\x04")):
            self.assertTrue(upload_api.not_a_list(extension, top), (extension, top))

    def test_a_name_no_database_keeps_and_an_xls_too_big_to_read_are_refused(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "capabilities": ["import"], "team_ids": []}
        for body in ({"filename": "a\x00.csv", "size": 5}, {"filename": "a.csv", "name": "a\nb", "size": 5}, {"filename": "x" * 400 + ".csv", "size": 5, "name": "x"},
                     {"filename": "old.xls", "size": upload_api.MAX_XLS + 1}):
            with self.assertRaises(upload_api.APIError) as caught:
                upload_api.start(Handler(json.dumps(body).encode()), me)
            self.assertEqual(caught.exception.status, 400, body["filename"][:10])
        with self.assertRaises(upload_api.APIError) as deep:
            upload_api.start(Handler(b"[" * 60000), me)
        self.assertEqual(deep.exception.status, 400)


if __name__ == "__main__":
    unittest.main()


TEAM_A = "44444444-4444-4444-8444-444444444444"
TEAM_B = "55555555-5555-4555-8555-555555555555"


class TeamChoiceTest(unittest.TestCase):
    """A list belongs to the team chosen at import (D110): one of the person's teams, or any team for the owner or an admin."""

    def start(self, me, team, teams=(), folder_fails=False):
        body = json.dumps({"filename": "owners.csv", "size": 42, "name": "Owners", "project_id": None, "team_id": team}).encode()
        conn = FakeConnection(42)
        self.conn = conn

        def core(_handler, method, path, *_):
            if method == "POST":
                self.lists_made += 1
                return {"id": "77777777-7777-4777-8777-777777777777"}
            if path == "/api/v1/admin/teams":
                return [{"id": t} for t in teams]
            return {"id": ORG_ID}
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, {"IMPORT_DIR": tmp}),                 patch.object(upload_api, "database", return_value=conn), patch.object(upload_api, "core_request", side_effect=core),                 patch.object(upload_api, "get_job", side_effect=lambda *_: dict(conn.job)):
            if folder_fails:
                with patch.object(upload_api, "job_folder", side_effect=OSError("disk gone")):
                    upload_api.start(Handler(body), me)
            upload_api.start(Handler(body), me)
        return conn.inserted[3]

    def test_an_import_that_fails_before_its_list_is_made_leaves_no_list(self):
        # The job's folder failing after the checks used to come after the list was made: an empty list was left (DAT-08).
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "scopes": ["own"], "team_ids": [TEAM_A]}
        with self.assertRaises(OSError):
            self.start(me, None, folder_fails=True)
        self.assertEqual(self.lists_made, 0)

    def test_a_new_list_is_put_on_its_job(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "scopes": ["own"], "team_ids": [TEAM_A]}
        self.start(me, None)
        self.assertEqual(self.lists_made, 1)
        self.assertEqual(self.conn.project, "77777777-7777-4777-8777-777777777777")

    def test_a_person_imports_into_one_of_their_teams(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "scopes": ["own"], "team_ids": [TEAM_A, TEAM_B]}
        self.assertEqual(self.start(me, TEAM_B), TEAM_B)
        self.assertEqual(self.start(me, None), TEAM_A)

    def setUp(self):
        self.lists_made = 0

    def test_not_into_someone_elses_team(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "scopes": ["own"], "team_ids": [TEAM_A]}
        with self.assertRaises(upload_api.APIError) as caught:
            self.start(me, TEAM_B)
        self.assertEqual(caught.exception.status, 403)
        # A refused import leaves no empty list behind in the CRM (DAT-08).
        self.assertEqual(self.lists_made, 0)

    def test_the_owner_imports_into_any_team_of_the_workspace(self):
        me = {"organization_id": ORG_ID, "user": {"id": USER_ID}, "scopes": ["organization"], "team_ids": []}
        self.assertEqual(self.start(me, TEAM_B, teams=[TEAM_A, TEAM_B]), TEAM_B)
        with self.assertRaises(upload_api.APIError):
            self.start(me, "66666666-6666-4666-8666-666666666666", teams=[TEAM_A])
        self.assertEqual(self.lists_made, 1)  # only the import that went ahead made one
