#!/usr/bin/env python3
# Writes docs/2-work/tasks/at-a-glance/ (the tasks in pictures) from the lists in docs/2-work/tasks/in-depth/, so the two never disagree.
#
#   python tools/docs-tasks.py      then   node tools/docs-pdf.mjs   to rebuild the PDFs and all-in-one pages

import re, os
from collections import Counter

DET = "docs/2-work/tasks/in-depth/"
SIM = "docs/2-work/tasks/at-a-glance/"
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
NOT = "**Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done."

def parse(name):
    rows = []
    for line in open(DET + name + ".md", encoding="utf-8"):
        line = line.strip()
        if not re.match(r"^\| [A-Z]+-\d+ \|", line):
            continue
        # ID | Task | Needs | Source | Owner | Taken by | Status
        cells = [c.strip() for c in line[1:-1].split("|")]
        rows.append(dict(id=cells[0], task=cells[1], needs=cells[2], owner=cells[4], who=cells[5], status=cells[6]))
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
BLUE, AMBER, GREEN, TEAL = "#2563EB", "#D97706", "#16A34A", "#0D9488"
OWNER_COLOURS = ["#2563EB", "#0D9488", "#D97706", "#9333EA", "#DB2777", "#16A34A", "#EA580C", "#4F46E5"]
TEAM = ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]  # the roles page of the project plan

DEFS = """    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A"""

data = {a[0]: parse(a[0]) for a in AREAS}
allrows = {r["id"]: r for rows in data.values() for r in rows}

def counts(rows):
    c = Counter(r["status"] for r in rows)
    return c["open"] + c["taken"] + c["in review"], c["built"], c["taken"] + c["in review"], c["done"]

pages = []
for file, shortname, title in AREAS:
    rows = data[file]
    left, done, moving, finished = counts(rows)
    out = [f"# {title} at a glance", "", f"**{left} not built, {done} built and waiting for work and review.** {NOT}", ""]
    # Mermaid colours a pie's slices largest first, so the slices are listed largest first with their colours.
    slices = [("Not built", left - moving, BLUE)] + ([("Being worked on", moving, AMBER)] if moving else []) + \
        ([("Built, to review", done, TEAL)] if done else []) + ([("Done", finished, GREEN)] if finished else [])
    slices.sort(key=lambda x: -x[1])
    pie = [colours(*[c for _, _, c in slices]), "pie showData", f"    title {title}"] + [f'    "{n}" : {v}' for n, v, _ in slices]
    out += ["## Where the tasks stand", "", M(chr(10).join(pie))]
    lefts = [r for r in rows if r["status"] not in ("built", "done")]
    dones = [r for r in rows if r["status"] == "built"]
    if dones:
        out += ["## Built, needs work and review", "", M("mindmap\n  root((Built, to review))\n" + "\n".join(f"    {r['id']} {mind(r['task'])}" for r in dones))]
    owners = Counter(r["owner"] for r in lefts)
    if len(owners) > 1:
        top = owners.most_common()
        out += ["## Who owns what is left", "", M(colours(*[OWNER_COLOURS[TEAM.index(o)] for o, _ in top]) + "\npie showData\n    title Left, by owner\n" +
            "\n".join(f'    "{o}" : {n}' for o, n in top))]
    # The tasks left, grouped under their owner, ten to a picture.
    lefts.sort(key=lambda r: (-owners[r["owner"]], r["owner"]))
    leaf = lambda r: f"      {r['id']} {mind(r['task'])}" + (f" - {r['who']}, {r['status']}" if r["status"] != "open" else "")
    for i in range(0, len(lefts), 10):
        chunk = lefts[i:i + 10]
        part = f" ({i // 10 + 1} of {(len(lefts) + 9) // 10})" if len(lefts) > 10 else ""
        tree = ["mindmap", "  root((Left))"]
        for owner in dict.fromkeys(r["owner"] for r in chunk):
            tree += [f"    {owner}"] + [leaf(r) for r in chunk if r["owner"] == owner]
        out += [f"## Left{part}", "", M("\n".join(tree))]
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
        out += ["## What has to come first", "", "An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.", ""]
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
            built = [nid(i) for i in members if nodes[i]["status"] == "built"]
            wait = [nid(i) for i in members if nodes[i]["status"] in ("taken", "in review")]
            if good: lines.append(f"    class {','.join(good)} good")
            if built: lines.append(f"    class {','.join(built)} built")
            if wait: lines.append(f"    class {','.join(wait)} wait")
            out += [M(chr(10).join(lines))]
    out += [f"Every task with its details and who has it: [{title}](../in-depth/{file}.md).", ""]
    open(SIM + file + ".md", "w", encoding="utf-8", newline="\n").write("\n".join(out))
    pages.append((file, title, left, done))

# overview
tl = sum(p[2] for p in pages); td = sum(p[3] for p in pages)
byowner = {p: [0, 0] for p in TEAM}
for rows in data.values():
    for r in rows:
        assert r["owner"] in byowner, r
        if r["status"] != "done":
            byowner[r["owner"]][r["status"] == "built"] += 1
names = ", ".join(f'"{s}"' for _, s, _ in AREAS)
lefts = ", ".join(str(counts(data[f])[0]) for f, _, _ in AREAS)
dones = ", ".join(str(counts(data[f])[1]) for f, _, _ in AREAS)
top = max(counts(data[f])[0] for f, _, _ in AREAS) + 5
ov = [ "# All the tasks at a glance", "", f"**{tl} not built, {td} built and waiting for work and review.** {NOT}", "",
  "## Where the tasks stand", "", M(colours(BLUE, TEAL) + f'''
pie showData
    title Every task
    "Not built" : {tl}
    "Built, to review" : {td}
'''),
  "## Tasks not built, by area", "", M(bars(BLUE) + f'''
xychart-beta
    title "Tasks not built"
    x-axis [{names}]
    y-axis "Tasks" 0 --> {top}
    bar [{lefts}]
'''),
  "## Tasks built, waiting for work and review, by area", "", M(bars(TEAL) + f'''
xychart-beta
    title "Built, to review"
    x-axis [{names}]
    y-axis "Tasks" 0 --> {top}
    bar [{dones}]
'''),
  "## Tasks not built, by owner", "", M(bars(BLUE) + f'''
xychart-beta
    title "Tasks not built, by owner"
    x-axis [{", ".join(f'"{p}"' for p in TEAM)}]
    y-axis "Tasks" 0 --> {max(byowner[p][0] for p in TEAM) + 5}
    bar [{", ".join(str(byowner[p][0]) for p in TEAM)}]
'''),
  "## Each person", "", "Who owns each kind of work is on the [roles page](../../plans/project-management/roles.md) of the project plan.", "",
  "| Person | Not built | Built, to review |", "| --- | --- | --- |"] + [f"| {p} | {byowner[p][0]} | {byowner[p][1]} |" for p in TEAM] + ["",
  "## Each area", "", "| Area | Not built | Built, to review | At a glance | In depth |", "| --- | --- | --- | --- | --- |" ]
for file, title, left, done in pages:
    ov.append(f"| {title} | {left} | {done} | [at a glance]({file}.md) | [in depth](../in-depth/{file}.md) |")
ov.append("")
open(SIM + "overview.md", "w", encoding="utf-8", newline="\n").write("\n".join(ov))

readme = ["# Tasks at a glance", "", "Every area's tasks in pictures: how many are built and how many are not, what is built and waiting for review, what is left, and what has to come first.",
  "The full lists, with who has each task, are in [in depth](../in-depth/README.md).", "", NOT, "",
  "| Page | Not built | Built, to review | PDF |", "| --- | --- | --- | --- |",
  f"| [All the tasks](overview.md) | {tl} | {td} | [PDF](../../../pdf-library/tasks/at-a-glance/overview.pdf) |"]
for file, title, left, done in pages:
    readme.append(f"| [{title}]({file}.md) | {left} | {done} | [PDF](../../../pdf-library/tasks/at-a-glance/{file}.pdf) |")
readme += ["", "All of them in one: [as one page](all-in-one.md) and [as one PDF](../../../pdf-library/tasks/at-a-glance/tasks-at-a-glance.pdf).", "",
  "These pages are made from the in-depth lists by `tools/docs-tasks.py`: change a list, run `python tools/docs-tasks.py`, then `node tools/docs-pdf.mjs`.", ""]
open(SIM + "README.md", "w", encoding="utf-8", newline="\n").write("\n".join(readme))
print(tl, td, [p[0] for p in pages])
