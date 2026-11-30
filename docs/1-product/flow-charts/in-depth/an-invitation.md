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
    K -->|"Into the management, giving<br/>system admin or an agency"| F{"Another founder<br/>to ask?"}
    F -->|"Yes"| W2["Waits for the other founder"]
    F -->|"No"| L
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

## Opening the link

```mermaid
flowchart TD
    A["Open the link"] --> B{"Email on the<br/>invitation?"}
    B -->|"Yes"| C{"Signed in with<br/>that address?"}
    C -->|"Yes"| OK["✅ Access given"]
    C -->|"No, signed out"| D["Sign in or sign up,<br/>the address filled in and locked"] --> OK
    C -->|"Someone else"| E["Nothing given:<br/>sign out and switch"]
    B -->|"No, an open link"| G{"First to use it?"}
    G -->|"No"| X["❌ Already used"]
    G -->|"Yes"| H["Claimed; a new account<br/>confirms its email first"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class X stop
    class E wait
    class B,C,G ask
```

## Rules

- Agency invitations last 7 days, or the 1 to 30 days the owner picks. Management ones last 7 days; an open link 24 hours until claimed.
- Only the hash of a link's key is kept. Withdrawing wipes the key and the link's name.
- Opening your own open link, or opening it as a founder or staff, never uses it.
- A named link does not prove the email: a new account confirms it first.
- Creating or withdrawing a management invitation needs a second step from the last 5 minutes.
- Access can end after 1 to 365 days, counted from accepting. Both people are emailed two days before; the server then takes it away.
- Everything is written in the access history, kept two years.
