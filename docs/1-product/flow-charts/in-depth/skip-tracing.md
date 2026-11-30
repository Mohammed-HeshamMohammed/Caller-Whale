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
    N["A phone number<br/>from the list"] --> V["A real number?<br/>(format, area code)"]
    V -->|"No"| Bad["Invalid"]
    V -->|"Yes"| DNC["On a do-not-call list?<br/>(registry file, agency's blocks)"]
    DNC -->|"Yes"| Block["Blocked<br/>(never recommended)"]
    DNC -->|"No"| Hist["Earlier calls<br/>on this number?"]
    Hist -->|"Wrong number,<br/>disconnected"| Bad2["Bad"]
    Hist -->|"Reached the person"| Good["Good"]
    Hist -->|"None, voicemail,<br/>no answer"| Warn["Warning signs?<br/>(unused block, many names,<br/>old evidence)"]
    Warn -->|"Yes"| Sus["Suspicious,<br/>with the reason"]
    Warn -->|"No"| Ok["No recorded problem"]
    Good --> Rank["Rank the lead's numbers:<br/>quality, then mobile, landline, VoIP"]
    Ok --> Rank
    Sus --> Rank
    Rank --> Best["Best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Block,Bad2 stop
    class V,DNC,Hist,Warn ask
```

## Reading a call status

```mermaid
flowchart TD
    S["A call status from a dialer,<br/>e.g. 'LVM' or 'DNC: interested'"] --> D1["Decided before<br/>in this project?"]
    D1 -->|"Yes"| Use["Use that decision"]
    D1 -->|"No"| D2["Every word understood<br/>by the rules?"]
    D2 -->|"Yes, and it is<br/>not ambiguous DNC"| Settle["Settled"]
    D2 -->|"No, or DNC with<br/>another meaning"| Model["Local model may confirm<br/>or flag, never decide alone"]
    Model --> Ask["Waits for a person"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Ask wait
    class D1,D2 ask
```

Do-not-call is never dropped on a guess.
