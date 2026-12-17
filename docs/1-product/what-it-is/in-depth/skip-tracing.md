# Skip tracing

Checking the phone numbers a list already has, ranking them, and blocking the ones that must not be called.

**State:** in progress, not finished in the desktop app, through the Skip Tracing engine (`engines/skip-engine`, Python, shipped inside
the app). For people on the web page the same engine runs on the server (`services/skip-tracing`): it checks every lead of a list
already in the CRM, up to 500,000, and saves the verdicts onto the leads.

> **What it is not.** Caller Whale's skip tracing checks the numbers a list already has. It does not find new numbers for an
> owner. Finding new numbers is planned, and must not be advertised until it is built.

## In pictures

### The five steps

```mermaid
flowchart TB
    A["Step 1: Phone columns<br/>which columns hold phones"] --> B["Step 2: Call outcomes<br/>earlier results, any dialer"]
    B --> C["Step 3: Warning signs<br/>what counts against a number"]
    C --> D["Step 4: Results<br/>a verdict and a reason each"]
    D --> E["Step 5: Save a checked copy<br/>the original is never changed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### How one number is judged

```mermaid
flowchart TB
    N["A number on the list"] --> V{"A real number?"}
    V -->|"No"| W["❌ Wrong"]
    V -->|"Yes"| B{"Earlier calls?"}
    B -->|"Wrong number,<br/>disconnected"| W
    B -->|"Reached the person"| OK["✅ Corroborated"]
    B -->|"Both"| L["Suspicious"]
    B -->|"None, voicemail,<br/>no answer"| C{"Warning signs?"}
    C -->|"Yes"| L
    C -->|"No"| U["Unverified"]
    W & OK & L & U --> A{"On the registry or<br/>the agency's block list?"}
    A -->|"Yes"| X["❌ Blocked, always"]
    A -->|"No"| R["A verdict and a reason; each<br/>lead's best number marked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W,X stop
    class OK,R good
    class L wait
    class V,B,C,A ask
```

### How a call status is read

```mermaid
flowchart TB
    W["A dialer's words:<br/>LVM, NI, RCB, Disco"] --> A{"The agency decided<br/>this wording before?"}
    A -->|"Yes"| D["✅ That decision wins"]
    A -->|"No"| B{"Every word understood, and not<br/>DNC with another meaning?"}
    B -->|"Yes"| D2["✅ Settled"]
    B -->|"No"| C["A small model on the computer<br/>can only confirm or flag"]
    C --> P["A person decides"]
    P -->|"kept for next time"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D,D2 good
    class P wait
    class A,B ask
```

## What a person does

The Skip Tracing screen goes in five steps:

1. **Phone columns.** Say which columns hold phones (Caller Whale proposes them, with samples).
2. **Call outcomes.** Bring in the results of earlier calls, from Caller Whale or from another dialer's export (ReadyMode's call
   log is read as it comes). Caller Whale reads what each call status means.
3. **Warning signs.** Choose what should count against a number: old evidence, a number on many unrelated rows, a number in a
   block nobody uses.
4. **Results.** Every number gets a verdict and a reason, and the best number of each lead is marked. Repeated leads are shown.
5. **Save a checked copy.** A new copy of the list with the verdicts added. The original is never changed.

## What it checks

| Check | What it means |
| --- | --- |
| **Do-not-call** | The National Do Not Call Registry file (downloaded by the agency, loaded on the computer, or added to a check on the web page and deleted after it) and the agency's own block list. A number on either is always blocked. |
| **Earlier calls** | Wrong number, disconnected and do-not-call results count against a number. Voicemail and no answer only show activity; they prove nothing. |
| **Number blocks (NANPA)** | A number in a block that was never handed out is suspicious. |
| **Line type** | Mobile, landline or VoIP, from the list's headings, or from an optional paid Twilio lookup the agency sets up and pays for itself. |
| **Repeated leads** | Rows that are the same lead are grouped; one owner with several properties is not a repeat. |

## How call statuses are read

Dialers write results in their own words ("LVM", "NI", "RCB", "Disco"...). Caller Whale reads them in this order:

1. The agency's own earlier decisions for the same wording. These always win.
2. Rules for common dialer wording. A status is settled only when every word is understood.
3. A small model on the computer, which can only confirm or flag; it never guesses alone.

**Do-not-call is never dropped on a guess.** A status like "DNC: interested" always waits for a person.

## Diagram

[How a number is checked](../../flow-charts/in-depth/skip-tracing.md).
