# Caller Whale: flow charts in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [flow-charts-in-depth.pdf](../../../pdf-library/flow-charts/in-depth/flow-charts-in-depth.pdf).

## Contents

- [The path of a lead](#the-path-of-a-lead)
- [A list import](#a-list-import)
- [How a number is checked](#how-a-number-is-checked)
- [A call](#a-call)
- [A lead calls back](#a-lead-calls-back)
- [SIP and the browser phone](#sip-and-the-browser-phone)
- [A text](#a-text)
- [A text thread](#a-text-thread)
- [Stopping texts and calls](#stopping-texts-and-calls)
- [Getting ready to text](#getting-ready-to-text)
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

### From the caller to interested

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

### From interested to a deal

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
flowchart TB
    A["Pick a file"] --> B["Uploading, in pieces"]
    B -->|"line drops"| B2["Carries on where it stopped"] --> B
    B -->|"not finished in 48 hours"| X["❌ Cancelled"]
    B -->|"all pieces in"| R["Read once"]
    R --> RQ{"Readable?"}
    RQ -->|"No"| F["❌ Failed, with the reason"]
    RQ -->|"Yes"| C["Say what each column is"]
    C --> D["Loading and tidying"]
    D --> E{"Possible repeats?"}
    E -->|"Yes"| G["Decide on each"] --> M["Ready to add"]
    E -->|"No"| M
    E -->|"Nothing new in it"| N["✅ Done: every row was<br/>already there"]
    M --> MM["Merging into leads"] --> OK["✅ Leads ready in the team"]
    C & G & M -->|"cancelled"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK,N good
    class X,F stop
    class RQ,E ask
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

### Reading a call status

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

---

## A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

This page shows what the code does today. The agreed standard adds checks that are decided, not built: the shift on and the voice
check passed, the lines kept for incoming calls (20% of the agency's limit, split by team), and at most 2 calls a lead in 24 hours,
6 in total, 4 hours apart ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md),
[dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)).

### The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["Does their role<br/>allow calls?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| C["May this lead be called? Not blocked,<br/>the client has approved the list, calls not stopped<br/>or over a cap, the area code's rules"]
    C -->|"No"| X
    C -->|"Yes"| K["A number in a<br/>country that is open?"]
    K -->|"No"| X
    K -->|"Yes"| L["Under the agency's<br/>calls at once?"]
    L -->|"No"| X
    L -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time)?"]
    E -->|"No"| X
    E -->|"Yes"| G["Minutes left<br/>in the budget?"]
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
    class B,C,D,E,G,K,L ask
    class A person
```

### The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer
    participant Core as crm-core
    participant T as Telnyx or<br/>the simulator
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: The lead, the number, the rules
    alt A check fails
        D-->>App: Refused, with the reason
        App-->>C: Shows why
    else Every check passes
        D->>T: Dial
        T->>L: Rings
        alt A person answers
            T-->>D: Answered
            D->>T: Transfer to the caller's SIP address
            T->>C: The SIP leg rings the browser phone, which answers
            D->>T: Play the notice and record, if switched on
            C->>L: They talk
            T-->>D: Hung up
            C->>App: Result, note, next step
            App->>D: The result
        else A machine, and a voicemail was picked
            T-->>D: Machine, then its beep
            D->>T: Play the voicemail
            T-->>D: Played
            D->>T: Hang up
        else A machine, no voicemail picked
            T-->>D: Machine
            D->>T: Hang up
        else Nobody, busy, not in service
            T-->>D: Hung up, with the reason
        end
        D->>D: Wait a few seconds for late messages
        Note over D: A person answered and no result yet: wait 10 minutes, then Reached
        D->>Core: Log the call, once
        Core->>Core: Stage, callback task, do-not-call, numbers
        Core-->>App: The lead updates
    end
```

### How the result is decided

```mermaid
flowchart TD
    H["The call ended"] --> T{"Passed to a closer<br/>who answered?"}
    T -->|"Yes"| R1["Transfer"]
    T -->|"No"| A{"Answered?"}
    A -->|"Yes"| M{"By what?"}
    M -->|"Machine"| R2["Voicemail"]
    M -->|"Fax"| R3["Wrong number"]
    M -->|"Silence"| R4["Dead call"]
    M -->|"A person"| P{"Did the caller<br/>pick a result?"}
    P -->|"Yes"| R5["What they picked"]
    P -->|"Not in 10 minutes"| Q{"Did the call drop?"}
    Q -->|"Yes"| R4
    Q -->|"No"| R6["Reached"]
    A -->|"No"| N{"Why not?"}
    N -->|"Not in service"| R7["Disconnected"]
    N -->|"Busy or rejected"| R8["Not available"]
    N -->|"The carrier failed"| R4
    N -->|"Rang out, or hung up first"| R9["No answer"]
    R1 & R2 & R3 & R4 & R5 & R6 & R7 & R8 & R9 --> L["Logged on the lead, once"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class T,A,M,P,Q,N ask
```

### Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| Fax | Wrong number |
| Silence, or the carrier failed | Dead call |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |

The SIP legs, the codes and the webhook handler behind this: [SIP and the browser phone](sip-and-the-browser-phone.md).

---

## A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. This page shows the code as it is; how it must work was agreed on
2026-12-01: [how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md).

### Who it rings

```mermaid
flowchart TB
    L["A lead calls a number"] --> N{"Is it one of an<br/>agency's numbers?"}
    N -->|"No"| X["Not connected"]
    N -->|"Yes"| K{"Does the caller match<br/>a lead?"}
    K -->|"No"| O{"The number's owner<br/>available?"}
    O -->|"Yes"| R0["Rings the number's owner"]
    O -->|"No"| V["Voicemail is recorded"]
    K -->|"Yes"| A{"The lead's own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team available?"}
    B -->|"Yes"| R2["Rings that agent"]
    B -->|"No"| C{"A team lead, or then<br/>a deputy, available?"}
    C -->|"Yes"| R3["Rings them"]
    C -->|"No"| V
    R0 & R1 & R2 & R3 --> Q{"Do they pick up?"}
    Q -->|"Yes"| T["They talk; logged on the lead"]
    Q -->|"No"| M["The call ends: nobody else is rung"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class X,M stop
    class V wait
    class N,K,O,A,B,C,Q ask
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
    D->>T: Answer
    D->>Core: Which lead is this, and who works it?
    Core-->>D: The agent, the team, its leads and deputies
    D->>D: Who is available, with a SIP login?
    alt Somebody is
        D->>T: Transfer to the first one's SIP address
        T->>A: The SIP leg rings their browser phone
        A->>L: Talk
        T-->>D: Hung up
        D->>Core: Log the call
    else Nobody is
        D->>T: Record a voicemail
        T-->>D: The recording
        D->>Core: The recording, on the lead
    end
```

It rings **one** person: the first available one, in that order. Nothing yet rings the next one when that person does not pick up
(task [TEL-33](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)). The dialer answers every incoming call itself before ringing anyone, so a call that ends in voicemail, or that nobody picks
up, is logged as **Reached** today: that is a question for the [review](../../../2-work/reviews/to-review.md). Available means their status says so and they have a SIP login. Whether their
browser phone is connected at that moment is not checked: see [SIP and the browser phone](sip-and-the-browser-phone.md).

A lead's number is matched to the lead, so the call opens on the right page.

---

## SIP and the browser phone

How a person's voice gets on a call: the SIP login, the browser phone, the SIP legs the dialer adds, and the handler that reads what the
carrier reports. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md#sip-and-the-browser-phone).

**State:** built and tried with the simulator, needs work and review. The simulator has no audio, so no voice has gone through it yet.
Code: `services/telnyx` (server.go, calls.go, live.go, outcome.go, telnyx.go), `apps/crm/src/remote/phone.ts`.

### Who connects to what

The voice never passes through Caller Whale's servers. The carrier's account key never reaches the browser: it gets only a token.

```mermaid
flowchart TB
    B["The CRM's browser phone<br/>(Telnyx WebRTC kit)"] -->|"asks for a login"| D["dialer-sms"]
    D -->|"makes the SIP login and<br/>its short-lived token"| S["Telnyx: the credential<br/>SIP connection"]
    D -->|"the token"| B
    B <-->|"voice, straight to the carrier"| S
    D -->|"dial, answer, transfer,<br/>hang up"| C["Telnyx: the Call<br/>Control application"]
    C -->|"signed webhooks"| D
    S <--> C
    C <--> P["The phone network"]
    P <--> L["The lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L person
```

### Getting a SIP login

```mermaid
flowchart TB
    A["The browser phone starts"] --> R{"Does their role<br/>allow calls?"}
    R -->|"No"| X["❌ Refused"]
    R -->|"Yes"| M{"Simulating?"}
    M -->|"Yes"| SI["Practice mode: a pretend<br/>login, no audio"]
    M -->|"No"| C{"Is the SIP connection set<br/>(TELNYX_SIP_CONNECTION_ID)?"}
    C -->|"No"| X
    C -->|"Yes"| H{"Has this person a<br/>SIP login already?"}
    H -->|"No"| N["One is made at Telnyx<br/>and kept, one per person"] --> T
    H -->|"Yes"| T["A short-lived token<br/>is asked for"]
    T --> Q{"Did Telnyx answer?"}
    Q -->|"No: try again<br/>in a moment"| T
    Q -->|"Yes"| K["✅ The token goes to the browser"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class K good
    class X stop
    class SI wait
    class R,M,C,H,Q ask
```

### The browser phone

```mermaid
stateDiagram-v2
    [*] --> Off
    Off --> Connecting: the panel opens, or a status other than Off
    Connecting --> Practice: the phone service simulates
    Connecting --> Ready: signed in to Telnyx
    Connecting --> Error: no login, or Telnyx refuses
    Ready --> Ringing: a SIP leg arrives
    Ringing --> Talking: answered
    Ringing --> Ready: declined, or they hang up
    Talking --> Ready: hung up
    Ready --> Off: the connection closes
    Error --> Connecting: started again
    Off --> [*]
```

```mermaid
flowchart TB
    R["A SIP leg rings the browser"] --> Q{"Is it expected? Within 2 minutes of<br/>placing a call, or 1 of joining one"}
    Q -->|"Yes"| A["Answered by itself"]
    Q -->|"No"| I["Shown as an incoming call"]
    I --> P{"The person"}
    P -->|"answers"| T["✅ Talking"]
    P -->|"declines"| H["Hung up"]
    A --> T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class Q,P ask
```

### The SIP legs

The call with the lead is one leg. Each person who joins is another, told apart by the `client_state` the dialer gives it.

| Leg | Rings | Started by | `client_state` |
| --- | --- | --- | --- |
| The lead's | The lead's number | Dialing, or the lead calling in | the call's id |
| The agent's | `sip:<their login>@sip.telnyx.com` | A person answering, or an incoming call | `<id>:agent` |
| A closer's | A phone number or a SIP address | The agent transferring | `<id>:transfer` |
| A team lead's | `sip:<their login>@sip.telnyx.com` | Listen, whisper or take over | `<id>:join:<join id>` |

#### The agent's leg

```mermaid
flowchart TB
    O{"Which way?"} -->|"Out: a person answered"| L{"Has the caller<br/>a SIP login?"}
    O -->|"In: a lead called, and<br/>someone is available"| L2["That person's SIP login"]
    L -->|"No"| N["❌ Logged: nobody<br/>hears the lead"]
    L -->|"Yes"| T["The lead's leg is transferred<br/>to their SIP address"]
    L2 --> T
    T --> B{"Is their browser<br/>phone connected?"}
    B -->|"Yes"| R["It rings there"] --> OK["✅ They talk"]
    B -->|"No"| F["❌ Nobody picks up"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class N,F stop
    class O,L,B ask
```

The dialer checks that a SIP login **exists** and, for an incoming call, that the person's status is Available. It does not check that
their browser phone is connected at that moment (task [TEL-38](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

This page shows what the code does today. The agreed standard differs: an incoming call rings the lead's own caller for 12 seconds, then
everyone on the number at once, and a person's calls are active in one place only
([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md)).

#### A transfer

```mermaid
flowchart TB
    A["The agent transfers"] --> C{"Their own call (or they see all<br/>the agency's), in progress?"}
    C -->|"No"| X["❌ Refused"]
    C -->|"Yes"| V{"A phone number or<br/>a SIP address?"}
    V -->|"No"| X
    V -->|"Yes"| T["Telnyx rings it"]
    T --> Q{"Answered?"}
    Q -->|"Yes"| OK["✅ The closer has the lead;<br/>logged as Transfer"]
    Q -->|"No"| N["Logged as what happened<br/>on the lead's own leg"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class C,V,Q ask
```

The target is not checked against the allowed countries, the block list or the agency's own people (task
[TEL-37](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

#### Listen, whisper, take over

```mermaid
flowchart TB
    J["Someone asks to join"] --> L{"Is the call live?"}
    L -->|"No"| X["❌ Refused"]
    L -->|"Yes"| R{"Not their own call, and a deputy,<br/>team lead, admin or owner?"}
    R -->|"No"| X
    R -->|"Yes"| S{"Have they a SIP login?"}
    S -->|"No"| X2["Set up calling first"]
    S -->|"Yes"| D["Their browser phone is dialled,<br/>joined to the call"]
    D --> M{"How?"}
    M -->|"Listen: monitor"| A["Hears both"]
    M -->|"Whisper"| B["Hears both, speaks<br/>to the agent only"]
    M -->|"Take over: barge"| C["Speaks to both"]
    A & B & C --> W["✅ The agent sees who joined"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class X stop
    class X2 wait
    class L,R,S,M ask
```

### The webhook handler

Everything the carrier reports, calls and texts, comes to `POST /webhooks/telnyx`.

```mermaid
flowchart TB
    W["A webhook arrives"] --> S{"Signed by the carrier,<br/>within 5 minutes?"}
    S -->|"No: 401"| X["❌ Refused"]
    S -->|"Yes"| E{"A Telnyx event?"}
    E -->|"No: 400"| X
    E -->|"Yes"| K{"Which kind?"}
    K -->|"message.*"| T["The text handler"]
    K -->|"10dlc.*"| G["The registration<br/>is read again"]
    K -->|"call.*"| F{"Which call is it?"}
    K -->|"anything else"| OK["✅ 200"]
    F -->|"by its control id,<br/>or our id in client_state"| N{"Seen this event<br/>before?"}
    F -->|"an incoming call to<br/>an agency's number"| M["A call record is made"] --> N
    F -->|"none of ours"| OK
    N -->|"Yes"| OK
    N -->|"No"| U["Its facts are added; the first<br/>or the surest one is kept"]
    U --> DB{"Saved?"}
    DB -->|"No"| R5["500: the carrier<br/>sends it again"]
    DB -->|"Yes"| RE["The dialer reacts"] --> OK
    T --> OK
    G --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class R5 wait
    class S,E,K,F,N,DB ask
```

### What each call event does

| Event | The dialer |
| --- | --- |
| `call.initiated`, incoming | Answers it |
| `call.answered`, outgoing, machine detection off | Puts the agent's SIP leg through |
| `call.answered`, incoming | Rings the first available person's SIP leg, or records a voicemail (today; the standard order is in [how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#5-who-an-incoming-call-rings-d397)) |
| `call.answered`, outgoing, recording on | Plays the notice, then records |
| `call.answered`, incoming, recording on | Plays the notice before anyone is rung, and records once somebody takes the call |
| Machine detection ended: a person | Puts the agent's SIP leg through |
| Machine detection ended: a machine, no voicemail picked | Hangs up |
| Greeting ended, voicemail picked | Plays it, then hangs up |
| `call.transcription` | Keeps the caption line and reads it for signals |
| `call.recording.saved` | Keeps the recording's link, and tells the CRM |
| `call.hangup` on the lead's leg | Settles the call a few seconds later |

Machine detection that is **not sure** puts nobody through and hangs up on nobody: whether the agent should hear it is a question for the
[review](../../../2-work/reviews/to-review.md).

### What a SIP code means for the lead

```mermaid
flowchart LR
    H["Not answered:<br/>the cause and the SIP code"] --> Q{"Which?"}
    Q -->|"404, 410, 484, 604"| D["Disconnected"]
    Q -->|"486, 600"| B["Not available: busy"]
    Q -->|"603, 607, 608"| R["Not available: rejected"]
    Q -->|"5xx"| F["Dead call: the carrier failed"]
    Q -->|"anything else"| N["No answer"]
    D & B & R & F & N --> L["✅ On the lead, with the<br/>code in the call's details"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class Q ask
```

### What has to be set up

| At Telnyx | Setting | For |
| --- | --- | --- |
| A Call Control application, with the webhook address | `TELNYX_CONNECTION_ID` | Calls |
| A **credential SIP connection** | `TELNYX_SIP_CONNECTION_ID` | The browser phone |
| The public key | `TELNYX_PUBLIC_KEY` | Checking webhooks |
| The API key | `TELNYX_API_KEY` | Every request |

Steps: [services/telnyx/README.md](../../../../services/telnyx/README.md). The browser also needs the microphone, which the web app allows,
and a path to `rtc.telnyx.com`, which its security header allows only when calling is set up.

### Later: our own SIP server

Planned, not started ([the messaging plan](../../../2-work/plans/in-depth/messaging-sms-voice.md#carriers-in-order-decided-2026-11-14), stages C to E):
our own telephony (Asterisk or similar), which lets the app talk to our server, our own machine detection, and wholesale SIP carriers.

---

## A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### May it be sent?

```mermaid
flowchart TD
    A["A caller writes a text<br/>(or picks a template)"] --> R{"Does their role allow texting,<br/>and is the agency's texting<br/>approved and not suspended?"}
    R -->|"No"| X["❌ Refused, with the reason"]
    R -->|"Yes"| P{"Link shortener, refused topic<br/>or a request for secrets?"}
    P -->|"Yes"| X
    P -->|"No"| S{"Is this person the<br/>thread's sender?"}
    S -->|"No"| X
    S -->|"Yes"| B{"Blocked or opted out,<br/>list not approved yet,<br/>or country closed?"}
    B -->|"Yes"| X
    B -->|"No"| W{"Is a reply waiting<br/>to be read as stop or not?"}
    W -->|"Yes"| X
    W -->|"No"| C{"Consent to text, and contact<br/>in the last 6 months?"}
    C -->|"No"| X
    C -->|"Yes"| OK["✅ It may be sent"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class OK good
    class R,P,S,B,W,C ask
```

### When it goes

```mermaid
flowchart TD
    OK["It may be sent"] --> T{"Now or later?"}
    T -->|"Now"| H{"Inside the<br/>lead's hours?"}
    H -->|"No"| X["❌ Refused: schedule it"]
    H -->|"Yes"| U{"Room in<br/>the budget?"}
    U -->|"No"| X2["❌ Refused: ask for more"]
    U -->|"Yes"| G["Sent through Telnyx"]
    T -->|"Later"| Q["Scheduled, moved<br/>inside the lead's hours"]
    Q -->|"its time comes"| RC{"Still allowed, and<br/>room in the budget?"}
    RC -->|"No"| CA["❌ Cancelled, with the reason"]
    RC -->|"Yes"| G
    G --> DL{"Delivered?"}
    DL -->|"Yes"| D1["✅ Delivered"]
    DL -->|"No"| FA["❌ Failed, shown in the thread"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,X2,CA,FA stop
    class D1 good
    class Q wait
    class T,H,U,RC,DL ask
```

### A reply comes in

```mermaid
flowchart TD
    R["The lead replies"] --> M["Kept, and matched to the lead"]
    M --> CP{"Does it complain<br/>(spam, lawyer, report)?"}
    CP -->|"Yes"| CO["Counts against the<br/>agency's texting standing"]
    CP -->|"No"| S{"What does it say?"}
    CO --> S
    S -->|"Only an opt-out"| B1["❌ Blocked at once:<br/>texts, calls or both"]
    S -->|"An opt-out word<br/>inside a sentence"| B2["Nothing more is sent"]
    B2 --> Z{"The sender decides"}
    Z -->|"It is an opt-out"| B1
    Z -->|"It is not"| T["In the lead's thread"]
    S -->|"START"| B3["Lifts the block<br/>a reply made"] --> T
    S -->|"Anything else"| T
    T --> W{"Answered within the<br/>agency's wait (15 minutes)?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| N["The team's leads and deputies are told"]
    N --> OK2["They answer, or take the thread over"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B1 stop
    class OK good
    class B2,N wait
    class CP,S,Z,W ask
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
    I["Internal notes,<br/>never sent to the lead"] -.->|"beside"| T["A lead's texts:<br/>one thread"]
    T --> S["The sender:<br/>the lead's agent"]
    S -->|"someone above takes it over"| O["The holder: owner or admin,<br/>then team lead, then deputy, by rank"]
    O -->|"hands it back, or leaves<br/>a reply too long"| S
    S -->|"asks for it back"| O
    S -->|"the lead gets a new owner"| N["The new owner<br/>becomes the sender"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,O,N person
```

### A reply nobody answers

```mermaid
flowchart TB
    R["The lead replies"] --> Q{"Inside working hours?"}
    Q -->|"No"| H["The wait stops until<br/>the hours start again"] --> W
    Q -->|"Yes"| W{"Answered within the agency's<br/>wait? 15 minutes by default"}
    W -->|"Yes"| OK["✅ Nothing to do"]
    W -->|"No"| K{"Who holds the thread?"}
    K -->|"The agent"| L{"Does the team have<br/>leads or deputies?"}
    K -->|"Someone who took it over"| B["It returns to the agent,<br/>and both are told"]
    L -->|"Yes"| A["They are told"]
    L -->|"No"| O["The owner is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class H,A,O,B wait
    class Q,W,K,L ask
```

### Scheduled and bulk texts

```mermaid
flowchart TB
    S["One text with a send time"] --> C{"The same checks<br/>as sending now"}
    BU["One text to up to 500 leads:<br/>owner, admins, team leads"] --> E["Each lead on its own"] --> C
    C -->|"Fail"| N["❌ Not scheduled:<br/>listed with the reason"]
    C -->|"Pass"| H["Scheduled, moved inside<br/>the lead's hours"]
    H -->|"its time comes"| R{"Still allowed? Not blocked,<br/>the sender still may,<br/>room in the budget"}
    R -->|"Yes"| G["✅ Sent"]
    R -->|"No"| X["❌ Cancelled, with the reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class N,X stop
    class G good
    class H wait
    class C,R ask
```

---

## Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### A reply that says stop

```mermaid
flowchart TB
    R["A reply from a lead"] --> Q{"What does it say?"}
    Q -->|"stop texting me"| T["❌ Texts blocked at once"]
    Q -->|"stop calling me"| C["❌ Calls blocked at once"]
    Q -->|"STOP, leave me alone"| B["❌ Both blocked at once"]
    Q -->|"an opt-out word<br/>inside a sentence"| W["Nothing is sent"]
    Q -->|"anything else"| OK["An ordinary reply"]
    W --> D{"The thread's sender<br/>decides"}
    D -->|"It is an opt-out"| B
    D -->|"It is not"| OK
    T & C & B --> L["On the agency's block list"]
    L --> U{"How it can be lifted"}
    U -->|"the lead texts START"| OK2["The block their own<br/>reply made is lifted"]
    U -->|"the owner or an admin,<br/>with a reason"| OK3["Lifted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T,C,B,L stop
    class W wait
    class OK,OK2,OK3 good
    class Q,D,U ask
```

The carrier sends the STOP confirmation on registered numbers.

### On a call

```mermaid
flowchart TB
    L["The lead says<br/>don't call me"] --> K{"Captions on?"}
    K -->|"Yes"| C["Captions spot it, and the wrap-up<br/>pre-selects Do not call"]
    K -->|"No"| M["The agent picks<br/>Do not call"]
    C --> A{"Does the agent<br/>confirm?"}
    A -->|"No"| N["They pick another result:<br/>nothing is blocked"]
    A -->|"Yes"| W{"Who did the lead mean?"}
    M --> W
    W -->|"This agency"| X["❌ Blocked for the agency"]
    W -->|"Anyone"| Y["❌ Blocked for the agency, and<br/>sent to Caller Whale's shared list"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Y stop
    class K,A,W ask
```

### Texting standing, over 30 days

```mermaid
flowchart TB
    OK["In good standing"] --> J{"Over 30 days, at least 100 texts:<br/>above a line?"}
    J -->|"No"| OK
    J -->|"Yes"| W["Warned"]
    W -->|"above the next line,<br/>a day or more later"| L["Limited:<br/>100 texts a day"]
    L -->|"above the next line,<br/>a day or more later"| S["❌ Suspended:<br/>no texts"]
    W -->|"7 calm days"| OK
    L -->|"7 calm days"| OK
    S -->|"the owner may appeal"| R{"Caller Whale's staff<br/>review it"}
    R -->|"Ended"| OK
    R -->|"Kept"| S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W,L wait
    class S stop
    class J,R ask
```

The standing is checked every 10 minutes.

---

## Getting ready to text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it texts. Calls do not need it. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits a company
    not_submitted --> code_needed: The owner submits as an individual
    code_needed --> brand_pending: The code from the text is entered
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> brand_pending: An individual registers a company
    approved --> campaign_failed: Suspended by the carriers
    approved --> [*]
```

### What it allows

```mermaid
flowchart TB
    S["✅ The agency may call"] --> K{"Company or individual?"}
    K -->|"A company"| B{"Brand verified?"}
    K -->|"An individual"| I["Enters the code<br/>texted to their mobile"] --> B
    B -->|"Refused"| F["Corrected and<br/>sent again"] --> B
    B -->|"Not yet"| N["Calls only"] -->|"checked every 10 minutes"| B
    B -->|"Yes"| P{"Campaign approved?"}
    P -->|"Refused"| G["Corrected and<br/>sent again"] --> P
    P -->|"Not yet"| O["Calls only"] -->|"checked every 10 minutes"| P
    P -->|"Yes, a company"| A["All its numbers are<br/>put on the campaign"] --> T["✅ The agency may text"]
    P -->|"Yes, an individual"| A1["One number is put<br/>on the campaign"] --> T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,T good
    class N,O,F,G wait
    class K,B,P ask
    class I person
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.

An individual who registers a company later keeps texting from the old registration until the new one is approved. Then every number moves to it and the old one is ended.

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
    D->>B: Check only: the team, the person, the client
    alt Room left in all of them
        B-->>D: Yes
        D->>D: The call or text goes
        opt It was answered, or sent
            D->>B: Charge it once, talk time rounded up to the minute
        end
    else One is used up
        B-->>D: Refused, naming which one
        D-->>P: Why, and how to ask for more
        P->>B: Ask to raise it
    end
```

### Who sets them

```mermaid
flowchart TB
    O["Owner and admins set budgets<br/>per team, person or client;<br/>team leads for their people"] --> U["Calls, texts and AI<br/>use them up"]
    U --> Q{"Room left this month?"}
    Q -->|"Yes"| G["✅ It goes, then it is counted"] --> U
    Q -->|"No"| R["Refused, naming which budget"]
    R --> A["The person asks to raise it"]
    A --> D{"Whoever set it<br/>decides"}
    D -->|"Raises it"| U
    D -->|"Leaves it"| W["Waits for next month"] --> U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class R stop
    class W wait
    class Q,D ask
```

---

## A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: The caller asks, with a note
    Requested --> Accepted: The other person, or a manager, accepts
    Requested --> Declined: They decline
    Requested --> Cancelled: The caller, or a manager, cancels
    Accepted --> [*]: The lead, its open tasks and a deal are theirs
    Declined --> [*]: The lead stays with the caller
    Cancelled --> [*]: The lead stays with the caller
```

A handoff stays inside the lead's team.

What is checked before it is asked:

```mermaid
flowchart TB
    A["Hand this lead on"] --> B{"Is the lead<br/>theirs to hand on?"}
    B -->|"No"| X["❌ Refused, with the reason"]
    B -->|"Yes"| C{"May the other person accept handoffs,<br/>and are they in the lead's team?"}
    C -->|"No"| X
    C -->|"Yes"| D{"The list's qualification<br/>details filled in?"}
    D -->|"No"| X
    D -->|"Yes"| E{"Already an open handoff<br/>on this lead?"}
    E -->|"Yes"| X
    E -->|"No"| OK["✅ Requested, due in 2 days"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class B,C,D,E ask
```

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
    opt The closer connected Google Calendar
        Core->>Cal: When are they busy?
        Cal-->>Core: Busy times, nothing else
    end
    alt Nobody has a free time
        Core-->>App: No free times
    else There are free times
        Core-->>App: Free slots, inside each closer's hours
        C->>App: Pick a slot
        App->>Core: Book it
        alt The slot was taken meanwhile
            Core-->>App: Pick another
        else Still free
            Core->>Core: The appointment, and a task for the closer
            Core->>Cal: An event, never with the lead's name
            Core-->>Cl: A new appointment
        end
    end
    opt Cancelled by the caller, the closer or a team lead
        Core->>Core: The appointment and its task go
        Core->>Cal: The event goes
    end
```

### Then the deal

```mermaid
flowchart LR
    H["Accepted"] --> D["A deal, in Qualified"]
    B["Booked"] -->|"the closer works it"| D
    D --> S["Through the stages"]
    S --> W["✅ Closed won"]
    S --> L["❌ Closed lost,<br/>with a reason"]
    W --> K["Closer and booking caller<br/>credited; lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class L stop
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.

---

## A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### The stages

```mermaid
stateDiagram-v2
    state "Open" as Open {
        state "Offer preparation" as OfferPrep
        state "Offer sent" as OfferSent
        state "Under contract" as Contract
        [*] --> Qualified
        Qualified --> Appointment
        Appointment --> OfferPrep
        OfferPrep --> OfferSent
        OfferSent --> Negotiation
        Negotiation --> Contract
    }
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Open
    Open --> Won: won, from any stage
    Open --> Lost: lost, from any stage, with a reason
    Won --> Open: moved back, the credit is taken back
    Lost --> Open: moved back
    Won --> [*]
    Lost --> [*]
```

The arrows between stages show the usual order; a deal can be set to any stage. These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

### When it is won

```mermaid
flowchart TB
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    C --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    W -->|"moved back to an open stage"| U["The credit is taken back<br/>and the lead opens again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class U wait
    class K ask
```

Caller Whale counts commissions; it never pays anyone.

---

## An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

### Setting up the domain

```mermaid
flowchart TB
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Records found?"}
    C -->|"Not yet"| W["Waits; check again"] --> C
    C -->|"Yes"| P{"Postal address set?"}
    P -->|"No"| S["Set it first: every<br/>email carries it"] --> P
    P -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W,S wait
    class C,P ask
```

### Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    alt No verified domain, no address, or the lead unsubscribed
        Core-->>P: Refused, with the reason
    else Allowed
        Core->>S: Plain text, signed, postal address, unsubscribe link
        S->>L: The email
        alt The lead replies
            L->>S: A reply
            S->>Core: The reply
            Core->>Core: On the lead, without the quoted email
            opt Nobody answers in 15 minutes
                Core->>Core: A task for the team lead
            end
        else The lead unsubscribes
            L->>Core: Presses the link and confirms
            Core->>Core: Address blocked for the whole agency
        else Nothing comes back
            Note over Core: A click on a link is counted, an open never is
        end
    end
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
    participant Z as authz
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>Z: Is the sender in this workspace?
    alt No
        M-->>App: Refused
    else Yes
        M->>M: Saves the message, and a row in its outbox
        M-->>App: Saved
        L->>M: Reads the outbox
        L-->>B: Something changed in this chat
        B->>M: Asks for the new messages
        M-->>B: The messages they may see
    end
```

### If the live link drops

```mermaid
flowchart TB
    S["The Inbox is open"] --> D{"Live link up?"}
    D -->|"Yes"| P["Messages arrive at once"] --> D
    D -->|"No"| Q["The Inbox asks the messaging<br/>service every few seconds"]
    Q --> OK["A missed message is<br/>only a short delay"]
    Q -->|"the link comes back"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P,OK good
    class Q wait
    class D ask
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

### Opening a link with an email

```mermaid
flowchart TD
    A["Open a link with<br/>an email on it"] --> V{"Waiting, and<br/>not ended or declined?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| C{"Signed in?"}
    C -->|"As someone else"| E["Nothing given:<br/>sign out first"]
    C -->|"No"| D["Sign in or sign up, the address<br/>filled in and locked"]
    C -->|"With that address"| OK["✅ Access given"]
    E -->|"signed out"| D
    D --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class E wait
    class V,C ask
```

### Opening an open link


```mermaid
flowchart TD
    A["Open a link<br/>without an email"] --> V{"Waiting, and<br/>not ended or used?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| O{"The sender, a founder or<br/>someone with a staff role?"}
    O -->|"Yes"| N["A message; the link<br/>stays open"]
    O -->|"No"| H["They sign in or sign up,<br/>and the link is theirs"]
    H --> M{"Email confirmed?"}
    M -->|"Yes"| OK["✅ Access given"]
    M -->|"No"| MW["Confirm it"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class N,MW wait
    class V,O,M ask
```

### When the access ends

```mermaid
flowchart TD
    A["Access given"] --> Z{"An end date?"}
    Z -->|"No"| K["Stays until someone removes it"]
    Z -->|"Yes"| E["Two days before: both are emailed"]
    E --> C{"The date changed?"}
    C -->|"Later, or no end"| Z
    C -->|"No"| T["On the day: the access is taken away,<br/>and it is in the access history"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T stop
    class E wait
    class Z,C ask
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

### Into an agency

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

**State:** leads as CSV in progress. Call lists, mail lists and PDF reports are built, to review, and not deployed yet.

### Who may export leads

```mermaid
flowchart TB
    E["Export leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows<br/>team leads?"}
    T -->|"Yes"| TT{"A team they lead?"}
    T -->|"No"| X["❌ Refused"]
    TT -->|"Yes"| A2["✅ That team's leads"]
    TT -->|"No"| X
    Q -->|"Anyone else"| X
    A & A2 --> R["Recorded: who, what, when"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class A,A2 good
    class X stop
    class Q,T,TT ask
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

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and restoring to a day the owner picks are built, to review.

### What can be undone, and for how long

```mermaid
flowchart TB
    Q{"What went wrong?"} -->|"Two leads merged"| M{"Within 7 days?"}
    M -->|"Yes"| U1["✅ Two leads again"]
    M -->|"No"| N1["❌ Stays merged"]
    Q -->|"A list brought in"| I{"Within 24 hours, and<br/>no lead worked yet?"}
    I -->|"Yes"| U2["✅ Removed in one go"]
    I -->|"No"| N2["Remove its leads<br/>one by one"]
    Q -->|"A lead archived"| U3["✅ Back, one action"]
    Q -->|"A lead deleted for good"| G["Only with a restore<br/>of the whole agency"]
    Q -->|"A list deleted"| D["Recycle bin, 30 days:<br/>put back, or gone for good"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U1,U2,U3 good
    class N1 stop
    class D wait
    class Q,M,I ask
```

### Restoring one agency

```mermaid
flowchart TB
    A["Staff put a backup into a<br/>separate restore copy"] --> S["Staff ask for the restore,<br/>with their second step"]
    S --> C{"The agency's owner confirms,<br/>with their second step?"}
    C -->|"Not yet"| W["Waits"] --> C
    C -->|"Yes"| R["Staff run it: the agency's data<br/>is replaced with the copy's"]
    W -->|"staff cancel it"| X["❌ Cancelled"]
    C -->|"confirmed, then<br/>staff cancel"| X
    R --> B["Numbers blocked since stay blocked"]
    R --> D["People deleted on request<br/>are deleted again"]
    R --> V["Every device starts over"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W wait
    class X stop
    class C ask
```

The owner can also ask, with their second step, to go back to one of the last 30 daily backups: asking is the confirmation, and staff run it.

Server backups of every database are kept off the server; see operations.

---

## A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### The request

```mermaid
flowchart TB
    Q["Someone asks"] --> E["The owner or an admin enters it:<br/>their phone, email and the day"]
    E --> F{"Any record of them<br/>in the agency?"}
    F -->|"No"| N["Told so; the request is closed"]
    F -->|"Yes"| W{"What did they ask?"}
    W -->|"What do you hold?"| X["Exported as one file"]
    W -->|"Delete me"| O{"The owner, with their<br/>second step?"}
    O -->|"No"| R["❌ Refused"]
    O -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| R
    H -->|"No"| D["Deleted from the CRM;<br/>the dialer removes calls and texts"]
    D --> B["❌ Their number and email stay blocked,<br/>so nobody contacts them again"]
    D --> K["Deleted again after any restore"]
    X --> Z["The request and its dates are kept"]
    B --> Z
    K --> Z
    N --> Z
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,B stop
    class Z good
    class F,W,O,H ask
```

---

## Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### Ways in and out

```mermaid
flowchart TB
    F["A form on the agency's website"] --> FC{"Filled by a robot,<br/>or too many sends?"}
    FC -->|"Yes"| X["❌ Nothing is stored"]
    FC -->|"No"| B{"Number on a block list?"}
    B -->|"Yes"| L2["A lead, marked do-not-call"]
    B -->|"No"| L["A lead in the form's team,<br/>with the consent they ticked"]
    K["A key for another tool"] --> KC{"Switched on, and<br/>asks what it may?"}
    KC -->|"No, or to call,<br/>text or spend"| X
    KC -->|"Add a lead"| L
    KC -->|"Read leads or deals"| RD["✅ Answered, and recorded"]
    L -->|"booked or won"| E["An event to another system,<br/>with ids only"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L,RD good
    class X stop
    class L2 wait
    class FC,B,KC ask
```

### Sending a lead to another agency

```mermaid
flowchart TB
    A{"Did the person agree<br/>to be passed on?"} -->|"No"| X["❌ Not sent"]
    A -->|"Yes"| S["The owner or an admin sends it:<br/>contact details, a note and any block"]
    S --> W["The sender's copy closes<br/>as Sent to"]
    W --> Q{"The other agency"}
    Q -->|"accepts"| OK["✅ A lead there, in their team;<br/>consent to text does not come"]
    Q -->|"declines"| NO["The sender's copy opens again"]
    Q -->|"no answer, and the<br/>sender cancels"| NO
    OK --> R["The sender sees how it ended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class W wait
    class A,Q ask
```

---

## AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](../../what-it-is/in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

### On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"No"| M["No captions: the agent<br/>picks the result alone"]
    Q -->|"Yes"| T["The lead's side is written out"]
    T --> S{"Do word rules<br/>spot a signal?"}
    S -->|"No"| M
    S -->|"A callback, agreeing to meet,<br/>an opt-out, price asked"| W["The wrap-up's result<br/>is pre-selected"]
    W --> A{"The agent"}
    A -->|"confirms"| R["✅ Saved on the lead"]
    A -->|"picks another"| M
    M --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class Q,S,A ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

### Who switches suggestions on

```mermaid
flowchart LR
    O{"Has the owner<br/>turned them on?"} -->|"No"| X["No suggestions"]
    O -->|"Yes"| TL{"Has the team lead<br/>turned them off?"}
    TL -->|"Yes"| X
    TL -->|"No"| P{"Has the person<br/>hidden them?"}
    P -->|"Yes"| X
    P -->|"No"| OK["✅ Suggestions show"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class O,TL,P ask
```

### What the AI is sent

```mermaid
flowchart TB
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> B{"Under the daily cap<br/>and the budget?"}
    B -->|"No"| X["Refused"]
    B -->|"Yes"| AI["The AI"]
    AI --> D["A draft or a summary"]
    D --> P{"The person reads it"}
    P -->|"changes and sends"| S["✅ Sent or saved by the person"]
    P -->|"drops it"| N["Nothing is sent or kept"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class X stop
    class B,P ask
```

### AI assistants (MCP)

```mermaid
flowchart TB
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks what it may do,<br/>on Caller Whale's consent page"]
    T --> M["The assistant asks<br/>mcp.callerwhale.com"]
    M --> K{"What does it ask?"}
    K -->|"To read: who am I, plan<br/>and usage, people and teams"| R["✅ Only what the person may see"]
    K -->|"To change people or teams"| C{"The person confirms<br/>inside Caller Whale?"}
    C -->|"Yes"| OK["✅ Done, as the person"]
    C -->|"No"| X["❌ Nothing happens"]
    K -->|"To call, text or spend"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,OK good
    class X stop
    class K,C ask
```

---

## Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### A merge

```mermaid
flowchart TB
    A["Two copies of the same person"] --> R{"A team lead, admin or owner, same client,<br/>and no open handoff on either?"}
    R -->|"No"| X["❌ Refused, with the reason"]
    R -->|"Yes"| M["Merged: notes, calls, tasks, deals,<br/>handoffs and tags move to one"]
    M --> Q{"Undo within 7 days?"}
    Q -->|"Yes"| U["Two leads again"]
    Q -->|"No"| K["Stays one lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U,K good
    class X stop
    class R,Q ask
```

### Archive or delete

```mermaid
flowchart TB
    L["A lead"] --> Q{"What is asked?"}
    Q -->|"Archive, by someone<br/>who may edit it"| A["Archived"] -->|"one action"| L
    Q -->|"Delete for good"| W{"Owner or admin?"}
    W -->|"No"| X["❌ Refused: archive it"]
    W -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| X
    H -->|"No"| D["❌ Deleted for good"]
    L -->|"unworked past the<br/>owner's keeping time"| R["Listed as due"]
    R --> O{"The owner decides"}
    O -->|"Remove"| H
    O -->|"Keep, with a reason"| L
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,D stop
    class A,R wait
    class Q,W,H,O ask
```

Nothing is deleted by itself.

---

## A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](../../what-it-is/in-depth/leads-map.md).

**State:** in progress, not finished. The server finds exact locations from US Census data (built, to review); "leads near here" is a scaffold.

### Placing a lead

```mermaid
flowchart TB
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["✅ Placed exactly"]
    A -->|"No"| B{"Address found by<br/>the server?"}
    B -->|"Found"| P
    B -->|"Not found,<br/>or not yet"| Q{"A ZIP code?"}
    Q -->|"Yes"| Z["At the ZIP code's centre,<br/>marked approximate"]
    Q -->|"No"| N["Not on the map: counted<br/>as without a location"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class Z wait
    class N stop
    class A,B,Q ask
```

### Using the map

```mermaid
flowchart TB
    O["Open the map"] --> C{"Connected?"}
    C -->|"No"| X["The list shows; the map<br/>needs a connection"]
    C -->|"Yes"| V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    G -->|"zoom in"| V
    V -->|"pick a pin or a card"| K["The lead's card:<br/>owner, address, stage"]
    K -->|"open it"| L["The lead's page"]
    K -->|"close it"| V
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X wait
    class C ask
```

---

## A client approves a list

When a client wants to see a list before anyone calls it. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

### Before anyone calls

```mermaid
flowchart TB
    L["A list for a client"] --> Q0{"Does this client<br/>approve lists first?"}
    Q0 -->|"No"| OK["✅ The team may call and text"]
    Q0 -->|"Yes"| W0["No calls, no texts"]
    W0 -->|"the agency sends it"| S["Sent to the client"]
    S --> Q{"The client's people"}
    Q -->|"approve"| OK
    Q -->|"ask for changes"| C["Shown on the agency's Overview,<br/>with their note"]
    C -->|"changed and sent again"| S
    Q -->|"no answer yet"| W0
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W0,S,C wait
    class Q0,Q ask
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

**State:** everything drawn is built, except the mobile app (amber: planned). The scaffolds are listed below the
map.

### Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants"]
        Mob["Mobile app<br/>planned"]
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["Behind it, private"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        Mcp["mcp<br/>AI assistants"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    Mob -.->|"later"| GW
    GW --> Auth & CRM & Imp & Tel & Chat & Mcp & More
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Mob wait
```

The services use these outside providers:

```mermaid
flowchart LR
    CW["Caller Whale's<br/>services"] --> Tel["dialer-sms"] -->|"calls, texts"| Telnyx["Telnyx"]
    Telnyx -->|"signed webhooks"| Tel
    Apps["The apps' browser phone"] -->|"asks for a SIP login"| Tel
    Apps <-->|"voice: SIP over WebRTC"| Telnyx
    CW --> Auth["auth"] -->|"passwords, Google<br/>and Apple sign-in"| Firebase["Firebase"]
    Auth -->|"codes"| Tg["Telegram"]
    CW --> GW["gateway"] -->|"robot check"| Re["Google reCAPTCHA"]
    CW --> CRM["crm-core"] -->|"email to leads"| SES["Amazon SES"]
    SES -->|"replies"| CRM
    CRM -->|"busy times, events"| GC["Google Calendar"]
    CW --> As["assistant"] -->|"drafts, summaries"| AI["AI providers"]
    CW --> Notif["notifications"] -->|"Caller Whale's emails"| SMTP["Mail server"]
    CW --> Bill["billing"]
    Paddle["Paddle"] -->|"signed messages<br/>about payments"| Bill
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CW hub
```

Paddle also sends billing signed messages about payments, through the gateway.

### Who talks to whom inside

Who asks what a person may do:

```mermaid
flowchart LR
    GW["gateway"] --> Authz["authz:<br/>may this person?"]
    Auth["auth"] --> Authz
    Core["crm-core"] --> Authz
    Tel["dialer-sms"] --> Authz
    Msg["messaging"] --> Authz
    Bill["billing"] --> Authz
    Mcp["mcp"] -->|"whose token is this?"| Auth
    GP["grafana-proxy"] -->|"who is this,<br/>and their role?"| Auth
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Calls, lists and leads, and team chat:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"may they call? log the call,<br/>status changes"| Core["crm-core"]
    Wk["importing-worker"] -->|"rows, ready to merge"| Core
    Wk -->|"fetches the pieces"| Imp["importing-lists"]
    Imp -->|"may they import?"| Core
    Core -->|"hashes and shapes, if on"| Learn["learning"]
    Core -->|"live updates for the CRM"| Apps["The apps"]
    Live["live (Centrifugo)"] -->|"reads the outbox"| Msg["messaging"]
    Live -->|"live chat"| Apps
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Money and AI:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"minutes and texts"| Bill["billing"]
    Tel -->|"call summaries"| As["assistant"]
    Core["crm-core"] -->|"AI uses, storage"| Bill
    Core -->|"summaries, drafts"| As
    Auth["auth"] -->|"plans, usage"| Bill
    Auth -->|"drafted support replies"| As
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Emails and watching:

```mermaid
flowchart LR
    Core["crm-core"] -->|"reports"| Notif["notifications"]
    Auth["auth"] -->|"codes, invitations, alerts"| Notif
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

### Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| crm-places, skip-tracing | Servers beside crm-core: one places leads on the map from US Census data, one checks a CRM list's numbers | Built, to review |
| ai-campaigns, backup-restore, leads-map | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

### The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle takes payments; billing records what Paddle's signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
