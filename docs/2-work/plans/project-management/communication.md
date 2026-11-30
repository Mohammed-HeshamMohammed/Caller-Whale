# Communication

**Who hears what, how often and where.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    W["Work is built"] --> PR["A pull request<br/>with what changed"]
    PR --> CI{{"CI summary and<br/>review pass?"}}
    CI -->|"No: told on the<br/>pull request"| W
    CI -->|"Yes"| M["Merged<br/>to main"]
    M --> T["Task list and<br/>status report updated"]
    T --> O(("Mohammed"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class O hub
```

| What | Who | How often | Where |
| --- | --- | --- | --- |
| A pull request per change | The team | Every change | GitHub |
| Checks passed or failed | The team | Every pull request | CI summary on GitHub |
| Status report | Magdy, to Mohammed and Rana (buddies) | Every week | The status report page |
| Tasks taken, built, in review, done | The team | When a task moves | The task lists |
| Decisions | Mohammed with Rana (buddies), asking the team | When made | The decision list (D-numbers) in the people plan |
| Questions to the lawyer | Rana and the lawyer | In batches | Email |
| Outages | Everyone using it | When they happen | The public status page and the outage banner |
| What's new | Customers | Each release | What's new in the dashboard |
