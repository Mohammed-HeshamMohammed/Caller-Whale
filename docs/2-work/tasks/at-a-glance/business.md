# Company and business at a glance

**16 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Company and business
    "Not built" : 16
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A', 'pie3': '#D97706', 'pie4': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 6
    "JooJoo" : 6
    "Magdy" : 3
    "Rana" : 1
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    JooJoo
      BIZ-08 Final prices per tier: what each tier holds and the margin on each feature
      BIZ-09 List of 30 real-estate agencies or wholesalers to approach first
      BIZ-10 Beta programme
      BIZ-11 Demo script and a demo agency with sample data
      BIZ-12 Support routine: where questions arrive, who answers, how fast
      BIZ-14 Social accounts and the brand's voice for posts
    Mohammed
      BIZ-02 Register the US company and get its EIN
      BIZ-03 Open the company's bank account
      BIZ-04 Find an accountant for US taxes and bookkeeping
      BIZ-05 Monthly budget
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      BIZ-06 Set the spending limit Magdy may approve without Mohammed
      BIZ-07 Paddle seller account live and Stripe account, in the company's name
    Magdy
      BIZ-13 Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask
      BIZ-15 Weekly meeting and status format between Mohammed and Magdy
      BIZ-16 Hiring: the profile of a Go developer to help with the backend
    Rana
      BIZ-01 Research how to register the company in the US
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
