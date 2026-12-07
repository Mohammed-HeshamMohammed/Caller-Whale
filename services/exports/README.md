# Exports

Feature 7 (CRM-36): call lists, mail lists and report files, as PDF or CSV. The whole-workspace download comes later (CRM-37).

| | |
| --- | --- |
| Part | Feature service (server) |
| Language | Python 3.13 or newer, standard library only (the PDFs are written by `pdf.py`) |
| Default port | 8117 |
| Owns data | No. It keeps nothing and reads no database |
| Public address | `exports.callerwhale.com`, through the gateway (`ROUTES`) |

## How it works

Each file is made from what crm-core answers the person asking. Their own sign-in (`Authorization`) and agency (`x-callerwhale-org`)
are passed on to crm-core, which checks them, decides what they may take out and records every export with its kind. A refusal from
crm-core comes back as it is. Without a sign-in nothing is asked.

Who may: the same as the leads CSV. The owner and admins any leads; a team lead only a team they lead, and only when the owner allows
team leads to export; nobody else. The report: the owner and admins, or a team lead for a team they lead (and a client it works for).

| Route | What it gives |
| --- | --- |
| `GET /api/v1/files/call-list?team_id=&format=pdf\|csv` | Leads to call: name, phone, stage, next action. Leads marked do-not-call and numbers blocked for calls are left out. crm-core records it as a `call_list` export |
| `GET /api/v1/files/mail-list?team_id=&format=pdf\|csv` | Name and mailing address of each lead that has one. The PDF is address labels, 30 to a Letter sheet (3 across, 10 down, 2.625 by 1 inch). Recorded as a `mail_list` export |
| `GET /api/v1/files/report?period=week\|month&team_id=&client_id=` | The last full week's or month's results in the agency's time zone (calls, reached, appointments, deals won and their value), as one PDF page. Totals only: no lead is named |

A PDF lists at most 10,000 rows and says so; the CSV has every row. In a CSV this service writes, a cell that starts like a formula is
kept as text. Text the standard PDF fonts cannot show becomes "?".

## Settings

[env/exports.production.example](../../env/exports.production.example): `PORT`, `CRM_URL` (crm-core on the private network) and
`CORS_ORIGINS` (the CRM's address, so a browser may download). No secret.

## Run and test

```bash
python -m unittest discover -s services/exports/tests
CRM_URL=http://localhost:8107 PORT=8117 python services/exports/server.py
```

The tests run against a stand-in crm-core. Build with the repository root as the context:
`docker build -f services/exports/Dockerfile -t callerwhale-exports .`

To deploy on Coolify: an application `exports` from this Dockerfile, port 8117, network alias `exports`, no domain of its own; then
add `exports.callerwhale.com=http://exports:8117` to the gateway's `ROUTES` and redeploy the gateway.
