# Project charter

**Why the project exists, what it delivers and how success is judged.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The goal

```mermaid
flowchart LR
    NOW["Today: lists, calls, texts<br/>and follow-ups in many tools"] --> CW(("🐋 Caller Whale"))
    CW --> GOAL["One place for calling teams,<br/>so a team gets the most done"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CW hub
    class GOAL good
```

## What is in and what is out

```mermaid
mindmap
  root((Scope))
    In
      The CRM: leads, lists, clients, deals
      Calls and texts through Telnyx
      Team chat and email
      The desktop app and skip tracing
      The website and the dashboard
      AI help and the AI connector
      Billing and monitoring
    Out of the first launch
      Group texts
      A second phone company
      Buying numbers by itself
      Phone apps
```

## Objectives

| # | Objective | Measured by |
| --- | --- | --- |
| 1 | A team can call and text its leads from one screen | A real call and text from the CRM (milestone M6) |
| 2 | Every server feature in the people plan is built and tested | All 54 steps built (M4) |
| 3 | The legal text is approved before anyone outside uses it | The lawyer's sign-off (M5) |
| 4 | A first agency uses it for real work | Three weeks of pilot with no blocking problem (M9) |
| 5 | It launches | Go / no-go says go (M10) |

## Success criteria

```mermaid
flowchart TB
    S1["Every check by hand passes"] --> OK(("Launch"))
    S2["No open high-severity<br/>security issue"] --> OK
    S3["Calls and texts follow the law<br/>by state: quiet hours, opt-out"] --> OK
    S4["Backups restore;<br/>monitoring alerts"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
```

## Who runs it

| Part | Who |
| --- | --- |
| Answers for the project, approves production, says go or no-go | Mohammed, founder and CEO |
| Co-leads it and directs the engineers | Ahmed |
| Runs engineering day to day, merges, the servers | Magdy, co-founder and COO |
| The team | Eight people: Mohammed, Ahmed, Magdy, Reem, Rana, JooJoo, Geeha and Joe. What each owns is on the [roles](roles.md) page |

## Constraints and assumptions

| Kind | What |
| --- | --- |
| Constraint | A small team: work ships in small steps, each behind its own switch |
| Constraint | One VPS with Coolify; each service in its own container |
| Constraint | Billing and monitoring wait until the repository moves (steps 48 to 54) are done |
| Constraint | Nobody outside uses it before the lawyer approves the text |
| Assumption | Telnyx accepts the carrier registration |
| Assumption | The desktop app's window allows the microphone for calls |

The plans behind this charter, as text, are in the PDFs *Caller Whale: plans, simply* (caller-whale-plans-simply.pdf) and *Caller Whale: plans in detail* (caller-whale-plans-in-detail.pdf).
