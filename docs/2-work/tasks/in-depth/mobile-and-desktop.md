# Mobile (started) and desktop (parked)

Geeha starts on the mobile app now, learning Flutter first. The desktop app waits until the web version is done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| MOB-01 | Learn Flutter on a small prototype screen of the CRM | — | [Team](../../../4-history/old-docs/team/README.md#not-covered-yet) | Geeha | | open |
| MOB-02 | Decide the mobile app's first scope (for example: leads, callbacks, calls on the go) | MOB-01, Rana's research | Team plan | Geeha | | open |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | MOB-02 | Team plan | Mohammed | | open |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | Desktop un-parked | Step 43 | Reem | | open |
| DSK-02 | The older desktop app (`apps/lists-desktop`): keep or archive | — | Step 53 | Reem | | open |
| DSK-04 | The desktop app on Mac | — | [The apps](../../../1-product/what-it-is/in-depth/the-apps.md) | Reem | | open |
| MOB-04 | Build the mobile app: calls, texts and follow-ups away from the desk | MOB-02 | [The apps](../../../1-product/what-it-is/in-depth/the-apps.md) | Geeha | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (`apps/crm-desktop`) | — | `apps/crm-desktop/src/main.rs`, `sidecar.rs`, `.github/workflows/release-crm.yml` | Reem | | built |
