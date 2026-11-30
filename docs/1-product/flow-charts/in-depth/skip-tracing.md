# How a number is checked

What skip tracing does with each phone number of a lead. The product side is in
[skip tracing](../../what-it-is/in-depth/skip-tracing.md).

**State:** in progress, not finished in the desktop app (`engines/skip-engine`).

## The five steps on screen

```mermaid
flowchart LR
    A["Step 1: Phone columns"] --> B["Step 2: Call outcomes"]
    B --> C["Step 3: Warning signs"]
    C --> D["Step 4: Results"]
    D --> E["Step 5: Save a checked copy"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## One number

```mermaid
flowchart TD
    N["A phone number<br/>from the list"] --> V{"A real number?"}
    V -->|"No"| Wr["Wrong"]
    V -->|"Yes"| H{"Earlier calls<br/>on this number?"}
    H -->|"Wrong number, wrong<br/>person, disconnected"| Wr
    H -->|"Reached the person"| Co["Corroborated"]
    H -->|"Both"| Su["Suspicious,<br/>with the reason"]
    H -->|"None, voicemail,<br/>no answer"| W{"Warning signs?<br/>(unused block, many names, ...)"}
    W -->|"Yes"| Su
    W -->|"No"| Un["Unverified:<br/>nothing against it"]
    Wr & Co & Su & Un --> D{"On a do-not-call list<br/>(registry file, agency's blocks)?"}
    D -->|"Yes"| B["❌ Blocked, whatever<br/>its quality"]
    D -->|"No, but wrong"| B2["❌ Not recommended"]
    D -->|"No"| R["Ranked: quality,<br/>then fewer warnings"]
    R --> Best["✅ The best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B,B2 stop
    class Best,Co good
    class Su wait
    class V,H,W,D ask
```

## Reading a call status

```mermaid
flowchart TD
    S["A call status from a dialer,<br/>e.g. 'LVM' or 'DNC: interested'"] --> D1{"Decided before<br/>in this project?"}
    D1 -->|"Yes"| Use["✅ Use that decision"]
    D1 -->|"No"| D2{"Every word understood, and<br/>not do-not-call with another meaning?"}
    D2 -->|"Yes"| Settle["✅ Settled"]
    D2 -->|"No"| Model["A local model confirms or flags;<br/>it never decides alone"]
    Model --> Ask["A person decides"]
    Ask -->|"kept for next time"| Use
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Use,Settle good
    class Ask wait
    class D1,D2 ask
```

Do-not-call is never dropped on a guess.
