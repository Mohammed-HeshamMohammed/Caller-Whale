# Caller Whale: product tasks at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [product-tasks-at-a-glance.pdf](../../../../pdf-library/tasks/product/at-a-glance/product-tasks-at-a-glance.pdf).

## Contents

- [Product specs at a glance](#product-specs-at-a-glance)
- [Docs at a glance](#docs-at-a-glance)

---

## Product specs at a glance

**6 not built, 0 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 6 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Product specs
    "Not built" : 6
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 5
    bar [3, 1, 0, 1, 0, 1, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Left

```mermaid
mindmap
  root((Left))
    Ahmed
      SPEC-01 Read contracts/api-v1.yaml and contracts/events.md against the running gateway
      SPEC-02 A spec template
      SPEC-03 Specs for the next web screens Reem and Nadra build, one per screen, from the web rebuild
      SPEC-04 Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request
      SPEC-05 The product numbers
      SPEC-06 Learn enough Go to read the assistant and mcp services and change their prompts and tool...
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    SPEC_02["SPEC-02<br/>A spec template"]
    SPEC_03["SPEC-03<br/>Specs for the next web..."]
    SPEC_02 --> SPEC_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    SPEC_01["SPEC-01<br/>Read..."]
    SPEC_04["SPEC-04<br/>Every new endpoint added..."]
    SPEC_01 --> SPEC_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Product specs](../in-depth/product-specs.md).

---

## Docs at a glance

**3 not built, 7 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 10 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Docs
    "Built, to review" : 7
    "Not built" : 3
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 3
    bar [1, 0, 0, 1, 0, 1, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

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

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DOC-06 Keep every page true to the code
      DOC-09 Tasks of an early phase that need a later one
      DOC-10 Bring services/telnyx/README.md up to date
```

Every task with its details and who has it: [Docs](../in-depth/docs.md).
