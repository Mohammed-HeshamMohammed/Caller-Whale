# Caller Whale: flow charts in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [flow-charts-in-depth.pdf](../../../pdf-library/flow-charts/in-depth/flow-charts-in-depth.pdf).

## Contents

- [The path of a lead](#the-path-of-a-lead)
- [A list import](#a-list-import)
- [How a number is checked](#how-a-number-is-checked)
- [A call](#a-call)
- [A lead calls back](#a-lead-calls-back)
- [A text](#a-text)
- [A text thread](#a-text-thread)
- [Stopping texts and calls](#stopping-texts-and-calls)
- [Getting ready to call and text](#getting-ready-to-call-and-text)
- [Budgets for calls and texts](#budgets-for-calls-and-texts)
- [A handoff, and booking a meeting](#a-handoff-and-booking-a-meeting)
- [A deal](#a-deal)
- [An email with a lead](#an-email-with-a-lead)
- [A team chat message](#a-team-chat-message)
- [An invitation](#an-invitation)
- [Signing in](#signing-in)
- [An export](#an-export)
- [Getting things back](#getting-things-back)
- [A person's data request](#a-persons-data-request)
- [Leads from outside](#leads-from-outside)
- [AI on a call and after](#ai-on-a-call-and-after)
- [Merging, archiving and deleting a lead](#merging-archiving-and-deleting-a-lead)
- [A lead on the map](#a-lead-on-the-map)
- [A client approves a list](#a-client-approves-a-list)
- [The system map](#the-system-map)

---

## The path of a lead

From a list someone brings in, to a won or lost deal. The at-a-glance version is in
[how it works](../../what-it-is/at-a-glance/how-it-works.md); this one shows who does each step and where a lead can stop.

**State:** as designed. Calls and texts are tried with the simulator; see [where each part stands](../../what-it-is/in-depth/status.md).

### From a list to a caller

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

### From the caller to a deal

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

### Where a lead can stop early

| Where | Why | What happens |
| --- | --- | --- |
| Import | A row matches a lead another team holds | It waits; the owner or an admin decides. |
| Skip tracing | Every number is blocked or bad | The lead stays, with no number to call. |
| Before a call | The client has not approved the list yet | Nobody calls or texts it. |
| Before a text | No consent to text | Calls only. |
| On a call | "Do not call" | The number is blocked for every lead of the agency. |

---

## A list import

What happens between "upload" and "the leads are ready", and which part of Caller Whale does each step. The product side is in
[lists and importing](../../what-it-is/in-depth/lists-and-importing.md).

**State:** in progress, not finished.

### What the person sees

```mermaid
flowchart LR
    A["Pick a file"] --> B["Uploading<br/>(in pieces)"]
    B --> C["Say what each<br/>column is"]
    C --> D["Loading<br/>and tidying"]
    D --> E["Decide on<br/>possible repeats"]
    E --> F["Leads ready<br/>in the team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F good
```

### Behind the screen

```mermaid
sequenceDiagram
    actor P as Person
    participant App as CRM app
    participant G as Gateway
    participant Up as importing-lists<br/>(upload)
    participant W as importing-worker
    participant Core as crm-core
    participant DB as CRM database

    P->>App: Pick a file
    App->>G: Start upload
    G->>Up: Start upload
    Up->>Core: May this person import here?
    Core-->>Up: Yes
    loop Every 1 MB piece
        App->>Up: Piece, with its checksum
        Up-->>App: Kept
    end
    App->>Up: Done
    Up->>DB: Queue the import
    W->>DB: Take the next import
    W->>Up: Fetch the pieces
    W->>W: Read once: headings, samples
    W->>DB: Ask about the columns
    App->>P: What is each column?
    P->>App: Answers
    App->>Core: Save the answers
    W->>W: Read again, tidy phones,<br/>best number first
    W->>DB: Store kept columns only,<br/>find repeats
    App->>P: These might be repeats
    P->>App: Decisions
    App->>Core: Merge into leads
    Core->>DB: New leads, unassigned in the team
    Core-->>App: Live update: leads ready
```

### Rules on the way

- A piece is checked against its size and checksum; a restart carries on with the pieces already there.
- Columns that were not kept are never stored.
- The original file is kept 30 days, then deleted. Cancelled and failed imports are deleted at once.
- A row matching another team's lead waits for the owner or an admin.
- Within 24 hours, an import nobody has worked can be removed in one go.

---

## How a number is checked

What skip tracing does with each phone number of a lead. The product side is in
[skip tracing](../../what-it-is/in-depth/skip-tracing.md).

**State:** in progress, not finished in the desktop app (`engines/skip-engine`).

### The five steps on screen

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

### One number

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

### Reading a call status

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

---

## A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

### The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["May this person<br/>call this lead?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| C["Number blocked<br/>(do-not-call)?"]
    C -->|"Yes"| X
    C -->|"No"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time),<br/>and the area code's rules?"]
    E -->|"No"| X
    E -->|"Yes"| K["Calls stopped or capped<br/>for this agency?"]
    K -->|"Yes"| X
    K -->|"No"| F["List waiting for<br/>client approval?"]
    F -->|"Yes"| X
    F -->|"No"| G["Minutes left<br/>in the budget?"]
    G -->|"No"| X
    G -->|"Yes"| H["Dial the CRM's own<br/>copy of the number"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class B,C,D,E,F,G,K ask
    class A person
```

### The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer<br/>(services/telnyx)
    participant Core as crm-core
    participant T as Telnyx<br/>(or the simulator)
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: Yes, the number, the rules
    D->>T: Dial, detect machines
    T->>L: Rings
    alt A person answers
        T-->>D: Answered (signed message)
        D->>T: Join the caller's browser phone
        D->>T: Record, if the agency asked
        C->>L: Talk
        C->>App: Wrap-up: result, note, next step
        App->>D: Result
    else A machine answers
        T-->>D: Machine
        D->>T: Leave the voicemail drop, hang up
    else No answer, busy, not in service
        T-->>D: What happened
    end
    T-->>D: Hung up
    D->>D: Wait a few seconds for late messages,<br/>decide the result
    D->>Core: Log the call (once, however often sent)
    Core->>Core: Stage, callback task,<br/>do-not-call, team numbers
    Core-->>App: Live update on the lead
```

### Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |

---

## A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### Who it rings

```mermaid
flowchart TB
    L["A lead calls an agency number"] --> A{"Their own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team free?"}
    B -->|"Yes"| R2["Rings the team's<br/>free agents"]
    B -->|"No"| C{"A team lead free?"}
    C -->|"Yes"| R3["Rings the team leads"]
    C -->|"No"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B,C ask
```

### Behind the screen

```mermaid
sequenceDiagram
    actor L as Lead
    participant T as Telnyx or the simulator
    participant D as dialer-sms
    participant Core as crm-core
    actor A as Agent
    L->>T: Calls the agency's number
    T->>D: Incoming call, signed message
    D->>Core: Who works this lead, who is free?
    Core-->>D: The agent, the team, the team leads
    D->>T: Ring the first one free
    T->>A: Rings
    A->>L: Talk
    D->>Core: Log the call as Reached
```

A lead's number is matched to the lead, so the call opens on the right page.

---

## A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### Sending

```mermaid
flowchart TD
    A["Caller writes a text<br/>(or picks a template)"] --> B["Is this person the<br/>thread's sender?"]
    B -->|"No"| X["Refused: ask to take over"]
    B -->|"Yes"| C["Number blocked<br/>for texts?"]
    C -->|"Yes"| X2["Refused"]
    C -->|"No"| D["Consent to text?<br/>(lead texted first, consent on a<br/>call or form, or for the list)"]
    D -->|"No"| X3["Refused: record consent first"]
    D -->|"Yes"| E["Campaign approved,<br/>standing not suspended?"]
    E -->|"No"| X4["Refused"]
    E -->|"Yes"| F["Inside contact hours?"]
    F -->|"No"| Q["Scheduled for the morning"]
    F -->|"Yes"| G["Sent through Telnyx"]
    G --> H["Queued → sent → delivered<br/>(or failed)"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class H good
    class X,X2,X3,X4 stop
    class B,C,D,E,F ask
    class A person
```

### A reply comes in

```mermaid
flowchart TD
    R["Lead replies"] --> S{"What does it say?"}
    S -->|"Only an opt-out:<br/>STOP, leave me alone"| B1["Blocked at once<br/>(texts, calls or both)"]
    S -->|"'Stop' inside a sentence"| B2["Held: nothing is sent<br/>until a person decides"]
    S -->|"START"| B3["Lifts the block<br/>the reply made"]
    S -->|"Anything else"| T["In the lead's thread"]
    T --> W["Answered within<br/>15 minutes?"]
    W -->|"Yes"| Done["Done"]
    W -->|"No"| N["Team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B1 stop
    class S,W ask
    class N person
```

### Who sends in a thread

One person sends in each lead's thread: the lead's caller. A team lead, deputy, admin or the owner can take it over, hand it back,
or be asked to hand it back. Internal notes in the thread are never sent to the lead.

---

## A text thread

Who sends a lead's texts, who may take the thread over, and what happens to a reply nobody answers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### One thread, one sender

```mermaid
flowchart TB
    T["A lead's texts:<br/>one thread"] --> S["The sender: the lead's agent"]
    S -->|"someone above takes it over"| O["Owner or admin, a lead of the team,<br/>its deputy, by rank"]
    O -->|"hand back"| S
    S -->|"ask back"| O
    T --> N["Internal notes,<br/>never sent to the lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O person
```

### A reply nobody answers

```mermaid
flowchart LR
    R["The lead replies"] --> W{"Answered within the<br/>agency's wait? 15 minutes<br/>by default"}
    W -->|"Yes"| OK["✅ Nothing to do"]
    W -->|"No"| A["The team's leads and deputies<br/>are told, or the owner<br/>when the team has none"]
    H["Outside working hours"] -.->|"the wait stops"| W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W ask
```

### Scheduled and bulk texts

```mermaid
flowchart LR
    S["A text with a send time"] --> H{"Inside 8:00 to 21:00,<br/>the lead's time?"}
    H -->|"Yes"| G["Sent"]
    H -->|"No"| Q["Waits for the hours"]
    S --> B{"Number blocked<br/>meanwhile?"}
    B -->|"Yes"| X["❌ Cancelled"]
    BU["One text to many leads:<br/>owner, admins, team leads"] --> L["One text per lead, plus the list<br/>of leads that cannot be texted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class Q wait
    class H,B ask
```

---

## Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### A reply that says stop

```mermaid
flowchart TB
    R["A reply from a lead"] --> Q{"Is it only an opt-out?"}
    Q -->|"stop texting me"| T["❌ Texts blocked at once"]
    Q -->|"stop calling me"| C["❌ Calls blocked:<br/>the agency's block list"]
    Q -->|"STOP or leave me alone"| B["❌ Both blocked"]
    Q -->|"stop inside a sentence"| W["Waiting: nothing is sent until<br/>the thread's sender decides"]
    S["START"] -->|"lifts what a reply made"| T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T,C,B stop
    class W wait
    class Q ask
```

The carrier sends the STOP confirmation on registered numbers.

### On a call

```mermaid
flowchart LR
    L["The lead says<br/>don't call me"] --> C["Captions spot an opt-out"]
    C --> P["The wrap-up pre-selects<br/>Do not call"]
    P --> A["The agent confirms"]
    A --> X["❌ Number blocked for the agency,<br/>or for anyone when the lead said so"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

### Texting standing, over 30 days

```mermaid
flowchart LR
    O["Opt-outs and complaints<br/>counted over 30 days"] --> W["Warned"] --> L["Limited"] --> S["❌ Suspended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S stop
    class W,L wait
```

The standing is checked every 10 minutes.

---

## Getting ready to call and text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it calls or texts. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits the business
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> [*]
```

### What it allows

```mermaid
flowchart LR
    B["Brand verified"] --> C["The agency may call"]
    P["Campaign provisioned"] --> T["The agency may text;<br/>its numbers are put on the campaign"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.

---

## Budgets for calls and texts

How a call or a text is checked against the month's budgets before it goes, and charged after. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built, needs work and review. Billing is built and parked, so budgets are not switched on yet.

### Checked before, charged after

```mermaid
sequenceDiagram
    actor P as Person
    participant D as dialer-sms
    participant B as billing
    P->>D: Call or text a lead
    D->>B: Check only: minutes or a text for the team, the person, the client
    alt Room left
        B-->>D: Yes
        D->>D: The call or text goes
        D->>B: Charge it once, a call's talk time rounded up to the minute
    else A budget is used up
        B-->>D: Budget reached
        D-->>P: Ask for more
    end
```

### Who sets them

```mermaid
flowchart LR
    O["Owner and admins"] --> S["Budgets per team,<br/>person or client"]
    TL["A team lead"] --> S2["Budgets for<br/>their people"]
    U["Used up"] --> R["A request to raise it"] --> S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```

---

## A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: Caller asks to hand the lead on
    Requested --> Accepted: The other person accepts
    Requested --> Declined: The other person declines
    Requested --> Cancelled: The caller cancels
    Accepted --> [*]: Lead now belongs to them
    Declined --> [*]: Lead stays with the caller
    Cancelled --> [*]: Lead stays with the caller
```

A handoff stays inside the lead's team.

### Booking a meeting

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant Core as crm-core
    participant Cal as Google Calendar<br/>(if connected)
    actor Cl as Closer

    C->>App: Book a meeting for this lead
    App->>Core: Free times of the team's closers
    Core->>Cal: When is each closer busy?
    Cal-->>Core: Busy times (nothing else)
    Core-->>App: Free slots, inside each closer's hours
    C->>App: Pick a slot
    App->>Core: Book it
    Core->>Core: Appointment task on the closer's list
    Core->>Cal: Event in the closer's "Caller Whale" calendar<br/>(time and a link, never the lead's name)
    Core-->>Cl: New appointment
```

### Then the deal

```mermaid
flowchart LR
    A["Qualified"] --> B["Appointment"] --> C["Offer preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> W["Closed won"]
    A & B & C & D & E & F --> L["Closed lost"]
    W --> K["Closer and booking caller credited;<br/>lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class L stop
    class K person
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.

---

## A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### The stages

```mermaid
stateDiagram-v2
    state "Offer preparation" as OfferPrep
    state "Offer sent" as OfferSent
    state "Under contract" as Contract
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Qualified
    Qualified --> Appointment
    Appointment --> OfferPrep
    OfferPrep --> OfferSent
    OfferSent --> Negotiation
    Negotiation --> Contract
    Contract --> Won
    Qualified --> Lost
    Appointment --> Lost
    OfferSent --> Lost
    Negotiation --> Lost
    Contract --> Lost
    Won --> [*]
    Lost --> [*]
```

These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

### When it is won

```mermaid
flowchart LR
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    W --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class K ask
```

Caller Whale counts commissions; it never pays anyone.

---

## An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

### Setting up the domain

```mermaid
flowchart LR
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Checked?"}
    C -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    C -->|"Not yet"| W["Waits"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class C ask
    class O person
```

### Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    Core->>S: Plain text, signed, postal address, unsubscribe link
    S->>L: The email
    L->>S: A reply
    S->>Core: The reply
    Core->>Core: On the lead, without the quoted email
    Note over Core: Nobody answers in 15 minutes, a task for the team lead
```

Clicks are counted. Opens are never tracked. An unsubscribe blocks the address for the whole agency.

---

## A team chat message

How a message in the Inbox reaches the rest of the team. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** in progress, not finished.

### A message, live

```mermaid
sequenceDiagram
    actor A as Sender
    participant App as CRM app
    participant M as messaging
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>M: Store it
    M->>L: Publish to the chat
    L-->>B: The message, at once
```

### If the live link drops

```mermaid
flowchart LR
    D["Live link drops"] --> P["The Inbox asks the messaging<br/>service every few seconds"]
    P --> OK["A missed message<br/>is only a short delay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

---

## An invitation

From making the link to the access ending. The product side is in
[accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md#invitations).

**State:** built, needs work and review. The signed-in steps of the invitation page were not clicked through when it was built.

### Before the link works

```mermaid
flowchart TD
    A["An invitation is made"] --> K{"Which kind?"}
    K -->|"Into an agency,<br/>by a team lead"| S{"Does the owner want<br/>to approve these?"}
    S -->|"Yes"| W["Waits for the owner or an admin:<br/>not emailed, the link answers not found"]
    S -->|"No"| L["The link works"]
    K -->|"Into an agency,<br/>by the owner or an admin"| L
    K -->|"Into the management, giving<br/>system admin or an agency"| F{"Another founder<br/>to ask?"}
    F -->|"Yes"| W2["Waits for the other founder"]
    F -->|"No"| L
    K -->|"Into the management,<br/>anything else"| L
    W -->|"Approved"| L
    W2 -->|"Approved"| L
    W -->|"Refused"| X["❌ Ended"]
    W2 -->|"Refused"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class L good
    class X stop
    class W,W2 wait
    class K,S,F ask
```

### Opening the link

```mermaid
flowchart TD
    A["Open the link"] --> B{"Email on the<br/>invitation?"}
    B -->|"Yes"| C{"Signed in with<br/>that address?"}
    C -->|"Yes"| OK["✅ Access given"]
    C -->|"No, signed out"| D["Sign in or sign up,<br/>the address filled in and locked"] --> OK
    C -->|"Someone else"| E["Nothing given:<br/>sign out and switch"]
    B -->|"No, an open link"| G{"First to use it?"}
    G -->|"No"| X["❌ Already used"]
    G -->|"Yes"| H["Claimed; a new account<br/>confirms its email first"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class X stop
    class E wait
    class B,C,G ask
```

### Rules

- Agency invitations last 7 days, or the 1 to 30 days the owner picks. Management ones last 7 days; an open link 24 hours until claimed.
- Only the hash of a link's key is kept. Withdrawing wipes the key and the link's name.
- Opening your own open link, or opening it as a founder or staff, never uses it.
- A named link does not prove the email: a new account confirms it first.
- Creating or withdrawing a management invitation needs a second step from the last 5 minutes.
- Access can end after 1 to 365 days, counted from accepting. Both people are emailed two days before; the server then takes it away.
- Everything is written in the access history, kept two years.

---

## Signing in

How a person signs in, with the second step, and how each server then knows who they are. The product side is in
[accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md).

**State:** in progress, not finished.

### What the person does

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

### Behind the screen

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

### Rules

- Five wrong passwords for one email in 15 minutes locks it for a while. Five wrong codes end the try.
- Caller Whale keeps no passwords; Firebase does. Auth is the only part that talks to Firebase.
- Every server checks the token itself, with auth's public keys. Nobody asks auth on every request.
- Owners, admins, team leads and staff give their second step again every 7 days.
- Sessions last 30 days, 12 hours on a shared computer, and end early after the agency's idle limit (never during a call).
- Signing out of the website signs the CRM out at once.

---

## An export

Who may take leads out of Caller Whale, and what happens when they do. The product side is in [exports, backup and restore](../../what-it-is/in-depth/exports-backup-restore.md).

**State:** leads as CSV in progress. Call lists, mail lists and PDF reports are a scaffold.

### Who may export leads

```mermaid
flowchart TB
    E["Export leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows<br/>team leads?"}
    T -->|"Yes"| A2["✅ Their own team"]
    T -->|"No"| X["❌ Refused"]
    Q -->|"Caller"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,A2 good
    class X stop
    class Q,T ask
```

### Making the file

```mermaid
flowchart LR
    S["The leads chosen"] --> F["Cells that look like formulas<br/>written as plain text"]
    F --> W["The CSV file"]
    W --> R["Recorded: who,<br/>when, which leads"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

An export cannot run anything when it is opened.

---

## Getting things back

Undoing mistakes, from one merge to a whole agency. The product side is in [exports, backup and restore](../../what-it-is/in-depth/exports-backup-restore.md).

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and point-in-time restore are a scaffold.

### What can be undone, and for how long

```mermaid
flowchart LR
    M["A merge of two leads"] -->|"within 7 days"| U["Undone"]
    I["A fresh import<br/>nobody has worked"] -->|"within 24 hours"| U
    A["An archived lead"] -->|"any time, one action"| U
    D["A deleted list"] -.->|"recycle bin, 30 days:<br/>scaffold"| U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Restoring one agency

```mermaid
flowchart TB
    S["Caller Whale's staff,<br/>with their second step"] --> C["The agency's owner confirms,<br/>with their second step"]
    C --> R["The agency is restored<br/>from a server backup"]
    R --> X["People deleted on request<br/>are deleted again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S person
```

Server backups of every database are kept off the server; see operations.

---

## A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### The request

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner or an admin finds every<br/>record with their phone or email"]
    F --> W{"What did they ask?"}
    W -->|"What do you hold?"| E["Export it as one file"]
    W -->|"Delete me"| D["Delete all of it"]
    D --> B["❌ Their number stays blocked,<br/>so they are not called again"]
    D --> K["Stays deleted after any restore"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
    class W ask
```

---

## Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### Ways in and out

```mermaid
flowchart LR
    F["A form on the<br/>agency's website"] -->|"with the consent<br/>wording ticked"| L["Leads"]
    K["A key for another tool"] -->|"add and read<br/>leads and deals"| L
    L -->|"booked, won"| E["Events out to<br/>another system"]
    K -.-x X["❌ A key never calls,<br/>texts or spends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

### Sending a lead to another agency

```mermaid
flowchart TB
    A["The person agrees"] --> S["The lead is referred to another<br/>Caller Whale agency"]
    S --> W["Only name, phone, email, address<br/>and a note go, with any block"]
    W --> Q{"The other agency"}
    Q -->|"accepts"| OK["✅ A lead there"]
    Q -->|"declines"| NO["Stays here"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class Q ask
```

---

## AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](../../what-it-is/in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

### On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"Yes"| T["The lead's side written out"]
    T --> S["Word rules spot signals: a callback asked,<br/>agreeing to meet, an opt-out, price asked"]
    S --> W["The wrap-up's result<br/>is pre-selected"]
    W --> A["The agent confirms<br/>or dismisses"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Q ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

### Who switches suggestions on

```mermaid
flowchart LR
    O["The owner turns them on"] --> TL["A team lead may turn<br/>them off for the team"]
    TL --> P["A person may hide them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```

### What the AI is sent

```mermaid
flowchart LR
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> AI["The AI"]
    AI --> D["A draft or a summary"]
    D --> P["The person reads,<br/>changes and sends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### AI assistants (MCP)

```mermaid
flowchart LR
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks which tools<br/>it may use"]
    T --> M["mcp.callerwhale.com"]
    M -.-x X["❌ Nothing it does can call,<br/>text or spend"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

---

## Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### A merge

```mermaid
flowchart LR
    A["Two copies of<br/>the same person"] --> M["Merged: notes, calls, tasks,<br/>deals and tags move to one"]
    M -->|"within 7 days"| U["Undone"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Archive or delete

```mermaid
flowchart TB
    L["A lead"] --> Q{"Who?"}
    Q -->|"A caller"| A["Archived:<br/>comes back with one action"]
    Q -->|"Owner or admin"| D["Deleted for good"]
    K["The owner's keeping time"] --> R["Unworked leads that are due<br/>are shown: the owner removes them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Q ask
```

Nothing is deleted by itself.

---

## A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](../../what-it-is/in-depth/leads-map.md).

**State:** in progress, not finished. The server's exact locations and "leads near here" are a scaffold.

### Placing a lead

```mermaid
flowchart LR
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["Exact"]
    A -->|"No"| B{"Address looked up,<br/>once, when asked?"}
    B -->|"Yes"| P
    B -->|"Not yet"| Z["ZIP code centre,<br/>marked approximate"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B ask
```

### Using the map

```mermaid
flowchart LR
    O["Open the map"] --> V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    V -->|"pick a pin"| C["The lead's card:<br/>owner, address, stage"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

---

## A client approves a list

When a client wants to see a list before anyone calls it. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### Before anyone calls

```mermaid
flowchart TB
    L["A list for a client who<br/>approves lists first"] --> W["Waiting for the client:<br/>no calls, no texts"]
    W --> Q{"The client"}
    Q -->|"approves"| OK["✅ The team may call and text"]
    Q -->|"asks for changes"| C["Shows on the agency's Overview"]
    C --> W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class Q ask
```

### What a client sees

```mermaid
flowchart LR
    A["The agency"] -->|"chooses"| S["Some leads, a call,<br/>a deal, a file"]
    S --> C["The client's people<br/>see only this"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
```

---

## The system map

Every part of Caller Whale and how they connect. Each part is its own container, so one failing does not take the others down.
Ports and jobs are in [the service registry](../../../../contracts/services.md).

**State:** everything drawn is built, except the mobile app (dashed: planned). The scaffolds are listed below the
map.

### Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants<br/>via mcp"]
        Mob["Mobile app"]:::later
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["The services behind it (private network)"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    GW --> Auth & CRM & Imp & Tel & Chat & More
    classDef later stroke-dasharray: 5 5
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

The services use these outside providers:

```mermaid
flowchart LR
    Tel["dialer-sms"] --> Telnyx["Telnyx<br/>phone carrier"]
    Auth["auth"] --> Firebase["Firebase<br/>passwords"]
    CRM["crm-core"] --> SES["Amazon SES<br/>email to leads"]
    Notif["notifications"] --> SMTP["Mail server<br/>Caller Whale's emails"]
    Bill["billing"] --> Paddle["Paddle<br/>payments"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Paddle also sends billing signed messages about payments, through the gateway.

### Who talks to whom inside

```mermaid
flowchart LR
    Imp["importing-lists"] --> Wk["importing-worker"] --> Core["crm-core"]
    Tel["dialer-sms"] -->|"may they call? log the call"| Core
    Tel -->|"minutes and texts"| Bill["billing"]
    Core -->|"what may they do?"| Authz["authz"]
    Auth["auth"] --> Authz
    Bill --> Authz
    Core -->|"emails, reports"| Notif["notifications"]
    Auth -->|"codes, invitations"| Notif
    Core --> Learn["learning"]
    Msg["messaging"] --> Live["live"]
    Tel -->|"status changes"| Core
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| ai-campaigns, exports, backup-restore, leads-map, skip-tracing (server) | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

### The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle takes payments; billing records what Paddle's signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
