# Product specs and the API contract

Turning research into what engineers build: a spec per feature with its acceptance checks, and the API contract the apps and
services share (`contracts/api-v1.yaml`, `contracts/events.md`). The code stays with its owners; the spec says what done means.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| SPEC-01 | Read `contracts/api-v1.yaml` and `contracts/events.md` against the running gateway; list what is missing or out of date | — | Team plan | Rana | | open |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem tests | — | Team plan | Rana | | open |
| SPEC-03 | Specs for the next web screens Reem builds, one per screen, from the [web rebuild](../../plans/text/detailed/web-rebuild/README.md) | SPEC-02 | Web rebuild | Rana | | open |
| SPEC-04 | Every new endpoint added to `api-v1.yaml` before its code, and reviewed in the pull request | SPEC-01 | Team plan | Rana | | open |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | — | Team plan | Rana | | open |
| SPEC-06 | Learn enough Go to read the `assistant` and `mcp` services and change their prompts and tool lists, with Mohammed | — | Team plan | Ahmed | | open |
