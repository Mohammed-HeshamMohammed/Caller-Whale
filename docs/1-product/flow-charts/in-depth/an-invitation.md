# An invitation

From making the link to the access ending. The product side is in
[accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md#invitations).

**State:** built, needs work and review. The signed-in steps of the invitation page were not clicked through when it was built.

## Before the link works

```mermaid
flowchart TD
    A["An invitation is made"] --> K{"Which kind?"}
    K -->|"Into an agency,<br/>by a team lead"| S{"Does the owner want<br/>to approve these?"}
    S -->|"Yes"| W["Waits for the owner or an admin:<br/>not emailed, the link answers not found"]
    S -->|"No"| L["The link works"]
    K -->|"Into an agency,<br/>by the owner or an admin"| L
    K -->|"Into the management, giving<br/>system admin or an agency"| F{"Sent by the owner<br/>or cofounder?"}
    F -->|"No"| W2["Waits for the owner<br/>or cofounder"]
    F -->|"Yes"| L
    K -->|"Into the management,<br/>anything else"| L
    W -->|"Approved"| L
    W2 -->|"Approved"| L
    W -->|"Refused"| X["❌ Ended"]
    W2 -->|"Refused"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class L good
    class X stop
    class W,W2 wait
    class K,S,F ask
```

## Opening a link with an email

```mermaid
flowchart TD
    A["Open a link with<br/>an email on it"] --> V{"Waiting, and<br/>not ended or declined?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| C{"Signed in?"}
    C -->|"As someone else"| E["Nothing given:<br/>sign out first"]
    C -->|"No"| D["Sign in or sign up, the address<br/>filled in and locked"]
    C -->|"With that address"| OK["✅ Access given"]
    E -->|"signed out"| D
    D --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class E wait
    class V,C ask
```

## Opening an open link


```mermaid
flowchart TD
    A["Open a link<br/>without an email"] --> V{"Waiting, and<br/>not ended or used?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| O{"The sender, a founder or<br/>someone with a staff role?"}
    O -->|"Yes"| N["A message; the link<br/>stays open"]
    O -->|"No"| H["They sign in or sign up,<br/>and the link is theirs"]
    H --> M{"Email confirmed?"}
    M -->|"Yes"| OK["✅ Access given"]
    M -->|"No"| MW["Confirm it"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class N,MW wait
    class V,O,M ask
```

## When the access ends

```mermaid
flowchart TD
    A["Access given"] --> Z{"An end date?"}
    Z -->|"No"| K["Stays until someone removes it"]
    Z -->|"Yes"| E["Two days before: both are emailed"]
    E --> C{"The date changed?"}
    C -->|"Later, or no end"| Z
    C -->|"No"| T["On the day: the access is taken away,<br/>and it is in the access history"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T stop
    class E wait
    class Z,C ask
```

## Rules

- Agency invitations last 7 days, or the 1 to 30 days the owner picks. Management ones last 7 days; an open link 24 hours until claimed.
- Only the hash of a link's key is kept. Withdrawing wipes the key and the link's name.
- Opening your own open link, or opening it as a founder or staff, never uses it.
- A named link does not prove the email: a new account confirms it first.
- Creating or withdrawing a management invitation needs a second step from the last 5 minutes.
- Access can end after 1 to 365 days, counted from accepting. Both people are emailed two days before; the server then takes it away.
- Everything is written in the access history, kept two years.
