# Skip tracing

Feature 2 on the server (DAT-11): checks the phone numbers of a list already in the CRM, for people who use the web page instead of the
desktop app. It runs the desktop app's own engine (`engines/skip-engine`), so both give the same verdicts.

| | |
| --- | --- |
| Part | Feature service (server) |
| Language | Python 3.13 or newer; the standard library, and the engine's `phonenumbers` and `rapidfuzz` |
| Default port | 8128 |
| Owns data | No. Results not saved yet wait in a file each (lead ids, names and verdicts, no numbers) for a week; saved ones for an hour |
| Public address | None of its own: the gateway sends `/api/v1/skip-tracing/` on the CRM's address here |

## How it works

1. The page asks for a check of a list. The gateway checks the sign-in; crm-core says who the person is and whether they may check lists
   (the `import` or `review` right).
2. The service reads the whole list from crm-core, 1,000 leads at a time, as that person (`/internal/v1/projects/{id}/check-leads`): a
   browser only ever holds the 3,000 newest leads. The gateway answers `/internal/` to nobody outside.
3. The engine runs in a process and a temporary folder of its own for each check; both are gone when it ends. A list longer than
   `PART_LEADS` (25,000) is checked in parts, one after the other, so the memory a check takes stays the same
   ([parts.py](parts.py)). Leads that share a phone number, an email, an address, or a name in one ZIP code go to the same part, so
   repeats, wrong numbers and do-not-calls count across the whole list. Only a borderline "possible repeat" can come out differently.
4. The page follows the check, shows the counts and the first 3,000 results, and can cancel it. A closed page finds its check again.
5. Saving sends each changed verdict to crm-core (`lead.verdict` in `/sync/push`), which never lifts a do-not-call and keeps a verdict
   someone changed meanwhile. The page must stay open, as it brings the person's newer sign-ins. A save that broke off goes on where it
   stopped: nothing is applied twice.

A workspace can have 3 checks at the same time. Lists of up to 5,000 leads run `SHORT_CHECKS_AT_ONCE` (2) at a time and never wait behind a
long one; longer lists, and checks with a registry file, run `CHECKS_AT_ONCE` (1) at a time. In the queue no workspace's second check goes
before another workspace's first. A restart loses the running checks, and the page offers to run them again. Results outlive it when
`RESULTS_DIR` is on a volume. A lead's number is never in an answer or a log line, so people who see
numbers masked (a data researcher) can check lists too.

It finds no new numbers.

**Registry and number block files.** A person may add their agency's own National Do Not Call Registry download and a NANPA central
office code file to a check. The page sends them in pieces; the engine reads them once, uses them for every part of that check, and they
are deleted when it ends. Nothing is shared between agencies or kept for the next check (D363). Unzipped, one check takes 500 MB of
registry (about 40 million numbers) and 100 MB of number blocks; a workspace may have 10 files and 1 GB waiting. Without a registry file,
only the do-not-call marks already on the leads block a number. The service cannot tell how old a file is, so the page asks for one no
older than 31 days.

| Route | What it does |
| --- | --- |
| `GET /api/v1/skip-tracing/checks?project_id=` | The person's latest check of a list, or `null` |
| `POST /api/v1/skip-tracing/files?id=&kind=&name=&offset=` | A piece (8 MB at most) of a `dnc_registry` or `nanpa_blocks` file |
| `POST /api/v1/skip-tracing/checks` | Starts one: `project_id`, `region` (US, CA or GB), `duplicates`, `outcomes`, `files` (the ids sent) |
| `GET /api/v1/skip-tracing/checks/{id}` | Its state, progress and counts |
| `GET /api/v1/skip-tracing/checks/{id}/rows?offset=` | Its results, 100 at a time |
| `POST /api/v1/skip-tracing/checks/{id}/cancel` | Stops it |
| `POST /api/v1/skip-tracing/checks/{id}/save` | Gives the leads their verdicts |

## Settings

[env/skip-tracing.production.example](../../env/skip-tracing.production.example). No secret: each request carries the person's own sign-in.

## Run and test

```bash
python -m unittest discover -s services/skip-tracing/tests
CORE_URL=http://localhost:8107 PORT=8128 python services/skip-tracing/server.py
```

The tests use the real engine and a stand-in crm-core. Build with the repository root as the context:
`docker build -f services/skip-tracing/Dockerfile -t callerwhale-skip-tracing .`

To deploy on Coolify: an application `Skip Tracing` from the image `cw-skip-tracing`, port 8128, network alias `skip-tracing`, no domain,
a volume at `/results` (without it a new version of the service loses the results nobody saved), and a
memory limit (2 GB) so a very long list cannot take memory from the other containers. The gateway needs no setting.
