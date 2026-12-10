# Mobile and desktop at a glance

**7 not built, 1 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 8 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Mobile and desktop
    "Not built" : 7
    "Built, to review" : 1
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 5
    bar [3, 1, 0, 1, 0, 0, 2]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DSK-03 The desktop app wraps the CRM screens and runs the skip tracing engine
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#EA580C', 'pie2': '#9333EA', 'pie3': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Geeha" : 3
    "Reem" : 3
    "Mohammed" : 1
```

## Left

```mermaid
mindmap
  root((Left))
    Geeha
      MOB-01 Learn Flutter on a small prototype screen of the CRM
      MOB-02 Decide the mobile app's first scope for example: leads, callbacks, calls on the go
      MOB-04 Build the mobile app: calls, texts and follow-ups away from the desk
    Reem
      DSK-01 Upgrade the desktop app's glib dependency still 0.18.5; Tauri is on version 2
      DSK-02 The older desktop app apps/lists-desktop: keep or archive
      DSK-04 The desktop app on Mac
    Mohammed
      MOB-03 Decide whether the desktop app stays or the mobile app takes its place
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    MOB_01["MOB-01<br/>Learn Flutter on a small..."]
    MOB_02["MOB-02<br/>Decide the mobile app's..."]
    MOB_03["MOB-03<br/>Decide whether the..."]
    MOB_04["MOB-04<br/>Build the mobile app"]
    MOB_01 --> MOB_02
    MOB_02 --> MOB_03
    MOB_02 --> MOB_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Mobile and desktop](../in-depth/mobile-and-desktop.md).
