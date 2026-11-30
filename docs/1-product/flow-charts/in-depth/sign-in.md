# Signing in

How a person signs in, with the second step, and how each server then knows who they are. The product side is in
[accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md).

**State:** in progress, not finished.

## What the person does

```mermaid
flowchart TD
    A["Open callerwhale.com,<br/>the web app or the desktop app"] --> S{"Already signed in<br/>on the website?"}
    S -->|"Yes"| AG["Known: on to<br/>their agencies"]
    S -->|"No"| B{"How?"}
    B -->|"Google or Apple"| D["Their page, in the<br/>person's own browser"]
    B -->|"Email and password"| P{"Password right?"}
    P -->|"No, under five tries<br/>in 15 minutes"| B
    P -->|"No, five tries"| W["Wait 15 minutes"]
    P -->|"Yes"| E{"A second step<br/>set up?"}
    D --> E
    E -->|"No"| AG
    E -->|"Yes"| F{"Right code, or a yes<br/>on another device?"}
    F -->|"Yes"| AG
    F -->|"No, five tries"| X["Start again"]
    F -->|"No, under five"| T["Try again"] --> F
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class AG good
    class W,X,T wait
    class S,B,P,E,F ask
```

The ways to give the second step: an authenticator code, a code by email or Telegram, approval on another device, or a recovery code.

## Into an agency

```mermaid
flowchart TD
    AG["Known"] --> N{"How many agencies?"}
    N -->|"None"| X["Told they are not invited"]
    N -->|"Several"| I["Pick one"] --> R
    N -->|"One"| R{"Does the role, or the owner,<br/>ask for a second step?"}
    R -->|"No"| J["✅ Into the CRM"]
    R -->|"Yes"| G{"Given in the<br/>last 7 days?"}
    G -->|"Yes"| J
    G -->|"No"| F2["Give it, or set one up"] --> J
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class J good
    class X stop
    class F2 wait
    class N,R,G ask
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
    alt Looks like a robot, or too many tries
        G-->>App: Refused
    else Let through
        G->>A: Sign in
        A->>F: Is the password right?
        alt No
            F-->>A: No
            A-->>App: Wrong, and counted toward the lock
        else Yes
            F-->>A: Yes
            opt A second step is set up
                A-->>App: Second step, please
                P->>App: Code
                App->>A: Code
            end
            A-->>App: Short-lived signed token and a refresh token
        end
    end
    App->>G: Any CRM request, with the token and the agency
    G->>G: Token signature good, not expired?
    G->>Core: The request
    Core->>Core: Check the token again, with auth's public keys
    Core->>Z: What may this person do in this agency?
    Z-->>Core: Their rights, or none
    Core-->>App: Only what they may see, or refused
```

## Rules

- Five wrong passwords for one email in 15 minutes locks it for a while. Five wrong codes end the try.
- Caller Whale keeps no passwords; Firebase does. Auth is the only part that talks to Firebase.
- Every server checks the token itself, with auth's public keys. Nobody asks auth on every request.
- Owners, admins, team leads and staff give their second step again every 7 days.
- Sessions last 30 days, 12 hours on a shared computer, and end early after the agency's idle limit (never during a call).
- Signing out of the website signs the CRM out at once.
