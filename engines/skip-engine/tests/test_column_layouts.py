"""The layouts lists commonly come in. The CRM (apps/crm) and the import (services/importing-worker) are tested with the same file."""
import json
from pathlib import Path

import pytest

from callerwhale_matching import skiptrace as engine
from callerwhale_service.datasets import propose_field_mappings

LAYOUTS = json.loads((Path(__file__).resolve().parents[3] / "contracts" / "column-layouts.json").read_text(encoding="utf-8"))
COLUMNS = {"firstName": "first_name_column", "lastName": "last_name_column", "address": "address_column", "city": "city_column", "region": "state_column",
           "zip": "zip_column", "mailingAddress": "mailing_address_column", "mailingCity": "mailing_city_column", "mailingRegion": "mailing_state_column",
           "mailingZip": "mailing_zip_column"}


@pytest.mark.parametrize("item", LAYOUTS, ids=lambda item: item["layout"])
def test_columns_are_suggested_as_what_they_are(item):
    rows = [dict(zip(item["columns"], cells)) for cells in item["rows"]]
    config = engine.suggest(rows, {p.source_field: p.role for p in propose_field_mappings(item["columns"])})["config"]
    assert sorted(config["phone_columns"]) == sorted(item["fields"]["phones"])
    for field, key in COLUMNS.items():
        assert (config.get(key) or None) == item["fields"].get(field), field


def test_an_agents_number_and_a_phones_type_are_not_phones():
    row = {"Phone": "7135553142", "Listing Agent Phone": "7135554455", "phoneType": "Mobile", "Phone DNC": "No", "Name": "Ana Lopez"}
    assert engine.suggest([row], {"Phone": "phone", "Name": "name"})["config"]["phone_columns"] == ["Phone"]
    assert engine.suggest([row], {})["config"]["phone_columns"] == ["Phone"]
