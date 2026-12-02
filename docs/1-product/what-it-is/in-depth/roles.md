# A day with Caller Whale

What a normal day looks like for each person on a calling team. It describes the product as designed; where a part is not
finished yet, [where each part stands](status.md) says so.

## In pictures

### How the work passes between people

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

### The day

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

## The caller

1. Signs in on the desktop app. **Overview** shows "needs you today": three callbacks due this morning, one text waiting.
2. Starts their shift (the microphone is checked), opens **Calls** and starts the dialer on a list of their leads. Due callbacks come first. Each lead's details, history, script and last notes are on screen as it
   rings.
3. A machine answers: Caller Whale leaves the recorded voicemail and moves on.
4. A person answers. The caller talks, with captions and suggestions beside them if the agency has them on.
5. After the call: one click for the result, a note, and the next step with a date. "Call back Thursday" becomes a task.
6. A lead is interested. The caller books a meeting in a closer's free time, or hands the lead to a closer.
7. Between calls, a reply comes in by text. The caller answers it in the lead's thread.
8. At the end of the day, **Team** shows their numbers: calls, people reached, appointments.

## The researcher

1. Gets a new county export.
2. In **Source lists**, uploads it, says what each column is, and decides on the rows that might be repeats.
3. In **Skip Tracing**, checks the numbers: brings in last month's call results, loads this month's do-not-call file, reads the
   verdicts and saves a checked copy.
4. The clean leads are in the team's pool, the best number first, ready to be shared out.

## The closer

1. Opens **Tasks** and **Calendar**: today's booked meetings, with everything said before on each lead.
2. Accepts two leads waiting in **Handoffs**.
3. Calls the lead, moves the deal to the next stage in **Deals**.
4. A deal is won: it is marked "Closed won", and both the closer and the caller who booked it are credited.

## The team lead (manager)

1. Opens **Overview** for the team: overdue callbacks, unassigned leads, emails waiting.
2. Shares the new leads out to the callers, or opens the pool for them to claim.
3. Watches **Team**: who is on shift, who is calling, who is on a break or in a meeting.
4. Listens in on a new caller's call, whispers a tip, then scores the call against the checklist.
5. Gets the weekly report by email on Monday.

## The owner

Everything a team lead does, for every team, plus:

- Sets up the agency: hours, teams, clients, numbers, the carrier registration, two-step sign-in for everyone.
- Invites people and gives them roles.
- Decides what each client sees, and who may export.
- Reads the alerts: unusual access, a client asking to change a list.
- Pays for the plan and sets the monthly budgets.

## The solo operator

One person, all of it: brings in a list, checks it, calls it, closes the deal. Caller Whale shows a screen sized for one, without
the team parts in the way.

## The client

Someone the agency calls for: an investor or a brokerage. Signs in and sees only what the agency shared: some leads, a call, a
deal, a file. Approves new lists before they are called, if they asked for that.
