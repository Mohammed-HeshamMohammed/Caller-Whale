# The path of a lead

From a list someone brings in, to a won or lost deal. The simple version is in
[how it works](../product/simple/how-it-works.md); this one shows who does each step and where a lead can stop.

**State (2026-11-29):** as designed. Calls and texts are tried with the simulator; see [what works today](../product/detailed/status.md).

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
    D --> E
    G --> H
    L -->|"Book a meeting"| N
    L -->|"Hand off"| N
    J -->|"Not interested"| X["Lead closed"]
    J -->|"Do not call"| Y["Number blocked<br/>for the whole agency"]
    Y --> X
    P -->|"Won: caller and<br/>closer credited"| X
    P -->|"Lost"| X
```

## Where a lead can stop early

| Where | Why | What happens |
| --- | --- | --- |
| Import | A row matches a lead another team holds | It waits; the owner or an admin decides. |
| Skip tracing | Every number is blocked or bad | The lead stays, with no number to call. |
| Before a call | The client has not approved the list yet | Nobody calls or texts it. |
| Before a text | No consent to text | Calls only. |
| On a call | "Do not call" | The number is blocked for every lead of the agency. |
