# The path of a lead

From a list someone brings in, to a won or lost deal. The at-a-glance version is in
[how it works](../../what-it-is/at-a-glance/how-it-works.md); this one shows who does each step and where a lead can stop.

**State:** as designed. Calls and texts are tried with the simulator; see [where each part stands](../../what-it-is/in-depth/status.md).

## From a list to a caller

```mermaid
flowchart TD
    subgraph R["Researcher"]
        A["Upload a list"] --> B["Say what each column is"]
        B --> C["Decide on possible repeats"]
        C --> D["Check the numbers<br/>(skip tracing)"]
    end
    subgraph M["Team lead"]
        E["Lead in the team's pool,<br/>unassigned"] --> F{"Share out<br/>or let claim?"}
        F -->|"Share out"| G["Lead has an owner"]
        F -->|"Caller claims it"| G
    end
    D --> E
    G --> H["To the caller"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F ask
```

## From the caller to a deal

```mermaid
flowchart TD
    subgraph C1["Caller"]
        H["Call or text"] --> I["Pick the result,<br/>write a note,<br/>set the next step"]
        I --> J{"Result"}
        J -->|"No answer, voicemail,<br/>call back"| K["Callback task<br/>with a date"]
        K --> H
        J -->|"Interested"| L{"Book or<br/>hand off?"}
    end
    subgraph CL["Closer"]
        N["Accept the handoff, or<br/>take the booked meeting"] --> O["Deal in the pipeline"]
        O --> P{"Closed"}
    end
    L -->|"Book a meeting"| N
    L -->|"Hand off"| N
    J -->|"Not interested"| X["Lead closed"]
    J -->|"Do not call"| Y["Number blocked<br/>for the whole agency"]
    Y --> X
    P -->|"Won: caller and<br/>closer credited"| X
    P -->|"Lost"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Y stop
    class J,L,P ask
```

## Where a lead can stop early

| Where | Why | What happens |
| --- | --- | --- |
| Import | A row matches a lead another team holds | It waits; the owner or an admin decides. |
| Skip tracing | Every number is blocked or bad | The lead stays, with no number to call. |
| Before a call | The client has not approved the list yet | Nobody calls or texts it. |
| Before a text | No consent to text | Calls only. |
| On a call | "Do not call" | The number is blocked for every lead of the agency. |
