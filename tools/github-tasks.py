#!/usr/bin/env python3
"""Keep the GitHub issues of the tasks in step with the task lists (docs/2-work/tasks/*/in-depth/*.md).

The lists are the source of truth. For every task this makes or updates one issue, labelled `task`, with its area, owner, status and
review labels and its phase as the milestone; a done or dropped task's issue is closed and loses its status label. Labels and milestones
it needs are made too. Other labels a person put on an issue are kept.

    python tools/github-tasks.py            # shows what would change
    python tools/github-tasks.py --apply    # changes it (needs `gh`, logged in with write access)

Run it from the repository root on an up-to-date main, after a change to a task list is merged.
"""
import json, posixpath, re, subprocess, sys, time

REPO = "Mohammed-HeshamMohammed/Caller-Whale"
BLOB = f"https://github.com/{REPO}/blob/main/"
APPLY = "--apply" in sys.argv
TASKS = "docs/2-work/tasks/"
PHASES = ["Start and decisions", "Finish the server", "Outside setup and legal", "Screens and web rebuild", "Testing and pilot", "Launch", "After launch"]
AREAS = [("crm-backend", "CRM backend"), ("calls-and-texts", "Calls and texts"), ("web-frontend", "Web screens"), ("data", "Data and imports"),
         ("ai-and-connections", "AI and connections"), ("security", "Security"), ("infrastructure", "Infrastructure"), ("mobile-and-desktop", "Mobile and desktop"),
         ("testing", "Testing"), ("tech-research", "Tech research"), ("product-specs", "Product specs"), ("docs", "Docs"), ("business", "Company and business"),
         ("legal", "Legal and compliance")]
FIELD = lambda a: "product" if a in ("product-specs", "docs") else "company" if a in ("business", "legal") else "engineering"
TEAM = ["Mohammed", "Ahmed", "Magdy", "Reem", "Nadra", "JooJoo", "Geeha", "Joe"]
STATUS = {"open": "status: not built", "taken": "status: being worked on", "in review": "status: in review", "built": "status: built"}
LABELS = {"task": ("5319E7", "A task from the task lists (docs/2-work/tasks)"), "AI reviewed": ("BFD4F2", "An AI went through its code for bugs"),
          "human reviewed": ("0E8A16", "A person reviewed it")}
LABELS.update({f"area: {t}": ("C5DEF5", f"Tasks of {t}") for _, t in AREAS})
LABELS.update({f"owner: {p}": ("F9D0C4", f"Owned by {p}") for p in TEAM})
LABELS.update({STATUS["open"]: ("2563EB", "Not started yet"), STATUS["taken"]: ("D97706", "Someone is building it"),
               STATUS["in review"]: ("9333EA", "Waiting for a person's review"), STATUS["built"]: ("0D9488", "In the code and tested; needs work and review")})
MANAGED = lambda name: name in LABELS or name.startswith(("area: ", "owner: ", "status: "))


def gh(method, path, body=None):
    for attempt in range(8):
        r = subprocess.run(["gh", "api", "-X", method, f"repos/{REPO}/{path}", "--input", "-"], input=json.dumps(body or {}), capture_output=True, text=True)
        if r.returncode == 0:
            return json.loads(r.stdout or "null")
        if "already_exists" in r.stdout:
            return None
        if "HTTP 4" in r.stderr and "rate limit" not in (r.stdout + r.stderr).lower():
            raise SystemExit(f"{method} {path}: {r.stdout} {r.stderr}")
        time.sleep(30 * (attempt + 1))  # GitHub's limit on how fast content may be made
    raise SystemExit(f"{method} {path}: {r.stdout} {r.stderr}")


def listing(path):
    out, page = [], 1
    while True:
        got = gh("GET", f"{path}{'&' if '?' in path else '?'}per_page=100&page={page}")
        out += got
        if len(got) < 100:
            return out
        page += 1


def absolute(text, path):
    def fix(m):
        target = m.group(2)
        if re.match(r"^[a-z]+:", target) or target.startswith("#"):
            return m.group(0)
        return f"[{m.group(1)}]({BLOB}{posixpath.normpath(posixpath.join(posixpath.dirname(path), target))})"
    return re.sub(r"\[([^\]]*)\]\(([^)]*)\)", fix, text)


def tasks():
    for area, title in AREAS:
        path = f"{TASKS}{FIELD(area)}/in-depth/{area}.md"
        for line in open(path, encoding="utf-8"):
            if not re.match(r"^\| [A-Z]+-\d+ \|", line):
                continue
            tid, task, phase, needs, source, owner, who, status, ai, human = [c.strip() for c in line.strip()[1:-1].split("|")]
            ph = int(re.match(r"\[?(\d)", phase).group(1))
            head = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", task).replace("`", "").split(". Reviewed")[0].split(". Decided")[0]
            short = head if len(head) <= 90 else head[:90].rsplit(" ", 1)[0] + "…"
            labels = {"task", f"area: {title}"} | ({f"owner: {owner}"} if owner in TEAM else set())
            labels |= {STATUS[status]} if status in STATUS else set()
            labels |= {"AI reviewed"} if ai not in ("", "—") else set()
            labels |= {"human reviewed"} if human not in ("", "—") else set()
            body = "\n".join([f"<!-- task: {tid} -->", absolute(task, path), "", "| | |", "| --- | --- |",
                              f"| **Task** | [{tid}]({BLOB}{path}) in {title} |", f"| **Phase** | {ph}: {PHASES[ph]} |",
                              f"| **Needs** | {needs or '—'} |", f"| **Where** | {absolute(source, path) or '—'} |", f"| **Owner** | {owner or '—'} |",
                              f"| **Taken by** | {who or '—'} |", f"| **Status** | {status} |", f"| **AI review** | {ai or '—'} |",
                              f"| **Human review** | {human or '—'} |", "",
                              f"The task list is the source of truth: [{path}]({BLOB}{path}). Change the task there; `tools/github-tasks.py` brings this issue in step."])
            yield dict(id=tid, title=f"{tid}: {short}", body=body, labels=labels, phase=f"Phase {ph}: {PHASES[ph]}", closed=status in ("done", "dropped"))


def main():
    have = {l["name"] for l in listing("labels")}
    for name, (colour, desc) in LABELS.items():
        if name not in have:
            print("label", name)
            if APPLY:
                gh("POST", "labels", {"name": name, "color": colour, "description": desc})
    milestones = {m["title"]: m["number"] for m in listing("milestones?state=all")}
    for i, p in enumerate(PHASES):
        title = f"Phase {i}: {p}"
        if title not in milestones:
            print("milestone", title)
            if APPLY:
                milestones[title] = gh("POST", "milestones", {"title": title, "description": f"Phase {i} of the project plan (docs/2-work/plans/project-management/phases.md)"})["number"]
    issues = {}
    for i in listing("issues?state=all"):
        if "pull_request" in i:
            continue
        m = re.search(r"<!-- task: ([A-Z]+-\d+) -->", i.get("body") or "") or re.match(r"^([A-Z]+-\d+): ", i["title"])
        if m:
            issues.setdefault(m.group(1), i)
    made = changed = 0
    for t in tasks():
        i = issues.get(t["id"])
        if i is None:
            if t["closed"]:
                continue
            print("new", t["title"])
            made += 1
            if APPLY:
                gh("POST", "issues", {"title": t["title"], "body": t["body"], "labels": sorted(t["labels"]), "milestone": milestones[t["phase"]]})
                time.sleep(2)
            continue
        kept = {l["name"] for l in i["labels"] if not MANAGED(l["name"])}
        labels = (t["labels"] - set(STATUS.values()) if t["closed"] else t["labels"]) | kept
        want = {"title": t["title"], "body": t["body"], "labels": sorted(labels), "milestone": milestones.get(t["phase"]), "state": "closed" if t["closed"] else "open"}
        # What GitHub keeps can differ in form only: a note added under the text, or a link written as code.
        stored = re.sub(r"\(`` (\S+) ``\)", r"(\1)", (i.get("body") or "").split("\n\n---\n_Generated by")[0])
        now = {"title": i["title"], "body": stored, "labels": sorted(l["name"] for l in i["labels"]),
               "milestone": (i.get("milestone") or {}).get("number"), "state": i["state"]}
        diff = {k: v for k, v in want.items() if now[k] != v}
        if diff:
            print("update", t["id"], ", ".join(diff))
            changed += 1
            if APPLY:
                gh("PATCH", f"issues/{i['number']}", diff)
                time.sleep(1)
    print(f"{made} to make, {changed} to update" + ("" if APPLY else " (nothing changed: run with --apply)"))


if __name__ == "__main__":
    main()
