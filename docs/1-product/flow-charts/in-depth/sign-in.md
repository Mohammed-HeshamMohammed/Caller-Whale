# Signing in

How a person signs in, with the second step, and how each server then knows who they are. The product side is in
[accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md).

**State:** in progress, not finished.

## What the person does

```mermaid
flowchart TD
    A["Open callerwhale.com,<br/>the web app or the desktop app"] --> B{"How?"}
    B -->|"Email and password"| C["Enter them"]
    B -->|"Google"| D["Google's page<br/>(in the person's own browser)"]
    C --> E["Second step<br/>needed?"]
    D --> E
    E -->|"No"| G["Signed in"]
    E -->|"Yes"| F["Authenticator code, email or Telegram code,<br/>approval on another device, or a recovery code"]
    F --> G
    G --> H["More than one agency?"]
    H -->|"Yes"| I["Pick one"]
    H -->|"No"| J["Into the CRM"]
    I --> J
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B,E,H ask
```

## Behind the screen

```mermaid
sequenceDiagram
    actor P as Person
    participant App as App or website
    participant G as Gateway
    participant A as auth
    participant F as Firebase<br/>(holds passwords)
    participant Core as crm-core
    participant Z as authz

    P->>App: Email and password
    App->>G: Sign in
    G->>G: Robot check, rate limit
    G->>A: Sign in
    A->>F: Is the password right?
    F-->>A: Yes
    A-->>App: Second step, please
    P->>App: Code
    App->>A: Code
    A-->>App: Short-lived signed token + refresh token
    App->>G: Any CRM request, with the token and the agency
    G->>G: Token signature good, not expired?
    G->>Core: The request
    Core->>Core: Check the token again, with auth's public keys
    Core->>Z: What may this person do in this agency?
    Z-->>Core: Their rights
    Core-->>App: Only what they may see
```

## Rules

- Five wrong passwords for one email in 15 minutes locks it for a while. Five wrong codes end the try.
- Caller Whale keeps no passwords; Firebase does. Auth is the only part that talks to Firebase.
- Every server checks the token itself, with auth's public keys. Nobody asks auth on every request.
- Owners, admins, team leads and staff give their second step again every 7 days.
- Sessions last 30 days, 12 hours on a shared computer, and end early after the agency's idle limit (never during a call).
- Signing out of the website signs the CRM out at once.
