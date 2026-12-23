# Quality

**What "done" means for each piece of work, and the checks that prove it.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## When a piece of work is done

```mermaid
flowchart LR
    B["Built"] --> T{{"Its tests pass?"}}
    T -->|"No"| B
    T -->|"Yes"| CI{{"CI summary passes on<br/>the pull request?"}}
    CI -->|"No"| B
    CI -->|"Yes"| RV{{"Review: Ahmed checks Reem's<br/>and Nadra's work; Reem second on Go"}}
    RV -->|"changes asked"| B
    RV -->|"approved"| OW{{"Mohammed approves it<br/>for production?"}}
    OW -->|"No"| B
    OW -->|"Yes"| SW["On the servers,<br/>behind its own switch"]
    SW --> HC{{"Checked by hand?"}}
    HC -->|"Fails"| B
    HC -->|"Passes"| ON(("On for<br/>everyone"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class ON good
```

## The checks

| Check | What it proves | When |
| --- | --- | --- |
| Go tests against PostgreSQL | The server does what the step says | Every pull request |
| The pretend phone company | Calls and texts work without a real carrier | Every pull request |
| CI summary | Every check passed; nothing merges without it | Every pull request |
| Checks by hand | A person can do each step in the web app | Before the next step starts |
| Real phone tests | Real calls and texts through Telnyx | Calls once the Telnyx key is in; texts after carrier registration |
| Security review | No high-severity problem is open | Weeks 17 to 18 |
| Accessibility | WCAG 2.2 AA: keyboard, focus, both themes, 200% zoom | Web rebuild |
| Speed | Public pages: LCP 2.5 s or less, INP 200 ms or less, CLS 0.1 or less | Web rebuild |
| Backups | A backup restores | Before the pilot |
| The pilot | Real work for three weeks | Weeks 20 to 22 |
