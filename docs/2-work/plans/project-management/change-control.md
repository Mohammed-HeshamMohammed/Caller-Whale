# Changes

**How a change to the plan is asked for, decided and recorded.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    R["A change is asked for"] --> I["Its effect written down:<br/>weeks, cost, risk"]
    I --> D{{"Mohammed decides"}}
    D -->|"yes"| DN["A D-number in<br/>the decision list"]
    D -->|"no"| X["Recorded as<br/>not taken"]
    DN --> P["The plan, time plan<br/>and tasks updated"]
    P --> PR["Pull request,<br/>CI summary, merge"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D ask
    class DN,P,PR good
    class X stop
```

| Kind of change | Who decides |
| --- | --- |
| A task's wording or order inside a workstream | Magdy, told in the pull request |
| A milestone moves | Mohammed |
| Something comes into or leaves the scope | Mohammed |
| Anything on the critical path | Mohammed |
| Anything about the law | Mohammed, after Rana and the lawyer |
