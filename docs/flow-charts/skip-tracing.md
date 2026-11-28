# How a number is checked

What skip tracing does with each phone number of a lead. The product side is in
[skip tracing](../product/in-detail/skip-tracing.md).

**State (2026-11-29):** works in the desktop app (`engines/skip-engine`).

## The five steps on screen

```mermaid
flowchart LR
    A["Step 1: Phone columns"] --> B["Step 2: Call outcomes"]
    B --> C["Step 3: Warning signs"]
    C --> D["Step 4: Results"]
    D --> E["Step 5: Save a checked copy"]
```

## One number

```mermaid
flowchart TD
    N["A phone number<br/>from the list"] --> V{"A real number?<br/>(format, area code)"}
    V -->|"No"| Bad["Invalid"]
    V -->|"Yes"| DNC{"On a do-not-call list?<br/>(registry file, agency's blocks)"}
    DNC -->|"Yes"| Block["Blocked<br/>(never recommended)"]
    DNC -->|"No"| Hist{"Earlier calls<br/>on this number?"}
    Hist -->|"Wrong number,<br/>disconnected"| Bad2["Bad"]
    Hist -->|"Reached the person"| Good["Good"]
    Hist -->|"None, voicemail,<br/>no answer"| Warn{"Warning signs?<br/>(unused block, many names,<br/>old evidence)"}
    Warn -->|"Yes"| Sus["Suspicious,<br/>with the reason"]
    Warn -->|"No"| Ok["No recorded problem"]
    Good --> Rank["Rank the lead's numbers:<br/>quality, then mobile, landline, VoIP"]
    Ok --> Rank
    Sus --> Rank
    Rank --> Best["Best number first"]
```

## Reading a call status

```mermaid
flowchart TD
    S["A call status from a dialer,<br/>e.g. 'LVM' or 'DNC: interested'"] --> D1{"Decided before<br/>in this project?"}
    D1 -->|"Yes"| Use["Use that decision"]
    D1 -->|"No"| D2{"Every word understood<br/>by the rules?"}
    D2 -->|"Yes, and it is<br/>not ambiguous DNC"| Settle["Settled"]
    D2 -->|"No, or DNC with<br/>another meaning"| Model["Local model may confirm<br/>or flag, never decide alone"]
    Model --> Ask["Waits for a person"]
```

Do-not-call is never dropped on a guess.
