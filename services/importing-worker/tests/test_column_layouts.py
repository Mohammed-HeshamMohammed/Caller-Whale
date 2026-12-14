"""The layouts lists commonly come in. The CRM (apps/crm) and the Skip Tracing engine (engines/skip-engine) are tested with the same file."""
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import matching  # noqa: E402
import worker  # noqa: E402

LAYOUTS = json.loads((Path(__file__).resolve().parents[3] / "contracts" / "column-layouts.json").read_text(encoding="utf-8"))
FIELDS = {"name": "name", "firstName": "first_name", "lastName": "last_name", "address": "address", "unit": "unit", "city": "city", "region": "region",
          "zip": "zip", "parcel": "parcel"}
DETAILS = {"mailingAddress": "owner_mailing_address", "mailingCity": "owner_mailing_city", "mailingRegion": "owner_mailing_state", "mailingZip": "owner_mailing_zip"}


class Memory:
    """A connection that only answers what the workspace remembered: (heading key, field, used, answered since headings are read better)."""

    def __init__(self, *remembered) -> None:
        self.remembered = list(remembered)

    def cursor(self):
        return self

    def __enter__(self):
        return self

    def __exit__(self, *_):
        return None

    def execute(self, *_):
        return None

    def fetchall(self):
        return self.remembered

    def commit(self):
        return None


def described(columns, rows, *remembered):
    found = worker.describe_columns(Memory(*remembered), "job", columns, [len(rows)] * len(columns), [tuple(row) for row in rows], list(range(len(columns))))
    return {column["header"]: column["suggested"] for column in found}


class ColumnLayoutsTest(unittest.TestCase):
    def test_each_column_is_suggested_as_what_it_is(self) -> None:
        for item in LAYOUTS:
            with self.subTest(layout=item["layout"]):
                got = described(item["columns"], item["rows"])
                where = {field: [header for header, value in got.items() if value == field] for field in got.values() if field}
                for name, field in {**FIELDS, **DETAILS}.items():
                    expected = item["fields"].get(name)
                    self.assertEqual(where.get(field, []), [expected] if expected else [], name)
                self.assertEqual(where.get("phone", []), item["fields"]["phones"])
                self.assertEqual(where.get("email", []), item["fields"]["emails"])

    def test_a_heading_is_read_whole_or_not_at_all(self) -> None:
        for header in ("Phone 1 Type", "Phone 2 DNC", "Agent name", "Listing Agent Phone", "Property City State Zip", "Company Name", "Street Number", "Contact 2 Name"):
            self.assertIsNone(matching.suggest(header), header)
            self.assertIsNone(matching.source_detail(header), header)

    def test_cells_do_not_name_a_column_about_something_else(self) -> None:
        rows = [[f"787{n:02d}", f"(713) 314-25{n:02d}", f"787{n:02d}"] for n in range(10)]
        self.assertEqual(described(["Last Sale Amount 2", "Agent Phone", "Col7"], rows), {"Last Sale Amount 2": None, "Agent Phone": None, "Col7": "zip"})

    def test_a_full_address_is_used_only_when_nothing_better_is_there(self) -> None:
        self.assertEqual(matching.suggest_all(["Full Address", "Name"]), ["address", "name"])
        self.assertEqual(matching.suggest_all(["Full Address", "Property Address"]), [None, "address"])

    def test_an_old_misreading_is_not_remembered(self) -> None:
        rows = [["TX", "Yes"]] * 10
        columns = ["OWN_STATE", "Total Bathrooms"]
        old = [("own state", "region", True, False), ("total bathrooms", None, False, False)]
        self.assertEqual(described(columns, rows, *old), {"OWN_STATE": "owner_mailing_state", "Total Bathrooms": "bathrooms"})
        # The same answers given since are the person's own choice.
        self.assertEqual(described(columns, rows, *[(*item[:3], True) for item in old]), {"OWN_STATE": "region", "Total Bathrooms": None})


if __name__ == "__main__":
    unittest.main()
