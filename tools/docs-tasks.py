#!/usr/bin/env python3
# Writes the tasks in pictures (docs/2-work/tasks/<field>/at-a-glance/), each field's page, the tasks by phase, the overview and the
# team's pages, all from the lists in docs/2-work/tasks/<field>/in-depth/, so they never disagree.
#
#   python tools/docs-tasks.py      then   node tools/docs-pdf.mjs   to rebuild the PDFs and all-in-one pages

import re, os
from collections import Counter

TASKS = "docs/2-work/tasks/"
FIELDS = [  # folder, title, what it holds
    ("engineering", "Engineering", "The server, calls and texts, screens, data, AI, security, infrastructure, the apps and testing."),
    ("product", "Product", "Specs and the docs."),
    ("company", "Company", "The company and its business, and legal and compliance."),
]
# The phases of the project plan (docs/2-work/plans/project-management/phases.md): a task's scope is its phase.
PHASES = ["Start and decisions", "Finish the server", "Outside setup and legal", "Screens and web rebuild", "Testing and pilot",
          "Launch", "After launch"]
anchor = lambda i: f"{i}-{PHASES[i].lower().replace(' ', '-')}"
for fld, _, _ in FIELDS:
    os.makedirs(TASKS + fld + "/at-a-glance", exist_ok=True)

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
    ("tech-research", "Research", "Tech research"),
    ("product-specs", "Specs", "Product specs"),
    ("docs", "Docs", "Docs"),
    ("business", "Business", "Company and business"),
    ("legal", "Legal", "Legal and compliance"),
]
FIELD_OF = {a: ("product" if a in ("product-specs", "docs") else "company" if a in ("business", "legal") else "engineering") for a, _, _ in AREAS}
NOT = "**Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done."

def parse(name):
    rows = []
    for line in open(TASKS + FIELD_OF[name] + "/in-depth/" + name + ".md", encoding="utf-8"):
        line = line.strip()
        if not re.match(r"^\| [A-Z]+-\d+ \|", line):
            continue
        # ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review
        cells = [c.strip() for c in line[1:-1].split("|")]
        assert len(cells) == 10, (name, cells[0], "needs ten columns, AI review and Human review included")
        phase = int(re.match(r"\[?(\d)", cells[2]).group(1))
        rows.append(dict(id=cells[0], task=cells[1], phase=phase, needs=cells[3], owner=cells[5], who=cells[6], status=cells[7],
                         ai=cells[8], human=cells[9], area=name))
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

def status_pie(title, left, built, done):
    """A pie of not built, built and done. Mermaid colours slices largest first, so they are listed largest first; an empty slice is left out."""
    slices = sorted([s for s in (("Not built", left, BLUE), ("Built, to review", built, TEAL), ("Done", done, GREEN)) if s[1]], key=lambda x: -x[1])
    return M("\n".join([colours(*[c for _, _, c in slices]), "pie showData", f"    title {title}"] + [f'    "{n}" : {v}' for n, v, _ in slices]))

def stand(left, built, done):
    """The one-line count: not built, built and, when there are any, done."""
    return f"{left} not built, {built} built and waiting for work and review" + (f", {done} done" if done else "")
OWNER_COLOURS = ["#2563EB", "#0D9488", "#D97706", "#9333EA", "#DB2777", "#16A34A", "#EA580C", "#4F46E5"]
TEAM = ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]  # the roles page of the project plan

DEFS = """    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A"""

data = {a[0]: parse(a[0]) for a in AREAS}
allrows = {r["id"]: r for rows in data.values() for r in rows}

# A review cell holds the pull requests or notes of that review; an em dash (or nothing) means none yet.
def reviewed(cell):
    return cell.strip() not in ("", "—", "-")

def reviews(rows):
    return sum(reviewed(r["ai"]) for r in rows), sum(reviewed(r["human"]) for r in rows)

def review_word(r):
    return ", ".join(w for w, k in (("AI", "ai"), ("human", "human")) if reviewed(r[k])) or "—"

STATUSES = ("open", "taken", "in review", "built", "done", "dropped")

def done_count(rows):
    return sum(r["status"] == "done" for r in rows)

def kept(rows):
    """A dropped task is not counted anywhere: Not built, Built and Done add up to the tasks that are not dropped."""
    return [r for r in rows if r["status"] != "dropped"]

def counts(rows):
    c = Counter(r["status"] for r in rows)
    assert set(c) <= set(STATUSES), c
    return c["open"] + c["taken"] + c["in review"], c["built"], c["taken"] + c["in review"], c["done"]

pages = []
for file, shortname, title in AREAS:
    rows = data[file]
    left, done, moving, finished = counts(rows)
    ai, hu = reviews(rows)
    out = [f"# {title} at a glance", "", f"**{stand(left, done, finished)}.** {NOT}", "",
           f"**Reviewed:** {ai} of {len(rows)} by AI, {hu} by a person. A task's reviews are in its list's **AI review** and **Human review** columns.", ""]
    # Mermaid colours a pie's slices largest first, so the slices are listed largest first with their colours.
    slices = [("Not built", left - moving, BLUE)] + ([("Being worked on", moving, AMBER)] if moving else []) + \
        ([("Built, to review", done, TEAL)] if done else []) + ([("Done", finished, GREEN)] if finished else [])
    slices.sort(key=lambda x: -x[1])
    pie = [colours(*[c for _, _, c in slices]), "pie showData", f"    title {title}"] + [f'    "{n}" : {v}' for n, v, _ in slices]
    out += ["## Where the tasks stand", "", M(chr(10).join(pie))]
    per_phase = Counter(r["phase"] for r in rows if r["status"] not in ("built", "done"))
    if per_phase:
        out += ["## Not built, by phase", "",
                M(bars(BLUE) + '\nxychart-beta\n    title "Not built, by phase"\n    x-axis [' + ", ".join(f'"{i}"' for i in range(7)) +
                  f']\n    y-axis "Tasks" 0 --> {max(per_phase.values()) + 2}\n    bar [' + ", ".join(str(per_phase[i]) for i in range(7)) + "]"),
                "The phases of the [project plan](../../../plans/project-management/phases.md): " +
                " · ".join(f"**{i}** {PHASES[i]}" for i in range(7)) + ". Every task by phase: [by phase](../../by-phase.md).", ""]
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
            for k in range(0, len(mine), 4):
                pictures.append(mine[k:k + 4])
        for chunk in pictures:
            members = list(dict.fromkeys([i for e in chunk for i in e]))
            # A task that only leads to one other goes first, so it is drawn beside the arrows and not on top of one.
            members.sort(key=lambda i: any(y == i for _, y in chunk) or sum(x == i for x, _ in chunk) != 1)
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
    open(TASKS + FIELD_OF[file] + "/at-a-glance/" + file + ".md", "w", encoding="utf-8", newline="\n").write("\n".join(out))
    pages.append((file, title, left, done))

# overview
tl = sum(p[2] for p in pages); td = sum(p[3] for p in pages)
owned = lambda p: [r for rows in data.values() for r in rows if r["owner"] == p]
tai, thu = reviews(allrows.values())
REVIEWS_NOTE = ("**Not built**, **Built, to review** and **Done** add up to every task of the area. **AI reviewed** counts tasks whose code an AI "
                "has gone through for bugs, fixed what it found with tests and recorded in the task; a task still open whose built part was "
                "reviewed counts too, so it can be more than the built ones. **Human reviewed** counts tasks a person has reviewed. "
                "A built task is done only after a person's review.")
tdone = done_count(allrows.values())
byowner = {p: [0, 0] for p in TEAM}
for rows in data.values():
    for r in rows:
        assert r["owner"] in byowner, r
        if r["status"] not in ("done", "dropped"):
            byowner[r["owner"]][r["status"] == "built"] += 1
PHASE_COUNTS = [[0, 0] for _ in PHASES]
for r in allrows.values():
    if r["status"] != "done":
        PHASE_COUNTS[r["phase"]][r["status"] == "built"] += 1
PHASE_CHART = M(bars(BLUE) + f"""
xychart-beta
    title "Tasks not built, by phase"
    x-axis [{", ".join(f'"{i}"' for i in range(7))}]
    y-axis "Tasks" 0 --> {max(c[0] for c in PHASE_COUNTS) + 5}
    bar [{", ".join(str(c[0]) for c in PHASE_COUNTS)}]
""")
names = ", ".join(f'"{s}"' for _, s, _ in AREAS)
lefts = ", ".join(str(counts(data[f])[0]) for f, _, _ in AREAS)
dones = ", ".join(str(counts(data[f])[1]) for f, _, _ in AREAS)
top = max(counts(data[f])[0] for f, _, _ in AREAS) + 5
ov = [ "# All the tasks at a glance", "", f"**{stand(tl, td, tdone)}.** {NOT}", "",
  f"**Reviewed:** {tai} of {len(allrows)} by AI, {thu} by a person.", "",
  "## Where the tasks stand", "", status_pie("Every task", tl, td, tdone),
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
  "## Tasks not built, by phase", "", PHASE_CHART, " · ".join(f"**{i}** {PHASES[i]}" for i in range(7)) + ". Every task by phase: [by phase](by-phase.md).", "",
  "## Tasks not built, by owner", "", M(bars(BLUE) + f'''
xychart-beta
    title "Tasks not built, by owner"
    x-axis [{", ".join(f'"{p}"' for p in TEAM)}]
    y-axis "Tasks" 0 --> {max(byowner[p][0] for p in TEAM) + 5}
    bar [{", ".join(str(byowner[p][0]) for p in TEAM)}]
'''),
  "## Each person", "", "Who owns each kind of work is on the [roles page](../plans/project-management/roles.md) of the project plan, and each person's tasks are on their [team page](../../3-company/team/README.md).", "",
  "| Person | Not built | Built, to review | Done | AI reviewed | Human reviewed |", "| --- | --- | --- | --- | --- | --- |"] + [
  f"| {p} | {byowner[p][0]} | {byowner[p][1]} | {done_count(owned(p))} | {' | '.join(map(str, reviews(owned(p))))} |" for p in TEAM] + ["",
  "## Each area", "", REVIEWS_NOTE, "", "| Field | Area | Not built | Built, to review | Done | AI reviewed | Human reviewed | At a glance | In depth |",
  "| --- | --- | --- | --- | --- | --- | --- | --- | --- |"]
FTITLE = {f: t for f, t, _ in FIELDS}
for file, title, left, done in pages:
    fd = FIELD_OF[file]
    ov.append(f"| [{FTITLE[fd]}]({fd}/README.md) | {title} | {left} | {done} | {done_count(data[file])} | {' | '.join(map(str, reviews(data[file])))} | [at a glance]({fd}/at-a-glance/{file}.md) | [in depth]({fd}/in-depth/{file}.md) |")
ov.append(f"| **In all** | | **{tl}** | **{td}** | **{tdone}** | **{tai}** | **{thu}** | | |")
ov += ["", "These pages are made from the in-depth lists by `tools/docs-tasks.py`: change a list, run `python tools/docs-tasks.py`, then `node tools/docs-pdf.mjs`.", ""]
open(TASKS + "overview.md", "w", encoding="utf-8", newline="\n").write("\n".join(ov))

# Each field's page: its areas, with both versions and their PDFs.
LIB = "../../../pdf-library/tasks/"
for fld, ftitle, holds in FIELDS:
    mine = [p for p in pages if FIELD_OF[p[0]] == fld]
    fl = sum(p[2] for p in mine); fb = sum(p[3] for p in mine)
    fdone = sum(done_count(data[p[0]]) for p in mine); fai, fhu = reviews([r for p in mine for r in data[p[0]]])
    fr = ["# " + ftitle + " tasks", "", holds, "", f"**{stand(fl, fb, fdone)}.** {NOT}", "",
          status_pie(ftitle, fl, fb, fdone),
          REVIEWS_NOTE, "",
          "| Area | Not built | Built, to review | Done | AI reviewed | Human reviewed | At a glance | In depth |", "| --- | --- | --- | --- | --- | --- | --- | --- |"]
    for file, title, left, done in mine:
        fr.append(f"| **{title}** | {left} | {done} | {done_count(data[file])} | {' | '.join(map(str, reviews(data[file])))} | [page](at-a-glance/{file}.md), [PDF]({LIB}{fld}/at-a-glance/{file}.pdf) | "
                  f"[page](in-depth/{file}.md), [PDF]({LIB}{fld}/in-depth/{file}.pdf) |")
    fr.append(f"| **In all** | **{fl}** | **{fb}** | **{fdone}** | **{fai}** | **{fhu}** | | |")
    fr += ["", f"All of this field in one: at a glance ([page](at-a-glance/all-in-one.md), [PDF]({LIB}{fld}/at-a-glance/{fld}-tasks-at-a-glance.pdf)), "
           f"in depth ([page](in-depth/all-in-one.md), [PDF]({LIB}{fld}/in-depth/{fld}-tasks-in-depth.pdf)).", "",
           "Each task's phase is its scope in the [project plan](../../plans/project-management/phases.md); every task by phase: [by phase](../by-phase.md). "
           "How tasks are taken, and their statuses: [tasks](../README.md).", ""]
    open(TASKS + fld + "/README.md", "w", encoding="utf-8", newline="\n").write("\n".join(fr))

# Every task by phase: the scope of the work, from the project plan's phases.
ATITLE = {f: t for f, _, t in AREAS}
WORD = {"open": "Not built", "taken": "Being worked on", "in review": "In review", "built": "Built, to review", "done": "Done"}
bp = ["# Tasks by phase", "", "Every task under the phase of the [project plan](../plans/project-management/phases.md) it belongs to: its scope. "
      "A task's phase is in its list's **Phase** column.", "", NOT, "", PHASE_CHART,
      "| Phase | Not built | Built, to review |", "| --- | --- | --- |"]
bp += [f"| [{i} {PHASES[i]}](#{anchor(i)}) | {PHASE_COUNTS[i][0]} | {PHASE_COUNTS[i][1]} |" for i in range(7)]
bp.append("")
order = {"in review": 0, "taken": 1, "open": 2, "built": 3, "done": 4}
for i in range(7):
    rows = sorted([r for r in allrows.values() if r["phase"] == i], key=lambda r: (order.get(r["status"], 9), r["id"]))
    bp += [f"## {i} {PHASES[i]}", "", "| ID | Task | Area | Owner | Status | Reviewed by |", "| --- | --- | --- | --- | --- | --- |"]
    bp += [f"| {r['id']} | {plain(r['task'])} | [{ATITLE[r['area']]}]({FIELD_OF[r['area']]}/in-depth/{r['area']}.md) | "
           f"[{r['owner']}](../../3-company/team/{r['owner'].lower()}.md) | "
           f"{WORD.get(r['status'], r['status'])} | {review_word(r)} |" for r in rows]
    bp.append("")
bp += ["This page is made by `tools/docs-tasks.py` from the task lists.", ""]
open(TASKS + "by-phase.md", "w", encoding="utf-8", newline="\n").write("\n".join(bp))
print(tl, td, [p[0] for p in pages])

# The team: one page per person, from the roles page of the project plan (who owns what, the RACI chart) and the task lists,
# so a person's page always shows the tasks they own now.
TEAMDIR = "docs/3-company/team/"
ROLES = "docs/2-work/plans/project-management/roles.md"
os.makedirs(TEAMDIR, exist_ok=True)
roles_text = open(ROLES, encoding="utf-8").read()
people, raci, who_cols = {}, [], []
for line in roles_text.splitlines():
    cells = [c.strip() for c in line.strip().strip("|").split("|")]
    if len(cells) == 3 and cells[0] in TEAM:
        people[cells[0]] = dict(role=cells[1], owns=cells[2])
    if cells[0] == "Work" and "Mohammed" in cells:
        who_cols = cells[1:]
    elif who_cols and len(cells) == len(who_cols) + 1 and not cells[0].startswith("---"):
        raci.append((cells[0], dict(zip(who_cols, cells[1:]))))
assert set(people) == set(TEAM), people.keys()
AREA_TITLE = {f: t for f, _, t in AREAS}
slug = lambda p: p.lower()
STATUS_WORD = {"open": "Not built", "taken": "Being worked on", "in review": "In review", "built": "Built, to review", "done": "Done"}

def letters(cell):
    return set(re.findall(r"\b[ARCI]\b", re.sub(r"\(.*?\)", "", cell.replace("*", ""))))

for p in TEAM:
    info = people[p]
    mine = [(f, r) for f in data for r in kept(data[f]) if r["owner"] == p]
    left = sum(r["status"] not in ("built", "done") for _, r in mine)
    built = sum(r["status"] == "built" for _, r in mine)
    pdone = sum(r["status"] == "done" for _, r in mine)
    rows = {k: [w for w, cols in raci if k in letters(cols.get(p, ""))] for k in "ARCI"}
    owns = [o.strip() for o in info["owns"].split(";") if o.strip()]
    pai, phu = reviews([r for _, r in mine])
    out = [f"# {p}", "", f"**{info['role']}.** {len(mine)} tasks: {stand(left, built, pdone)}; "
           f"{pai} reviewed by AI, {phu} by a person.", "",
           "**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.", ""]
    mm = ["mindmap", f"  root(({p}))", "    Owns"] + [f"      {mind(o)}" for o in owns]
    if rows["A"]:
        mm += ["    Answers for"] + [f"      {mind(w)}" for w in rows["A"]]
    out += ["## What " + p + " owns", "", M("\n".join(mm))]
    if mine:
        out += ["## Where the tasks stand", "", status_pie(f"{p}'s tasks", left, built, pdone)]
    out += ["## In the RACI chart", "", "R does the work, A answers for it, C is asked first, I is told. The whole chart is on the "
            "[roles page](../../2-work/plans/project-management/roles.md).", "", "| | Work |", "| --- | --- |"]
    for k, word in (("A", "Answers for"), ("R", "Does"), ("C", "Is asked first"), ("I", "Is told")):
        if rows[k]:
            out.append(f"| **{word}** | {'; '.join(rows[k])} |")
    out.append("")
    if mine:
        out += ["## The tasks", "", "| ID | Task | Area | Phase | Status | Reviewed by |", "| --- | --- | --- | --- | --- | --- |"]
        order = {"in review": 0, "taken": 1, "open": 2, "built": 3, "done": 4}
        for f, r in sorted(mine, key=lambda x: (order.get(x[1]["status"], 9), x[1]["id"])):
            out.append(f"| {r['id']} | {plain(r['task'])} | [{AREA_TITLE[f]}](../../2-work/tasks/{FIELD_OF[f]}/in-depth/{f}.md) | "
                       f"[{r['phase']} {PHASES[r['phase']]}](../../2-work/tasks/by-phase.md#{anchor(r['phase'])}) | {STATUS_WORD.get(r['status'], r['status'])} | {review_word(r)} |")
        out.append("")
    out += ["This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run "
            "`python tools/docs-tasks.py`.", ""]
    open(TEAMDIR + slug(p) + ".md", "w", encoding="utf-8", newline="\n").write("\n".join(out))

per = {p: [0, 0] for p in TEAM}
for rows in data.values():
    for r in rows:
        if r["status"] not in ("done", "dropped"):
            per[r["owner"]][r["status"] == "built"] += 1
team = ["# Team", "", "Who is on the team, what each person owns and decides, and how work moves between people.", "",
  "**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.", "",
  "## Who leads what", "", M('''flowchart TB
    MO["Mohammed<br/>Founder, CEO<br/>Go code, architecture, production approval,<br/>carriers, legal"]
    AH["Ahmed<br/>Co-lead<br/>directs the engineers, AI, specs"]
    MA["Magdy<br/>Co-founder, COO<br/>engineering day to day, servers"]
    RA["Rana<br/>Tech researcher<br/>research on the tech only"]
    JJ["JooJoo<br/>CRO<br/>sales, demos, support"]
    subgraph ENG["The engineers"]
        RE["Reem<br/>Lead developer<br/>CRM and website screens"]
        GE["Geeha<br/>Mobile app"]
        JO["Joe<br/>Security"]
    end
    MO --> AH
    MO --> MA
    MO --> JJ
    AH --> ENG
    MA --> ENG
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef lead fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    class MO lead
'''),
  "## Tasks each person owns", "", M(bars(BLUE) + f'''
xychart-beta
    title "Tasks not built, by owner"
    x-axis [{", ".join(f'"{p}"' for p in TEAM)}]
    y-axis "Tasks" 0 --> {max(per[p][0] for p in TEAM) + 5}
    bar [{", ".join(str(per[p][0]) for p in TEAM)}]
'''),
  "## The people", "", "| Person | Role | Owns | Not built | Built, to review | Done | AI reviewed | Human reviewed |", "| --- | --- | --- | --- | --- | --- | --- | --- |"]
team += [f"| [{p}]({slug(p)}.md) | {people[p]['role']} | {people[p]['owns']} | {per[p][0]} | {per[p][1]} | {done_count(owned(p))} | {' | '.join(map(str, reviews(owned(p))))} |" for p in TEAM]
team.append(f"| **In all** | | | **{tl}** | **{td}** | **{tdone}** | **{tai}** | **{thu}** |")
team += ["", "Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.", "",
  "## More", "", "- [How we work](how-we-work.md): how a task is taken, built, reviewed and released.",
  "- [Roles and the RACI chart](../../2-work/plans/project-management/roles.md): who does, answers for, is asked and is told, for each kind of work.",
  "- [Every task](../../2-work/tasks/README.md), with its owner, and [by phase](../../2-work/tasks/by-phase.md).", "",
  "The people pages and the numbers here are made by `tools/docs-tasks.py` from the roles page and the task lists.", ""]
open(TEAMDIR + "README.md", "w", encoding="utf-8", newline="\n").write("\n".join(team))
print("team", {p: per[p] for p in TEAM})

# The counts on the tasks page, between its markers, so the hand-written page never shows old numbers.
TOTAL = len(kept(allrows.values()))
dropped = len(allrows) - TOTAL
counts_md = [f"In all: **{TOTAL} tasks**" + (f" ({dropped} more dropped, not counted)" if dropped else "") + f". **{tl}** are not built yet (open, taken or in review), and **{td}** are built but need work and review; **{tdone}** {'is' if tdone == 1 else 'are'} done. "
             f"**{tai}** have had an AI review and **{thu}** a person's review.", "", REVIEWS_NOTE, "",
             "| Field | Area | Not built | Built, to review | Done | AI reviewed | Human reviewed | Owners |", "| --- | --- | --- | --- | --- | --- | --- | --- |"]
for file, title, left, done in pages:
    fd = FIELD_OF[file]
    owners = ", ".join(f"[{o}](../../3-company/team/{o.lower()}.md)" for o, _ in Counter(r["owner"] for r in data[file]).most_common())
    counts_md.append(f"| [{FTITLE[fd]}]({fd}/README.md) | [{title}]({fd}/in-depth/{file}.md) ([at a glance]({fd}/at-a-glance/{file}.md)) | {left} | {done} | {done_count(data[file])} | {' | '.join(map(str, reviews(data[file])))} | {owners} |")
counts_md.append(f"| **In all** | | **{tl}** | **{td}** | **{tdone}** | **{tai}** | **{thu}** | |")
readme_path = TASKS + "README.md"
text = open(readme_path, encoding="utf-8").read()
a = text.index("<!-- counts: written by tools/docs-tasks.py -->"); b = text.index("<!-- /counts -->")
text = text[:a] + "<!-- counts: written by tools/docs-tasks.py -->\n" + "\n".join(counts_md) + "\n" + text[b:]
open(readme_path, "w", encoding="utf-8", newline="\n").write(text)

def between(path, start, end, lines):
    raw = open(path, encoding="utf-8", newline="").read()
    nl = "\r\n" if "\r\n" in raw else "\n"
    text = raw.replace("\r\n", "\n")
    a = text.index(start); b = text.index(end)
    text = text[:a] + start + "\n" + "\n".join(lines) + "\n" + text[b:]
    open(path, "w", encoding="utf-8", newline="").write(text.replace("\n", nl))

# The project plan's phases page: how many tasks each phase holds, linked to the tasks by phase.
PM = "docs/2-work/plans/project-management/"
between(PM + "phases.md", "<!-- phase counts: written by tools/docs-tasks.py -->", "<!-- /phase counts -->",
        ["Each task's **Phase** column says which phase it belongs to: its scope.", "",
         "| Phase | Tasks not built | Built, to review |", "| --- | --- | --- |"] +
        [f"| [{i} {PHASES[i]}](../../tasks/by-phase.md#{anchor(i)}) | {PHASE_COUNTS[i][0]} | {PHASE_COUNTS[i][1]} |" for i in range(7)])

# The work breakdown: each work package's task list, linked, with its counts.
wb = open(PM + "work-breakdown.md", encoding="utf-8").read().replace("\r\n", "\n")
wa = wb.index("<!-- work packages: written by tools/docs-tasks.py -->"); wz = wb.index("<!-- /work packages -->")
LIST = {"CRM backend": "crm-backend", "Calls and texts": "calls-and-texts", "Web frontend": "web-frontend", "Web screens": "web-frontend",
        "Data": "data", "Data and imports": "data", "AI and connections": "ai-and-connections", "Security": "security",
        "Infrastructure": "infrastructure", "Mobile and desktop": "mobile-and-desktop", "Testing": "testing", "Tech research": "tech-research", "Product specs": "product-specs",
        "Legal": "legal", "Legal and compliance": "legal", "Business": "business", "Company and business": "business", "Docs": "docs"}
wrows = ["| Work package | Owner | Task list | Not built | Built, to review |", "| --- | --- | --- | --- | --- |"]
for line in wb[wa:wz].split("\n"):
    c = [x.strip() for x in line.strip().strip("|").split("|")]
    if len(c) == 5 and c[0] not in ("Work package", "---"):
        name = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", c[2])
        f = LIST[name]
        left, done = counts(data[f])[:2]
        wrows.append(f"| {c[0]} | {c[1]} | [{ATITLE[f]}](../../tasks/{FIELD_OF[f]}/in-depth/{f}.md) | {left} | {done} |")
between(PM + "work-breakdown.md", "<!-- work packages: written by tools/docs-tasks.py -->", "<!-- /work packages -->", wrows)

def replaced(path, *pairs):
    raw = open(path, encoding="utf-8", newline="").read()
    for pattern, new in pairs:
        raw, n = re.subn(pattern, new, raw, flags=re.M)
        assert n == 1, (path, pattern, n)
    open(path, "w", encoding="utf-8", newline="").write(raw)

# The project at a glance: how many tasks.
replaced(PM + "overview.md", (r"^```mermaid\n%%\{init[^\n]*\npie showData\n    title \d+ tasks[^`]*```\n", status_pie(f"{TOTAL} tasks, {tdone or 'none'} done", tl, td, tdone)),
         (r"^(No task is done|\d+ tasks? (is|are) done)\.", f"{tdone} task{' is' if tdone == 1 else 's are'} done." if tdone else "No task is done."))

# The status report: each workstream's counts, and its chart.
STREAMS = [("CRM server", "crm-backend"), ("Calls and texts", "calls-and-texts"), ("Screens and website", "web-frontend"),
           ("Lists and skip tracing", "data"), ("AI", "ai-and-connections"), ("Security", "security"), ("Hosting and releases", "infrastructure"),
           ("Desktop app", "mobile-and-desktop"), ("Checks", "testing"), ("Legal", "legal"), ("Business", "business")]
built = {f: counts(data[f])[1] for _, f in STREAMS}
replaced(PM + "status.md", (r"^    bar \[[^\]]*\]", "    bar [" + ", ".join(str(round(100 * built[f] / len(data[f]))) for _, f in STREAMS) + "]"),
         *[(rf"^\| {re.escape(n)} \| \d+ \| \d+ \|", f"| {n} | {built[f]} | {len(data[f])} |") for n, f in STREAMS])
