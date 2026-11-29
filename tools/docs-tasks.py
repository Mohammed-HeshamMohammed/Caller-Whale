#!/usr/bin/env python3
# Writes docs/tasks/simple/ (the tasks in pictures) from the lists in docs/tasks/detailed/, so the two never disagree.
#
#   python tools/docs-tasks.py      then   node tools/docs-pdf.mjs   to rebuild the PDFs and all-in-one pages

import re, os
from collections import Counter

DET = "docs/tasks/detailed/"
SIM = "docs/tasks/simple/"
os.makedirs(SIM, exist_ok=True)

AREAS = [  # file, short name, title
    ("crm-backend", "CRM", "CRM backend"),
    ("calls-and-texts", "Calls", "Calls and texts"),
    ("web-frontend", "Web", "Web screens"),
    ("data", "Data", "Data and imports"),
    ("ai-and-connections", "AI", "AI and connections"),
    ("security", "Security", "Security"),
    ("infrastructure", "Infra", "Infrastructure"),
    ("mobile-and-desktop", "Apps", "Mobile and desktop"),
    ("testing", "Testing", "Testing"),
    ("product-specs", "Specs", "Product specs"),
    ("legal", "Legal", "Legal and compliance"),
    ("business", "Business", "Company and business"),
    ("docs", "Docs", "Docs"),
]
NOT = "**Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress."

def parse(name):
    rows = []
    for line in open(DET + name + ".md", encoding="utf-8"):
        line = line.strip()
        if not re.match(r"^\| [A-Z]+-\d+ \|", line):
            continue
        cells = [c.strip() for c in line.strip("|").split(" | ")]
        if len(cells) != 6:
            cells = [c.strip() for c in line[1:-1].split("|")]
        rows.append(dict(id=cells[0], task=cells[1], needs=cells[2], who=cells[4], status=cells[5]))
    return rows

def plain(text):
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    return text.replace("`", "").replace('"', "'").replace("*", "")

def short(text, n=46):
    t = plain(text)
    for sep in (": ", "; ", " (", ", "):
        if len(t) > n and sep in t:
            t = t.split(sep)[0]
    if len(t) > n:
        t = t[:n].rsplit(" ", 1)[0] + "..."
    return t

def mind(text):
    return re.sub(r"[()\[\]{}]", "", short(text, 90))

def M(body):
    return "```mermaid\n" + body.strip("\n") + "\n```\n"

def colours(*hexes):
    return "%%{init: {'themeVariables': {" + ", ".join(f"'pie{i + 1}': '{h}'" for i, h in enumerate(hexes)) + "}}}%%"
def bars(hexcode):
    return "%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '" + hexcode + "'}}}}%%"
BLUE, AMBER, GREEN = "#2563EB", "#D97706", "#16A34A"

DEFS = """    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F"""

data = {a[0]: parse(a[0]) for a in AREAS}
allrows = {r["id"]: r for rows in data.values() for r in rows}

def counts(rows):
    c = Counter(r["status"] for r in rows)
    return c["open"] + c["taken"] + c["in review"], c["done"], c["taken"] + c["in review"]

pages = []
for file, shortname, title in AREAS:
    rows = data[file]
    left, done, moving = counts(rows)
    out = [f"# {title}, simply", "", f"**{left} left, {done} done.** {NOT}", ""]
    # Mermaid colours a pie's slices largest first, so the slices are listed largest first with their colours.
    slices = [("Left", left - moving, BLUE)] + ([("Being worked on", moving, AMBER)] if moving else []) + [("Done", done, GREEN)]
    slices.sort(key=lambda x: -x[1])
    pie = [colours(*[c for _, _, c in slices]), "pie showData", f"    title {title}"] + [f'    "{n}" : {v}' for n, v, _ in slices]
    out += ["## Left and done", "", M(chr(10).join(pie))]
    lefts = [r for r in rows if r["status"] != "done"]
    dones = [r for r in rows if r["status"] == "done"]
    if dones:
        out += ["## Done", "", M("mindmap\n  root((Done))\n" + "\n".join(f"    {r['id']} {mind(r['task'])}" for r in dones))]
    for i in range(0, len(lefts), 10):
        chunk = lefts[i:i + 10]
        part = f" ({i // 10 + 1} of {(len(lefts) + 9) // 10})" if len(lefts) > 10 else ""
        out += [f"## Left{part}", "", M("mindmap\n  root((Left))\n" + "\n".join(
            f"    {r['id']} {mind(r['task'])}" + (f" - {r['who']}, {r['status']}" if r["status"] != "open" else "") for r in chunk))]
    # what comes first: needs that name a task
    edges, nodes = [], {}
    for r in rows:
        for need in re.findall(r"[A-Z]+-\d+", r["needs"]):
            if need in allrows:
                edges.append((need, r["id"]))
                nodes[need] = allrows[need]
                nodes[r["id"]] = r
    if edges:
        nid = lambda i: i.replace("-", "_")
        # split into groups of linked tasks, so each picture stays small enough to read
        group = {i: i for i in nodes}
        def find(i):
            while group[i] != i:
                i = group[i]
            return i
        for x, y in edges:
            group[find(x)] = find(y)
        comps = {}
        for i in nodes:
            comps.setdefault(find(i), []).append(i)
        out += ["## What has to come first", "", "An arrow means the first task must be done before the next.", ""]
        pictures = []
        for members in sorted(comps.values(), key=len, reverse=True):
            mine = [(x, y) for x, y in edges if x in members]
            for k in range(0, len(mine), 10):
                pictures.append(mine[k:k + 10])
        for chunk in pictures:
            members = list(dict.fromkeys([i for e in chunk for i in e]))
            lines = ["flowchart LR"]
            for i in members:
                lines.append(f'    {nid(i)}["{i}<br/>{short(nodes[i]["task"], 26)}"]')
            for x, y in chunk:
                lines.append(f"    {nid(x)} --> {nid(y)}")
            lines.append(DEFS)
            good = [nid(i) for i in members if nodes[i]["status"] == "done"]
            wait = [nid(i) for i in members if nodes[i]["status"] in ("taken", "in review")]
            if good: lines.append(f"    class {','.join(good)} good")
            if wait: lines.append(f"    class {','.join(wait)} wait")
            out += [M(chr(10).join(lines))]
    out += [f"Every task with its details and who has it: [{title}](../detailed/{file}.md).", ""]
    open(SIM + file + ".md", "w", encoding="utf-8", newline="\n").write("\n".join(out))
    pages.append((file, title, left, done))

# overview
tl = sum(p[2] for p in pages); td = sum(p[3] for p in pages)
names = ", ".join(f'"{s}"' for _, s, _ in AREAS)
lefts = ", ".join(str(counts(data[f])[0]) for f, _, _ in AREAS)
dones = ", ".join(str(counts(data[f])[1]) for f, _, _ in AREAS)
top = max(counts(data[f])[0] for f, _, _ in AREAS) + 5
ov = [ "# All the tasks, simply", "", f"**{tl} left, {td} done.** {NOT}", "",
  "## Left and done", "", M(colours(BLUE, GREEN) + f'''
pie showData
    title Every task
    "Left" : {tl}
    "Done" : {td}
'''),
  "## Tasks left, by area", "", M(bars(BLUE) + f'''
xychart-beta
    title "Tasks left"
    x-axis [{names}]
    y-axis "Tasks" 0 --> {top}
    bar [{lefts}]
'''),
  "## Tasks done, by area", "", M(bars(GREEN) + f'''
xychart-beta
    title "Tasks done"
    x-axis [{names}]
    y-axis "Tasks" 0 --> {top}
    bar [{dones}]
'''),
  "## Each area", "", "| Area | Left | Done | Simply | In detail |", "| --- | --- | --- | --- | --- |" ]
for file, title, left, done in pages:
    ov.append(f"| {title} | {left} | {done} | [simply]({file}.md) | [in detail](../detailed/{file}.md) |")
ov.append("")
open(SIM + "overview.md", "w", encoding="utf-8", newline="\n").write("\n".join(ov))

readme = ["# Tasks, simply", "", "Every area's tasks in pictures: how many are left and done, what is done, what is left, and what has to come first.",
  "The full lists, with who has each task, are in [detailed/](../detailed/README.md).", "", NOT, "",
  "| Page | Left | Done | PDF |", "| --- | --- | --- | --- |",
  f"| [All the tasks](overview.md) | {tl} | {td} | [PDF](pdf/overview.pdf) |"]
for file, title, left, done in pages:
    readme.append(f"| [{title}]({file}.md) | {left} | {done} | [PDF](pdf/{file}.pdf) |")
readme += ["", "All of them in one: [as one page](all-in-one.md) and [as one PDF](pdf/caller-whale-tasks-simply.pdf).", "",
  "These pages are made from the detailed lists by `tools/docs-tasks.py`: change a list, run `python tools/docs-tasks.py`, then `node tools/docs-pdf.mjs`.", ""]
open(SIM + "README.md", "w", encoding="utf-8", newline="\n").write("\n".join(readme))
print(tl, td, [p[0] for p in pages])
