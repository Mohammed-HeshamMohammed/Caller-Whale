# A day with Caller Whale

**One day on a calling team, person by person.** It shows Caller Whale as it is designed.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The day at a glance

```mermaid
flowchart TB
    T1["08.30 · Researcher<br/>brings a list in, checks the numbers"] --> T2["09.00 · Team lead<br/>shares the leads out"]
    T2 --> T3["09.15 · Caller<br/>starts the dialer"] --> T4["11.00 · Team lead<br/>listens in, scores a call"]
    T4 --> T5["14.00 · Caller<br/>books a meeting"] --> T6["15.30 · Closer<br/>accepts handoffs, moves a deal"]
    T6 --> T7["17.00 · Owner<br/>looks at the day"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T1,T2,T3,T4,T5,T6,T7 person
```

## How the work passes between them

```mermaid
flowchart LR
    R["Researcher<br/>a clean list"] -->|"leads in the pool"| M["Team lead<br/>shares them out"]
    M -->|"leads to call"| C["Caller<br/>calls and texts"]
    C -->|"an interested lead"| CL["Closer<br/>works the deal"]
    CL --> W["✅ Closed won"]
    O["Owner<br/>sets it all up"] -.-> M
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class R,M,C,CL,O person
```

## The caller

```mermaid
flowchart TB
    A["Sign in:<br/>'needs you today'"] --> S["Start the shift,<br/>voice check"]
    S --> B["Start the dialer<br/>on a list"]
    B --> C{"Who answers?"}
    C -->|"A machine"| D["Voicemail left for you"]
    C -->|"Nobody"| N["No answer, tried later"]
    C -->|"A person"| E["Talk, with the<br/>lead on screen"]
    E --> F["One click:<br/>result and next step"]
    F --> Q{"Interested?"}
    Q -->|"Yes"| G["Book a meeting<br/>or hand off"]
    Q -->|"No"| M{"More leads?"}
    D & N & G --> M
    M -->|"Yes"| B
    M -->|"No"| Z["The day's numbers in Team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Z good
    class C,Q,M ask
```

Between calls, texts from leads come in beside each lead. At the end of the day, **Team** shows their numbers.

## The researcher

```mermaid
flowchart LR
    A["A new<br/>county list"] --> B["Upload, say what<br/>each column is"]
    B --> C["Decide on<br/>possible repeats"]
    C --> D["Check the numbers,<br/>do-not-call blocked"]
    D --> E["Clean leads in the<br/>team's pool"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## The team lead

```mermaid
mindmap
  root((Team lead))
    Morning
      Overdue callbacks
      New leads to share out
    All day
      Who is on shift
      Who is calling
      Who is on a break or in a meeting
    Coaching
      Listen in
      Whisper a tip
      Score the call
    Monday
      The weekly report by email
```

## The closer

```mermaid
flowchart LR
    A["Today's<br/>meetings"] --> B["Accept<br/>handoffs"]
    B --> C["Call the lead"]
    C --> D["Move the deal<br/>a stage on"]
    D --> E["✅ Closed won:<br/>closer and caller<br/>both credited"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class E good
```

## The owner

```mermaid
mindmap
  root((Owner))
    Sets up the agency
      Hours, teams, numbers
      Two-step sign-in for everyone
    People
      Invites them
      Gives each a role
    Clients
      Decides what each one sees
      Decides who may export
    Watches
      Alerts
      Every team's numbers
```

## Two more people

```mermaid
flowchart TB
    subgraph S["Solo operator"]
        direction LR
        S1["List in"] --> S2["Check it"] --> S3["Call it"] --> S4["Close the deal"]
    end
    subgraph K["Client"]
        direction LR
        K1["Signs in"] --> K2["Sees only<br/>what is shared"] --> K3{"A list to<br/>approve?"}
        K3 -->|"Yes"| K4["Approves it, or<br/>asks for changes"]
        K3 -->|"No"| K5["Reads what<br/>was shared"]
    end
    S ~~~ K
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class K3 ask
```

A solo operator does every step alone, on a screen sized for one. A client is someone the agency calls for, like an investor.

---

More: [who it is for](who-it-is-for.md) · [how it works](how-it-works.md) · in depth: [a day with each role](../in-depth/roles.md)
