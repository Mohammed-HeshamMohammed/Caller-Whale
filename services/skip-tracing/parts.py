"""A long list, checked in parts without losing what one part knows about another.

The engine needs memory for every lead it has open, so a list of hundreds of thousands is checked PART_LEADS at a time. What it says about
a lead depends on other leads only where they share something: a phone number (a call that reached someone else, a do-not-call, one number
listed for many people), an email, an address, or a name in one ZIP code. So leads that share one of those go to the same part, through as
many steps as it takes. Where that would make a part too large (a placeholder number on thousands of leads), the number's other leads
stay where they are and a few of them, the ones that say something about the number, join each part as companions: they are read with
it and their own results are not used.

The leads wait in a SQLite file in the check's own folder, so the service never holds a whole list in memory.
"""
from __future__ import annotations

import json
import re
import sqlite3
import sys
from array import array
from pathlib import Path

PHONE, EMAIL, NAME, ADDRESS = range(4)  # in the order leads are brought together: what says most first
NAMES_KEPT = 6  # the engine sets a number aside once it is on more than 5 leads under different names: one more than that
ROW = re.compile(r"\b([Rr]ows?) (\d+(?:, \d+)*)")


class Leads:
    """The leads of one check, in the order the CRM gave them: lead n is row n + 2 of the list, whose first row is its headings."""

    def __init__(self, folder: Path, headings: list[str], phones: list[str], engine: Path) -> None:
        self.db = sqlite3.connect(folder / "leads.sqlite3", check_same_thread=False)
        self.db.executescript("""
            PRAGMA journal_mode = OFF; PRAGMA synchronous = OFF; PRAGMA temp_store = FILE;
            CREATE TABLE leads (n INTEGER PRIMARY KEY, id TEXT, name TEXT, before TEXT, blocked INTEGER, cells TEXT, part INTEGER DEFAULT 0,
                                verdict TEXT, why TEXT, score INTEGER DEFAULT 0);
            CREATE TABLE keys (kind INTEGER, key INTEGER, n INTEGER);
            CREATE TABLE companions (part INTEGER, n INTEGER, PRIMARY KEY (part, n)) WITHOUT ROWID;
        """)
        self.at = {heading: index for index, heading in enumerate(headings)}
        self.phones = [self.at[heading] for heading in phones]
        self.count, self.engine = 0, engine
        self.normalize = None

    def close(self) -> None:
        self.db.close()

    def add(self, leads: list[tuple], split: bool) -> None:
        """A page of leads, each (id, name, verdict before, blocked, its cells). `split` also notes what it shares with others."""
        self.db.executemany("INSERT INTO leads (n, id, name, before, blocked, cells) VALUES (?, ?, ?, ?, ?, ?)",
                            [(self.count + i, *lead[:4], json.dumps(lead[4])) for i, lead in enumerate(leads)])
        if split:
            self.db.executemany("INSERT INTO keys VALUES (?, ?, ?)", [(kind, hash(key), self.count + i) for i, lead in enumerate(leads) for kind, key in self.keys(lead[4])])
        self.count += len(leads)

    def keys(self, cells: list[str]) -> set[tuple[int, str]]:
        """What a lead can share with another, written the same however the list spells it (the engine's own reading of names and addresses)."""
        if self.normalize is None:
            sys.path.insert(0, str(self.engine))
            from callerwhale_matching.normalize import normalize_row
            self.normalize = normalize_row

        def cell(heading: str) -> str:
            return cells[self.at[heading]]

        found = {(PHONE, key) for at in self.phones if (key := number_key(cells[at]))}
        read = self.normalize({h: cell(h) for h in ("Owner name", "Property address", "City", "ZIP", "Email")},
                              {"Owner name": "name", "Property address": "address", "City": "city", "ZIP": "postal_code", "Email": "email"}, "US")
        found |= {(EMAIL, email) for email in read["email"]}
        postal, place = read.get("postal_code") or "", read.get("postal_code") or read.get("city") or ""
        words = sorted(str(read.get("name") or "").split())
        if len(words) >= 2 and postal:
            found.add((NAME, " ".join(words) + "|" + postal))
        if (address := read.get("address")) and address["house_number"] and address["street"]:
            found.add((ADDRESS, f"{address['house_number']} {address['street']}|{place}"))
        return found

    def split(self, size: int, checkpoint) -> int:
        """Gives each lead its part, of `size` leads at most (companions come on top). Answers how many parts there are."""
        if self.count <= size:
            return 1
        checkpoint()
        parent, weight, most = array("i", range(self.count)), array("i", [1]) * self.count, max(1, size // 2)

        def root(n: int) -> int:
            while parent[n] != n:
                parent[n] = parent[parent[n]]
                n = parent[n]
            return n

        self.db.execute("CREATE INDEX keys_by_key ON keys (kind, key, n)")
        for kind in (PHONE, EMAIL, NAME, ADDRESS):
            checkpoint()
            before = None
            for key, n in self.db.execute("SELECT key, n FROM keys WHERE kind = ? ORDER BY key, n", (kind,)):
                if before and before[0] == key:
                    a, b = root(before[1]), root(n)
                    if a != b and weight[a] + weight[b] <= most:
                        a, b = min(a, b), max(a, b)  # the first lead of a group stands for it
                        parent[b] = a
                        weight[a] += weight[b]
                before = (key, n)
        part, filled, parts = 0, 0, array("i", [0]) * self.count
        for n in range(self.count):
            at = root(n)
            if at == n:
                if filled + weight[n] > size:
                    part, filled = part + 1, 0
                parts[n] = part
                filled += weight[n]
            else:
                parts[n] = parts[at]
        self.db.executemany("UPDATE leads SET part = ? WHERE n = ?", ((parts[n], n) for n in range(self.count)))
        self.db.execute("CREATE INDEX leads_by_part ON leads (part, n)")
        checkpoint()
        self._companions(parts, checkpoint)
        self.db.execute("DROP TABLE keys")
        return part + 1

    def _companions(self, parts: array, checkpoint) -> None:
        """For each number whose leads are in several parts: the leads every one of those parts has to know of."""
        phone, name, outcome, day = self.phones[0], self.at["Owner name"], self.at["Call outcome"], self.at["Call date"]
        spread: list[int] = []
        key, first = None, 0
        for found, n in self.db.execute("SELECT key, n FROM keys WHERE kind = ? ORDER BY key, n", (PHONE,)):
            if found != key:
                key, first = found, parts[n]
            elif parts[n] != first and (not spread or spread[-1] != key):
                spread.append(key)
        for key in spread:
            checkpoint()
            names: dict[str, int] = {}
            calls: dict[str, tuple[str, int]] = {}
            within = set()
            for n, cells in self.db.execute("SELECT k.n, l.cells FROM keys k JOIN leads l ON l.n = k.n WHERE k.kind = ? AND k.key = ? ORDER BY k.n", (PHONE, key)):
                within.add(parts[n])
                cells = json.loads(cells)
                if len(names) < NAMES_KEPT:
                    names.setdefault(" ".join(sorted(cells[name].lower().split())), n)
                # A call says something about the lead's own number only. The newest of each kind is the one that counts.
                if cells[outcome] and hash(number_key(cells[phone])) == key and (cells[outcome] not in calls or cells[day] > calls[cells[outcome]][0]):
                    calls[cells[outcome]] = (cells[day], n)
            told = {*names.values(), *(n for _, n in calls.values())}
            self.db.executemany("INSERT OR IGNORE INTO companions VALUES (?, ?)", [(part, n) for part in within for n in told if parts[n] != part])

    def part(self, part: int) -> tuple[array, list[list[str]], int]:
        """The leads to check together: their numbers in the list, their cells, and how many of them are the part's own (these come first)."""
        own = self.db.execute("SELECT n, cells FROM leads WHERE part = ? ORDER BY n", (part,)).fetchall()
        more = self.db.execute("SELECT l.n, l.cells FROM companions c JOIN leads l ON l.n = c.n WHERE c.part = ? ORDER BY l.n", (part,)).fetchall()
        return array("i", [n for n, _ in own + more]), [json.loads(cells) for _, cells in own + more], len(own)

    def keep(self, results: list[tuple]) -> None:
        """(verdict, why, score, n) of each lead of a part."""
        self.db.executemany("UPDATE leads SET verdict = ?, why = ?, score = ? WHERE n = ?", results)


def number_key(value: str) -> str:
    """The last ten digits: what is the same in "(813) 274-6610" and "+1 813 274 6610"."""
    digits = re.sub(r"\D", "", value)
    return digits[-10:] if len(digits) >= 7 else ""


def whole_list_rows(why: str, numbers: array) -> str:
    """A reason that names rows of a part, with the rows they are in the whole list."""
    def named(match: re.Match) -> str:
        return f"{match[1]} " + ", ".join(str(numbers[int(row) - 2] + 2) if 0 <= int(row) - 2 < len(numbers) else row for row in match[2].split(", "))
    return ROW.sub(named, why)


class Results:
    """What a finished check found, best first, in a file of its own until it is saved: no phone number, email or address, and packed (a
    list of 400,000 leads takes under 100 MB). With `leads` the file is made; without, one made earlier is opened."""

    def __init__(self, path: Path, leads: Leads | None = None, order: str = "", about: dict | None = None) -> None:
        self.path = path
        if leads:
            making = path.with_suffix(".making")  # one half written is never taken for a whole one
            making.unlink(missing_ok=True)
            db = sqlite3.connect(making)
            try:
                db.executescript("""
                    PRAGMA journal_mode = OFF; PRAGMA synchronous = OFF;
                    CREATE TABLE results (place INTEGER PRIMARY KEY, id TEXT, name TEXT, before TEXT, blocked INTEGER, verdict TEXT, why TEXT);
                    CREATE TABLE about (one INTEGER PRIMARY KEY, about TEXT);
                """)
                db.executemany("INSERT INTO results (id, name, before, blocked, verdict, why) VALUES (?, ?, ?, ?, ?, ?)",
                               leads.db.execute(f"SELECT id, name, before, blocked, verdict, why FROM leads ORDER BY {order}, n"))
                db.execute("INSERT INTO about VALUES (1, ?)", (json.dumps(about),))
                db.commit()
            except BaseException:
                db.close()
                making.unlink(missing_ok=True)
                raise
            db.close()
            making.replace(path)
        self.size = path.stat().st_size
        self.db = sqlite3.connect(path, check_same_thread=False)
        try:
            self.count = self.db.execute("SELECT count(*) FROM results").fetchone()[0]
            self.counts = dict(self.db.execute("SELECT verdict, count(*) FROM results GROUP BY verdict ORDER BY min(place)"))
        except sqlite3.Error:  # not a file of ours, or a damaged one
            self.db.close()
            raise

    def note(self, about: dict) -> None:
        """Keeps what the check is, and how far its saving got, with the results."""
        with self.db:
            self.db.execute("INSERT OR REPLACE INTO about VALUES (1, ?)", (json.dumps(about),))

    def about(self) -> dict:
        return json.loads(self.db.execute("SELECT about FROM about").fetchone()[0])

    def discard(self) -> None:
        self.db.close()
        self.path.unlink(missing_ok=True)

    def rows(self, offset: int, limit: int) -> list[dict]:
        found = self.db.execute("SELECT id, name, verdict, why FROM results WHERE place > ? ORDER BY place LIMIT ?", (offset, limit)).fetchall()
        return [dict(zip(("id", "name", "verdict", "why"), row)) for row in found]

    def changes(self, after: int, limit: int) -> list[tuple]:
        """The next leads whose verdict is another one now: (place, id, verdict, verdict before). A blocked lead is never one of them."""
        return self.db.execute("SELECT place, id, verdict, before FROM results WHERE place > ? AND NOT blocked AND verdict <> before ORDER BY place LIMIT ?", (after, limit)).fetchall()

    def to_change(self) -> int:
        return self.db.execute("SELECT count(*) FROM results WHERE NOT blocked AND verdict <> before").fetchone()[0]
