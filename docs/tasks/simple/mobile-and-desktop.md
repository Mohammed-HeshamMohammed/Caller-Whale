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
    DSK-03 The desktop app wraps the CRM screens...
```

## Left

```mermaid
mindmap
  root((Left))
    MOB-01 Learn Flutter on a small prototype...
    MOB-02 Decide the mobile app's first scope
    MOB-03 Decide whether the desktop app stays or...
    DSK-01 Upgrade the desktop app's glib...
    DSK-02 The older desktop app
    DSK-04 The desktop app on Mac
    MOB-04 Build the mobile app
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
