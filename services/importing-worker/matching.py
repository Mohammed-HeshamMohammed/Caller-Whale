"""Which CRM field each source column is, from its header. The wording is the same as the CRM's own column matching
(apps/crm/src/field-vocabulary.ts): phrases are compared after case, punctuation and spacing are evened out,
so "Owner Name", "OWNER_NAME" and "ownerName" read the same. A column it does not know is suggested as "not used"."""
import re

# CRM field -> what people call it. Phones and emails may come from several columns (phone 1, phone 2).
VOCABULARY = {
    "name": ["name", "full name", "owner", "owner name", "owner full name", "primary owner", "owner 1", "customer", "customer name", "client",
             "client name", "contact", "contact name", "seller", "seller name", "homeowner", "home owner", "lead name", "person", "person name",
             "taxpayer", "taxpayer name", "deed holder", "grantee", "recipient", "full owner name"],
    "first_name": ["first name", "first", "fname", "given name", "forename", "owner first name", "owner 1 first name", "first name owner",
                   "customer first name", "client first name", "contact first name", "seller first name"],
    "last_name": ["last name", "last", "lname", "surname", "family name", "owner last name", "owner 1 last name", "last name owner",
                  "customer last name", "client last name", "contact last name", "seller last name"],
    "phone": ["phone", "phone number", "phone 1", "phone #", "alt phone", "alternate phone", "alternative phone", "telephone", "tel", "mobile", "mobile phone", "mobile number", "cell", "cell phone",
              "cellphone", "wireless", "landline", "contact number", "contact phone", "owner phone", "primary phone", "best phone", "home phone",
              "work phone", "number", "whatsapp", "owner mobile", "owner landline", "owner voip", "owner cell", "voip"],
    "email": ["email", "e mail", "email address", "owner email", "contact email", "primary email"],
    "address": ["address", "street address", "property address", "site address", "situs address", "address 1", "address line 1", "street",
                "location", "house address", "home address", "subject property address", "property street"],
    "unit": ["unit", "apartment", "apt", "suite", "address 2", "address line 2", "unit number"],
    "city": ["city", "town", "property city", "site city", "situs city"],
    "region": ["state", "region", "province", "property state", "site state", "state code"],
    "zip": ["zip", "zip code", "zipcode", "postal code", "postcode", "property zip", "site zip"],
    "country": ["country", "nation"],
    "latitude": ["latitude", "lat", "y"],
    "longitude": ["longitude", "long", "lng", "lon", "x"],
    "parcel": ["apn", "parcel", "parcel id", "parcel number", "pin", "folio", "tax id"],
    "value": ["value", "estimated value", "est value", "market value", "property value", "price", "avm", "estimated price", "assessed value",
              "total assessed value"],
    "source": ["source", "lead source", "list source", "origin"],
}
MULTIPLE = {"phone", "email"}
_MAILING = {"mailing", "mail"}  # the mailing address is another address than the property's: not matched to the property fields

_lookup = {phrase: field for field, phrases in VOCABULARY.items() for phrase in phrases}

# Recognized headings whose values remain in the original PostgreSQL source rows.
# They are not offered as lead fields until the Core schema and merge support them.
SOURCE_DETAILS = {
    "id": "Source record ID", "county": "County", "living square feet": "Living area", "year built": "Year built",
    "lot acres": "Lot size (acres)", "lot square feet": "Lot size (square feet)", "land use": "Land use",
    "property type": "Property type", "property use": "Property use", "subdivision": "Subdivision",
    "legal description": "Legal description", "units count": "Units", "bedrooms": "Bedrooms", "bathrooms": "Bathrooms",
    "# of stories": "Stories", "garage type": "Garage type", "garage square feet": "Garage area",
    "carport": "Carport", "carport area": "Carport area", "air conditioning type": "Cooling",
    "heating type": "Heating", "# of fireplaces": "Fireplaces",
    "owner mailing address": "Owner mailing address", "owner mailing city": "Owner mailing city",
    "owner mailing state": "Owner mailing state", "owner mailing zip": "Owner mailing ZIP",
    "ownership length months": "Ownership length", "owner type": "Owner type",
    "owner occupied": "Owner occupied", "vacant": "Vacancy",
    "batch name": "Batch name", "original file name": "Original file name", "upload date": "Upload date",
    "status": "Status", "original status": "Original status", "status time": "Status time",
    "status agent": "Status agent", "lead file campaign": "Lead file campaign",
}
SOURCE_DETAILS.update({
    "record id": "Source record ID", "property id": "Source record ID", "lead id": "Source record ID",
    "parish": "County", "living sq ft": "Living area", "living area": "Living area",
    "building square feet": "Living area", "building area": "Living area", "square footage": "Living area",
    "beds": "Bedrooms", "bedroom count": "Bedrooms", "baths": "Bathrooms", "bathroom count": "Bathrooms",
    "lot size acres": "Lot size (acres)", "acreage": "Lot size (acres)",
    "lot sq ft": "Lot size (square feet)", "lot sqft": "Lot size (square feet)",
    "number of stories": "Stories", "stories": "Stories", "# stories": "Stories",
    "garage area": "Garage area", "carport square feet": "Carport area",
    "cooling": "Cooling", "air conditioning": "Cooling", "heating": "Heating",
    "fireplaces": "Fireplaces", "number of fireplaces": "Fireplaces",
    "mailing address": "Owner mailing address", "mailing city": "Owner mailing city",
    "mailing state": "Owner mailing state", "mailing zip": "Owner mailing ZIP",
    "vacant": "Vacancy", "vacancy": "Vacancy", "is vacant": "Vacancy",
    "owner occupancy": "Owner occupied", "ownership type": "Owner type",
    "months owned": "Ownership length", "ownership length": "Ownership length",
    "effective year built": "Effective year built", "last sale date": "Last sale date", "last sale recording date": "Last sale date",
    "last sale amount": "Last sale amount", "last sale price": "Last sale amount", "estimated equity": "Estimated equity",
    "lead status": "Status", "property county": "County",
})


def is_relative(header: str) -> bool:
    """A column about a relative of the owner ("Relative 3 MOBILE 2"): skip-traced lists carry many, the data is often wrong and it is
    not the lead, so such columns are left out before anything is read."""
    return bool(re.match(r"relative \d+( |$)", normalize_header(header)))


def normalize_header(header: str) -> str:
    """Lower-case words separated by single spaces; camelCase is split."""
    text = re.sub(r"([a-z0-9])([A-Z])", r"\1 \2", str(header or ""))
    return " ".join(re.sub(r"[^a-z0-9#]+", " ", text.lower()).split())


# ---- Reading a heading the lists above do not have
#
# Exports word the same column in many ways: "Owner's Name", "property_address_city", "OWN_STATE", "Primary First", "Building Sqft". Such a
# heading is evened out (_plain) and read as a whole: every word must be understood, so a word that changes what the column is about
# ("Phone 1 Type", "Agent name", "Property City State Zip") leaves it unread rather than misread. The same headings are read the same
# way on the CRM's Skip Tracing page and in its engine; contracts/column-layouts.json holds the layouts all three are tested with.
_WORDS = {"addr": "address", "adr": "address", "own": "owner", "owners": "owner", "est": "estimated", "yr": "year", "ph": "phone", "telephone": "phone",
          "zipcode": "zip", "zipcd": "zip", "postcode": "zip", "postal": "zip", "cnty": "county", "province": "state", "town": "city",
          "firstname": "first name", "fname": "first name", "lastname": "last name", "lname": "last name", "surname": "last name", "fullname": "full name",
          "sqft": "square feet", "sf": "square feet", "ft": "feet", "sq": "square", "mail": "mailing", "site": "property", "situs": "property",
          "subject": "property", "num": "#", "no": "#", "nbr": "#", "cellphone": "cell"}
_PERSON = {"owner", "primary", "contact", "customer", "client", "seller", "homeowner", "taxpayer", "lead"}
_PHONE_WORDS = {"phone", "mobile", "cell", "landline", "wireless", "voip", "tel"}
_PHONE_EXTRA = _PERSON | {"home", "work", "alt", "alternate", "other", "best", "number", "#", "line"}
_PLACES = {"city", "state", "zip", "county"}
# The details a heading names once its filler words are gone, in the wording of SOURCE_DETAILS.
_DETAIL_WORDS = {frozenset(words.split()): label for words, label in {
    "living square feet": "Living area", "building square feet": "Living area", "square feet": "Living area", "living area": "Living area",
    "lot square feet": "Lot size (square feet)", "lot size square feet": "Lot size (square feet)", "lot acres": "Lot size (acres)",
    "lot size acres": "Lot size (acres)", "bedrooms": "Bedrooms", "bathrooms": "Bathrooms", "year built": "Year built",
    "stories": "Stories", "units": "Units", "fireplaces": "Fireplaces", "estimated equity": "Estimated equity",
}.items()}
_VALUES = {frozenset(words.split()) for words in ("estimated value", "just value", "appraised value", "total market value", "estimated market value", "total value")}


def _plain(header: str) -> list[str]:
    text = re.sub(r"['\u2019]s\b", "", str(header or ""), flags=re.IGNORECASE)
    words = re.sub(r"([a-z])(\d)", r"\1 \2", normalize_header(text).replace("e mail", "email")).replace("#", " # ").split()
    return " ".join(_WORDS.get(word, word) for word in words).split()


def read_heading(header: str) -> tuple[str, str] | None:
    """("field", a CRM field), ("fallback", a CRM field taken only when no better column has it) or ("detail", a source detail's label)."""
    words = _plain(header)
    given = "input" in words  # "Input First Name": what was sent to a skip tracing service, beside what it answered
    words = [word for word in words if word != "input"]
    numbers = [int(word) for word in words if word.isdigit()]
    has = {word for word in words if not word.isdigit()}
    if not has:
        return None
    field = "fallback" if given else "field"
    if "email" in has:
        return ("field", "email") if has <= _PERSON | {"email", "address", "#", "alt", "alternate", "other", "work", "best"} else None
    if has & _PHONE_WORDS:
        return ("field", "phone") if has <= _PHONE_WORDS | _PHONE_EXTRA else None
    if has in ({"home", "#"}, {"work", "#"}):
        return "field", "phone"
    if "name" in has or has in ({"primary", "first"}, {"primary", "last"}):
        rest = has - _PERSON - {"name"}
        part = {(): "name", ("full",): "name", ("first",): "first_name", ("last",): "last_name"}.get(tuple(sorted(rest)))
        if not part:
            return None
        if numbers and numbers[0] > 1:
            return ("detail", f"Owner {numbers[0]} {'full' if part == 'name' else part.split('_')[0]} name") if "owner" in has else None
        return field, part
    if has & {"parcel", "apn"} and has <= {"parcel", "apn", "id", "number", "#", "property", "assessor"}:
        return "field", "parcel"
    # A place: whose it is (the property's, or the owner's own address), then which part of it.
    part = has - {"property", "mailing", "owner", "taxpayer", "address", "street", "line", "code", "unit", "#"}
    if has & (_PLACES | {"address", "street", "unit"}) and "units" not in has:
        owners = "mailing" in has or (has & {"owner", "taxpayer"} and "property" not in has)
        if part == {"full"} and "address" in has and not owners:
            return "fallback", "address"
        if len(part) > 1 or not part <= _PLACES:
            return None
        named = next(iter(part), None)
        if named is None:
            if not has & {"address", "street", "unit"} or has & {"code"} or ("#" in has and "unit" not in has):
                return None
            named = "unit" if "unit" in has or (numbers and numbers[-1] == 2) else "address" if not numbers or numbers[-1] == 1 else None
            if not named:
                return None
        if owners:
            return None if named == "county" else ("detail", "Owner mailing " + ("ZIP" if named == "zip" else named))
        return ("detail", "County") if named == "county" else (field, "region" if named == "state" else named)
    if frozenset(has) in _VALUES:
        return "field", "value"
    label = _DETAIL_WORDS.get(frozenset(has - {"total", "count", "number", "#", "of", "property"}))
    return ("detail", label) if label and not numbers else None


def suggest(header: str) -> str | None:
    """The CRM field a header most likely is, or None when the CRM does not use it."""
    words = normalize_header(header)
    if not words:
        return None
    if not _MAILING & set(words.split()):
        field = _lookup.get(words)
        if field:
            return field
        # "Phone 2", "Cell 3", "Email 2": a known phrase followed by a number.
        stem = re.sub(r"\s*\d+$", "", words)
        if stem != words and _lookup.get(stem) in MULTIPLE:
            return _lookup[stem]
    if words in SOURCE_DETAILS:
        return None
    read = read_heading(header)
    return read[1] if read and read[0] == "field" else None


def fallback(header: str) -> str | None:
    """The field a header may fill when no other column of the list has it: "Full Address", "Input First Name"."""
    read = None if suggest(header) else read_heading(header)
    return read[1] if read and read[0] == "fallback" else None


def source_detail(header: str) -> str | None:
    """A recognized source-only title, distinct from a CRM field suggestion."""
    words = normalize_header(header)
    owner = re.fullmatch(r"owner ((?:[2-9]|[1-9][0-9]+)) (first|last|full) name", words)
    if owner:
        return f"Owner {owner[1]} {owner[2]} name"
    if words in SOURCE_DETAILS:
        return SOURCE_DETAILS[words]
    if words in _lookup:
        return None
    read = read_heading(header)
    return read[1] if read and read[0] == "detail" else None


# Answers remembered before headings were read this well may only repeat the old misreading, so those two kinds are asked again once.
READS_BETTER_SINCE = "2026-12-16"


def outdated(header: str, field: str | None, used: bool) -> bool:
    """Whether an answer from before READS_BETTER_SINCE is likely the old misreading: a column left out because it was not recognised, or
    the owner's own city, state or ZIP taken for the property's."""
    read = None if normalize_header(header) in _lookup or normalize_header(header) in SOURCE_DETAILS else read_heading(header)
    if not read:
        return False
    return not used or (read[0] == "detail" and read[1].startswith("Owner mailing") and field in {"address", "unit", "city", "region", "zip"})


def standard_key(header: str) -> str | None:
    """Stable key for an understood column, including columns kept only in source rows."""
    words = normalize_header(header)
    detail = source_detail(header)
    if detail:
        return re.sub(r"[^a-z0-9]+", "_", detail.lower()).strip("_")
    field = suggest(header)
    if not field:
        return None
    if words.startswith("owner 1 "):
        return "owner_1_" + field
    if words in {"alt phone", "alternate phone", "alternative phone"}:
        return "alternate_phone"
    numbered = re.search(r"\s(\d+)$", words)
    if numbered and field in MULTIPLE:
        return f"{field}_{numbered[1]}"
    return field


def standard_keys(headers: list[str]) -> list[str | None]:
    """Keep distinct columns even when two different headings mean the same field."""
    used: set[str] = set()
    result: list[str | None] = []
    for header in headers:
        base = standard_key(header)
        if not base:
            result.append(None)
            continue
        key = base
        suffix = 2
        while key in used:
            key = f"{base}_{suffix}"
            suffix += 1
        used.add(key)
        result.append(key)
    return result


def suggest_all(headers: list[str]) -> list[str | None]:
    """Suggestions for a whole header row: a field that cannot repeat (name, address...) goes to its first column only."""
    taken: set[str] = set()
    out: list[str | None] = []
    for header in headers:
        field = suggest(header)
        if field and field not in MULTIPLE:
            if field in taken:
                field = None
            else:
                taken.add(field)
        out.append(field)
    for n, header in enumerate(headers):
        field = fallback(header) if out[n] is None else None
        if field and field not in taken:
            out[n] = field
            taken.add(field)
    return out


US_STATES = set("AL AK AZ AR CA CO CT DE FL GA HI ID IL IN IA KS KY LA ME MD MA MI MN MS MO MT NE NV NH NJ NM NY NC ND OH OK OR PA RI SC SD TN TX UT VT VA WA WV WI WY DC".split())
_EMAIL = re.compile(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")
_PHONE = re.compile(r"^\+?1?[\s.-]*\(?\d{3}\)?[\s.-]*\d{3}[\s.-]*\d{4}$")
_ZIP = re.compile(r"^\d{5}(-\d{4})?$")


# Words that say a column is about something else than a way to reach the lead, whatever its cells look like: an agent's phone, a phone's
# type, a long ID, a price or a date.
_NOT_THE_LEAD = {"agent", "rep", "realtor", "broker", "lender", "attorney", "caller", "user", "relative", "fax", "dnc", "type", "status", "id", "date",
                 "time", "amount", "price", "value", "tax", "loan", "year", "square", "feet", "size", "parcel", "apn", "account"}


def may_guess(header: str, field: str) -> bool:
    """Whether a column's cells alone may say it is `field`. A state or a ZIP says nothing about whose it is, so the heading must not
    name the owner or a mailing address ("OWN_STATE"), or say the number is something else ("Last Sale Amount" 78701)."""
    words = set(_plain(header))
    if words & _NOT_THE_LEAD:
        return False
    return field in MULTIPLE or not words & {"owner", "taxpayer", "mailing"}


def suggest_from_values(values: list[str]) -> str | None:
    """For a column whose heading says nothing ("Contact 1", "Col7"): the field its cells look like, when nearly all of them do.
    Only emails, phone numbers, US state codes and ZIP codes are recognised; anything else stays "not used" until the person says."""
    cells = [v.strip() for v in values if v and v.strip()]
    if len(cells) < 5:
        return None
    for field, test in (("email", lambda v: bool(_EMAIL.match(v))), ("phone", lambda v: bool(_PHONE.match(v)) and not _ZIP.match(v)),
                        ("region", lambda v: v.upper() in US_STATES), ("zip", lambda v: bool(_ZIP.match(v)))):
        if sum(test(v) for v in cells) >= 0.9 * len(cells):
            return field
    return None

