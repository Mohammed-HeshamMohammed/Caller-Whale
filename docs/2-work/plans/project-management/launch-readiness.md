# Launch readiness

**What must be true before launch. Go / no-go checks every line; one "no" means no launch.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    L1["Terms, privacy,<br/>DPA approved"] --> G{{"Go / no-go"}}
    L2["Rules by state<br/>in code"] --> G
    P1["Every CRM screen<br/>on the real server"] --> G
    P2["Real calls and<br/>texts work"] --> G
    P3["Billing charges<br/>the right plan"] --> G
    R1["Monitoring alerts<br/>reach someone"] --> G
    R2["A backup<br/>restores"] --> G
    R3["Rollback<br/>is ready"] --> G
    V1["Everything built<br/>is reviewed"] --> G
    S1["No open high-severity<br/>security issue"] --> G
    PP["The pilot<br/>is done"] --> G
    SU["Help and feedback<br/>are live"] --> G
    G -->|"every line is yes"| LA(("Launch"))
    G -->|"one no"| NO["Not yet: fix it<br/>and check again"] --> G
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G ask
    class LA good
    class NO wait
```

None of these is true yet.

## The checklist

| Area | Must be true | Proven by | Status |
| --- | --- | --- | --- |
| Legal | The lawyer approved terms, privacy and the DPA | The lawyer's sign-off | Not yet |
| Reviews | Everything in [to review](../../reviews/to-review.md) has been reviewed | The reviews | Not yet |
| Legal | Quiet hours, opt-out and do-not-call enforced by state | Tests and checks by hand | Built on the server, with rules by area code still empty; not reviewed or checked by hand |
| Phones | Carrier registration accepted | The Telnyx account | Not yet |
| Phones | A real call and a real text from the CRM | Real phone tests | Not yet |
| Product | Every CRM screen uses the real server | Checks by hand | Not yet |
| Product | Billing charges the right plan | A test agency's bill | Not yet |
| Security | No high-severity issue open | The security review | Not yet |
| Running | Monitoring alerts reach someone | A test alert | Not yet |
| Running | A backup restores | A restore drill | Not yet |
| Running | Rollback to the last release works | A rollback drill | Not yet |
| Pilot | A first agency used it for three weeks | The pilot's notes | Not yet |
| Support | Help pages and the feedback button live | Checks by hand | Not yet |
