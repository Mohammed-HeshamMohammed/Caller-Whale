# The path of a lead

From a list someone brings in, to a won or lost deal. The at-a-glance version is in
[how it works](../../what-it-is/at-a-glance/how-it-works.md); this one shows who does each step and where a lead can stop.

**State:** as designed. Calls and texts are tried with the simulator; see [where each part stands](../../what-it-is/in-depth/status.md).

## From a list to a caller

```mermaid
flowchart TD
    subgraph R["Researcher"]
        A["Upload a list"] --> B["Say what each column is"]
        B --> C{"A repeat?"}
        C -->|"Surely"| C1["Merged into one lead"]
        C -->|"Maybe"| C2["The person decides"]
        C -->|"Another team's lead"| C3["Waits for the owner or an admin"]
        C -->|"No"| C4["A new lead"]
        C1 & C2 & C4 --> D["Check the numbers<br/>(skip tracing, in the desktop app)"]
        C3 -->|"decided"| D
    end
    D --> CL{"A client who approves<br/>lists first?"}
    CL -->|"Yes"| AP["Waits: no calls or texts<br/>until the client approves"] --> E
    CL -->|"No"| E
    subgraph M["Team lead"]
        E["In the team's pool,<br/>unassigned"] --> F{"Share out,<br/>or let claim?"}
        F -->|"Share out"| G["The lead has an owner"]
        F -->|"A caller claims it,<br/>under their limit"| G
    end
    G --> H["To the caller"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C3,AP wait
    class C,CL,F ask
```

## From the caller to interested

```mermaid
flowchart TD
    H["Call or text"] --> I["The result, a note,<br/>and the next step"]
    I --> J{"Result"}
    J -->|"No answer, voicemail"| K0["Tried again later"] --> H
    J -->|"Call back"| K["A callback task<br/>with a date"] --> H
    J -->|"Wrong number,<br/>disconnected"| WN{"Another number<br/>on the lead?"}
    WN -->|"Yes"| H
    WN -->|"No"| NN["No number left to call"]
    J -->|"Not interested"| X["Lead closed"]
    J -->|"Do not call"| Y["❌ Number blocked for<br/>the whole agency"]
    J -->|"Interested"| L["Passed on"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class Y,NN stop
    class K,K0 wait
    class J,WN ask
```

## From interested to a deal

```mermaid
flowchart TD
    L{"Book or<br/>hand off?"} -->|"Book"| BK{"A closer with<br/>a free time?"}
    L -->|"Hand off"| HO{"Does the closer<br/>accept?"}
    BK -->|"Yes"| M["A meeting"] --> O["A deal in the pipeline"]
    BK -->|"No"| C["Back with the caller"]
    HO -->|"No"| C
    HO -->|"Yes"| O
    O --> P{"How does it end?"}
    P -->|"Won"| W["✅ Closer and caller credited,<br/>the lead closes"]
    P -->|"Lost, with a reason"| LO["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class LO stop
    class C wait
    class L,BK,HO,P ask
```

## Where a lead can stop early

| Where | Why | What happens |
| --- | --- | --- |
| Import | A row matches a lead another team holds | It waits; the owner or an admin decides. |
| Skip tracing | Every number is blocked or bad | The lead stays, with no number to call. |
| Before a call | The client has not approved the list yet | Nobody calls or texts it. |
| Before a text | No consent to text | Calls only. |
| On a call | "Do not call" | The number is blocked for every lead of the agency. |
