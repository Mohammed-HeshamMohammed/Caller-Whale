# Mobile and desktop, simply

**7 left, 1 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Mobile and desktop
    "Left" : 7
    "Done" : 1
```

## Done

```mermaid
mindmap
  root((Done))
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

An arrow means the first task must be done before the next.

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
```

Every task with its details and who has it: [Mobile and desktop](../detailed/mobile-and-desktop.md).
