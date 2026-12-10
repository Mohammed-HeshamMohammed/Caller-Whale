# Docs at a glance

**3 not built, 7 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 10 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Docs
    "Built, to review" : 7
    "Not built" : 3
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 3
    bar [1, 0, 0, 1, 0, 1, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DOC-01 The at-a-glance product pages, pictures first, with a PDF each and all in one
    DOC-02 The in-depth product pages
    DOC-03 Flow charts, at a glance and in depth, each with a PDF and all in one
    DOC-04 The PDF tool: colours by meaning, diagrams drawn large enough to read
    DOC-05 Every page says plainly that nothing is finished yet, and no page carries a creation date
    DOC-07 Tasks, at a glance and in depth, with a PDF each and all in one
    DOC-08 Every task checked against the code
```

## Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DOC-06 Keep every page true to the code
      DOC-09 Tasks of an early phase that need a later one
      DOC-10 Bring services/telnyx/README.md up to date
```

Every task with its details and who has it: [Docs](../in-depth/docs.md).
