# Skip Tracing engine (Python)

A **production snapshot of one part of Caller Whale**: only the files this part needs, at the same paths as on `main`, so it can be
deployed, handed over or reviewed on its own.

| | |
| --- | --- |
| Made from | `origin/main` at `2ffc14c` (2026-12-14) |
| Content id | `aa3033918707b926c938e4b301baa3b6f3bb5e97` (the branch changes only when this does) |
| Holds | `.` (101 files) |
| Settings | none of its own |
| Build and test | pip install -r requirements.txt pytest && python -m pytest |

## Do not edit this branch

Change the code on `main`; after its CI passes, refresh the branch from a checkout of `main`:

    node tools/publish-production.mjs skip-engine-production --push
