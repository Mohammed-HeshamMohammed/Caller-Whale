"""A small PDF writer for lists and reports: Letter pages, Helvetica, text only. Standard library only.

Text is written in Windows-1252 (the encoding the standard PDF fonts use); a character it cannot show becomes "?".
"""

PAGE_W, PAGE_H = 612, 792  # US Letter, in points
FONTS = {"regular": "F1", "bold": "F2"}


def _text(value: str) -> str:
    raw = str(value).replace("\r", " ").replace("\n", " ").encode("cp1252", errors="replace").decode("latin-1")
    return raw.replace("\\", "\\\\").replace("(", "\\(").replace(")", "\\)")


def fit(value: str, width: float, size: float) -> str:
    """The text cut to roughly fit a width, with "..." when cut (Helvetica is about half its size wide per character)."""
    value = str(value)
    most = max(1, int(width / (size * 0.52)))
    return value if len(value) <= most else value[: max(1, most - 3)] + "..."


class Document:
    def __init__(self) -> None:
        self.pages: list[list[str]] = []

    def page(self) -> None:
        self.pages.append([])

    def text(self, x: float, y: float, value: str, size: float = 10, weight: str = "regular") -> None:
        """Text with its baseline at (x, y), measured from the top left of the page."""
        if not self.pages:
            self.page()
        self.pages[-1].append(f"BT /{FONTS[weight]} {size:g} Tf {x:.2f} {PAGE_H - y:.2f} Td ({_text(value)}) Tj ET")

    def line(self, x1: float, y1: float, x2: float, y2: float) -> None:
        if not self.pages:
            self.page()
        self.pages[-1].append(f"0.6 G 0.5 w {x1:.2f} {PAGE_H - y1:.2f} m {x2:.2f} {PAGE_H - y2:.2f} l S")

    def build(self) -> bytes:
        if not self.pages:
            self.page()
        objects: list[bytes] = []
        n = len(self.pages)
        # 1 catalog, 2 pages, 3 and 4 fonts, then each page and its content.
        kids = " ".join(f"{5 + 2 * i} 0 R" for i in range(n))
        objects.append(b"<< /Type /Catalog /Pages 2 0 R >>")
        objects.append(f"<< /Type /Pages /Kids [{kids}] /Count {n} >>".encode())
        objects.append(b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
        objects.append(b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
        for i, ops in enumerate(self.pages):
            stream = "\n".join(ops).encode("latin-1")
            objects.append(f"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 {PAGE_W} {PAGE_H}] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents {6 + 2 * i} 0 R >>".encode())
            objects.append(f"<< /Length {len(stream)} >>\nstream\n".encode() + stream + b"\nendstream")
        out = bytearray(b"%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
        offsets = []
        for number, body in enumerate(objects, start=1):
            offsets.append(len(out))
            out += f"{number} 0 obj\n".encode() + body + b"\nendobj\n"
        xref = len(out)
        out += f"xref\n0 {len(objects) + 1}\n0000000000 65535 f \n".encode()
        for offset in offsets:
            out += f"{offset:010d} 00000 n \n".encode()
        out += f"trailer\n<< /Size {len(objects) + 1} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode()
        return bytes(out)


def wrap(value: str, width: float, size: float) -> list[str]:
    """The text in lines that roughly fit a width, broken between words (the same estimate as fit)."""
    most = max(1, int(width / (size * 0.52)))
    lines: list[str] = []
    for word in str(value).split():
        if lines and len(lines[-1]) + 1 + len(word) <= most:
            lines[-1] += " " + word
        else:
            lines.append(word)
    return lines or [""]


def table(title: str, subtitle: str, columns: list[tuple[str, float]], rows: list[list[str]]) -> bytes:
    """A list as a table over as many pages as it needs: columns are (heading, width in points)."""
    doc = Document()
    left, top, bottom, step, size = 40, 48, PAGE_H - 48, 15, 9
    y = 0.0

    def start(first: bool) -> float:
        doc.page()
        y = top
        if first:
            doc.text(left, y, title, 16, "bold")
            # The subtitle can carry several notes of a cut list, so it wraps rather than running off the page (CRM-36 review).
            for line in wrap(subtitle, PAGE_W - 2 * left, 9):
                doc.text(left, y + 18, line, 9)
                y += 12
            y += 32
        x = left
        for heading, width in columns:
            doc.text(x, y, fit(heading, width - 6, size), size, "bold")
            x += width
        doc.line(left, y + 4, PAGE_W - left, y + 4)
        return y + step

    y = start(True)
    if not rows:
        doc.text(left, y + 4, "Nothing to list.", size)
    for row in rows:
        if y > bottom:
            y = start(False)
        x = left
        for (_, width), cell in zip(columns, row):
            doc.text(x, y, fit(cell, width - 6, size), size)
            x += width
        y += step
    for i, ops in enumerate(doc.pages):
        ops.append(f"BT /F1 8 Tf {PAGE_W - 100:.2f} 24 Td ({_text(f'Page {i + 1} of {len(doc.pages)}')}) Tj ET")
    return doc.build()


# Mailing labels: 30 to a Letter sheet, 3 across and 10 down, each 2.625 by 1 inch (the common address-label sheet).
LABEL_W, LABEL_H, LABEL_LEFT, LABEL_TOP, LABEL_GAP = 189, 72, 13.5, 36, 9


def labels(addresses: list[list[str]], notes: list[str] | None = None) -> bytes:
    """Each address (its lines) on a label; notes, when there are any, on a page of their own before the labels."""
    doc = Document()
    if notes:
        doc.page()
        for i, note in enumerate(notes):
            doc.text(40, 60 + 16 * i, note, 11)
    if not addresses:
        if not doc.pages:
            doc.page()
        doc.text(40, 60 + 16 * len(notes or []), "No lead has a mailing address.", 10)
    for i, lines in enumerate(addresses):
        if i % 30 == 0:
            doc.page()
        col, row = i % 3, (i % 30) // 3
        x = LABEL_LEFT + col * (LABEL_W + LABEL_GAP) + 10
        y = LABEL_TOP + row * LABEL_H + 20
        for j, line in enumerate(lines[:4]):
            doc.text(x, y + j * 12, fit(line, LABEL_W - 20, 10), 10, "bold" if j == 0 else "regular")
    return doc.build()


def report(title: str, lines: list[str], figures: list[tuple[str, str]]) -> bytes:
    """A one-page report: a title, a few lines saying what it covers, then figures, each a label and its value."""
    doc = Document()
    doc.text(48, 64, title, 20, "bold")
    y = 92.0
    for line in lines:
        doc.text(48, y, line, 11)
        y += 16
    y += 18
    for label, value in figures:
        doc.text(48, y, label, 12)
        doc.text(360, y, value, 12, "bold")
        doc.line(48, y + 7, PAGE_W - 48, y + 7)
        y += 28
    doc.text(48, PAGE_H - 40, "Totals only: no lead is named in this report.", 8)
    return doc.build()
