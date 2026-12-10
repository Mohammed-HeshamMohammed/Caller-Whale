# Company and business at a glance

**16 not built, 0 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 16 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Company and business
    "Not built" : 16
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 8
    bar [5, 0, 6, 0, 3, 2, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A', 'pie3': '#D97706'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 7
    "JooJoo" : 6
    "Magdy" : 3
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      BIZ-01 Research how to register the company in the US
      BIZ-02 Register the US company and get its EIN
      BIZ-03 Open the company's bank account
      BIZ-04 Find an accountant for US taxes and bookkeeping
      BIZ-05 Monthly budget
      BIZ-06 Set the spending limit Magdy may approve without Mohammed
      BIZ-07 Paddle seller account live and Stripe account, in the company's name
    JooJoo
      BIZ-08 Final prices per tier: what each tier holds and the margin on each feature
      BIZ-09 List of 30 real-estate agencies or wholesalers to approach first
      BIZ-10 Beta programme
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    JooJoo
      BIZ-11 Demo script and a demo agency with sample data
      BIZ-12 Support routine: where questions arrive, who answers, how fast
      BIZ-14 Social accounts and the brand's voice for posts
    Magdy
      BIZ-13 Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask
      BIZ-15 Weekly meeting and status format between Mohammed and Magdy
      BIZ-16 Hiring: the profile of a Go developer to help with the backend
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_01["BIZ-01<br/>Research how to register..."]
    BIZ_02["BIZ-02<br/>Register the US company..."]
    BIZ_03["BIZ-03<br/>Open the company's bank..."]
    BIZ_04["BIZ-04<br/>Find an accountant for US..."]
    BIZ_07["BIZ-07<br/>Paddle seller account"]
    BIZ_01 --> BIZ_02
    BIZ_02 --> BIZ_03
    BIZ_02 --> BIZ_04
    BIZ_02 --> BIZ_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_03["BIZ-03<br/>Open the company's bank..."]
    BIZ_07["BIZ-07<br/>Paddle seller account"]
    BIZ_03 --> BIZ_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_05["BIZ-05<br/>Monthly budget"]
    BIZ_06["BIZ-06<br/>Set the spending limit..."]
    BIZ_08["BIZ-08<br/>Final prices per tier"]
    BIZ_10["BIZ-10<br/>Beta programme"]
    BIZ_05 --> BIZ_06
    BIZ_05 --> BIZ_08
    BIZ_08 --> BIZ_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Company and business](../in-depth/business.md).
