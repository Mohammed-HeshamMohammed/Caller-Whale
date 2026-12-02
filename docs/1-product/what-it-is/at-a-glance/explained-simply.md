# Caller Whale, explained simply

Everything about Caller Whale in plain words, in one place: what it is, who it is for, every part of it, how a day with it
looks, and where each part stands. No technical words; where one cannot be avoided, it is explained, and all of them are in
[the words we use](#words-we-use) at the end.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. Every part below says how far it has got;
[where each part stands](#where-each-part-stands) has them all in one table. The in-depth pages are in [in depth](../in-depth/README.md).

---

## Caller Whale in one minute

**Caller Whale is a place for real-estate and calling teams, with a dialer built in and the easiest workflow, so a team gets the
most done.**

A calling team spends its day phoning people from lists: usually property owners, to ask whether they would sell. To do that,
most teams juggle five or six tools: a spreadsheet for the list, a dialer to make the calls, a CRM to remember what happened, a
texting app, a calendar, and a group chat for the team.

```mermaid
flowchart LR
    S["Spreadsheet"] --> CW
    D["Dialer"] --> CW
    C["CRM"] --> CW
    T["Texting app"] --> CW
    K["Calendar"] --> CW
    G["Group chat"] --> CW
    CW(("Caller Whale<br/>all in one place"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CW hub
```

Caller Whale puts all of it in one app:

- **Bring in a list** of people to call, and Caller Whale cleans it up.
- **Call and text** them from inside the app, one after another, with as few clicks as possible.
- **Write down what happened** in one click, and set the next step with a date.
- **Pass good leads on** to the person who closes the deal.
- **See how the team is doing**, live.

Every person on the list always has an owner and a next step, so nobody is forgotten and no callback is missed.

---

## The problem it solves

| Without Caller Whale | With Caller Whale |
| --- | --- |
| The list is in a spreadsheet, the calls in a dialer, the notes somewhere else. | The list, the calls, the texts and the notes are on the same screen. |
| Callers copy numbers between tools and lose time between calls. | Once the caller saves what happened, the next call starts by itself after a short countdown. |
| "Who called this person last, and what did they say?" | Every call, text and note is on the person's page, in order. |
| Callbacks live in someone's head or a sticky note. | A callback becomes a task with a date, and comes back on time. |
| The manager asks around to know how the day is going. | The manager sees who is calling, who is on a break, and today's numbers. |
| Nobody is sure which numbers may legally be called or texted. | Do-not-call numbers are blocked for everyone, and texts need consent first. |
| Lists bought twice, people called twice by two callers. | Repeats are found and merged; every person has one owner. |

---

## Who uses it

Caller Whale is built first for **calling teams and agencies**: a group of people whose job is to call leads. Inside a team,
people have different jobs, and Caller Whale gives each one what they need:

```mermaid
flowchart LR
    R["Researcher<br/>brings lists in<br/>and checks them"] --> M["Team lead<br/>shares the leads out"]
    M --> C["Caller<br/>calls and texts,<br/>writes down results"]
    C --> CL["Closer<br/>takes ready leads<br/>to a deal"]
    O["Owner<br/>runs the whole agency"] -.-> M
    CL -.->|"shares chosen work"| CLI["Client<br/>sees only what<br/>is shared"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class R,M,C,CL,O,CLI person
```

| Person | Their job | What Caller Whale gives them |
| --- | --- | --- |
| **Caller** | Phones leads all day. | Fast calling, the lead's history on screen during the call, the result in one click. |
| **Researcher** | Prepares the lists. | Bringing lists in, cleaning them, finding the best number to call. |
| **Closer** | Turns an interested lead into a deal. | Ready leads with everything said before, booked meetings, the deal's progress. |
| **Team lead** (manager) | Runs a team of callers. | Sharing leads out, seeing who does what, listening in on calls, the team's numbers. |
| **Owner** | Runs the agency. | Everything above for every team, plus people, settings, clients and the plan. |
| **Solo operator** | Does all of it alone. | The same tools, on a screen made for one person. |
| **Client** | Someone the agency calls for, like an investor. | A view of only the leads, calls and deals the agency chooses to share. |

Others use it too: real-estate investors and wholesalers calling their own lists, realtors looking for sellers, and any call
center that calls people from lists.

---

## The apps

One account works everywhere, and everyone sees the same leads.

```mermaid
flowchart TB
    A(("One account,<br/>the same leads"))
    A --> D["Desktop app<br/>Windows<br/>In progress"]
    A --> W["Web app<br/>app.callerwhale.com<br/>In progress"]
    A --> S["Website<br/>callerwhale.com<br/>In progress"]
    A -.-> M["Mobile app<br/>iPhone and Android<br/>❌ Planned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A hub
    class M wait
```

| App | Best for | State |
| --- | --- | --- |
| **Desktop app** (Windows; Mac later) | A full day of calling. It also checks lists' phone numbers on the computer. | In progress |
| **Web app** at app.callerwhale.com | Working from any computer, with nothing to install. Same screens as the desktop app. | In progress |
| **Website** at callerwhale.com | Learning about Caller Whale, signing in, managing your account. | In progress |
| **Mobile app** (iPhone and Android) | Calls, texts and follow-ups away from the desk. | Planned |

---

## How it works: the path of a lead

A **lead** is one person to call about one property. Every lead follows the same path:

```mermaid
flowchart TD
    A["Bring in a list"] --> B["Clean it and<br/>check the numbers"]
    B --> C["Share out<br/>the leads"]
    C --> D["Call or text"]
    D --> E["Write down<br/>what happened"]
    E --> F{"What next?"}
    F -->|"No answer, or<br/>call back later"| D
    F -->|"Ready for a closer"| G{"Does a<br/>closer take it?"}
    F -->|"Not interested"| H["Closed"]
    F -->|"Do not call"| Y["❌ Blocked for<br/>the whole agency"]
    G -->|"Not yet"| D
    G -->|"Yes"| I{"The deal"}
    I -->|"Won"| W["✅ Closed won"]
    I -->|"Lost"| L["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class Y,L stop
    class F,G,I ask
```

The rest of this page goes through each step, and then the parts that keep the steps working.

---

## Step by step

### Bringing in a list

Teams get lists from many places: county records, data companies like PropStream, other dialers, their own spreadsheets.
Caller Whale takes any of them, as a CSV or Excel file.

1. **Upload the file.** Big files are sent in small pieces, so a bad connection does not mean starting again.
2. **Say what each column is.** Caller Whale shows each column with a few examples and makes a guess (owner name, mobile,
   landline, email, property address...). You confirm or correct it. Empty columns are skipped.
3. **Caller Whale tidies it.** Fake numbers and area codes that do not exist are dropped. Each lead's best number is put
   first: a mobile before a landline before an internet phone line.
4. **Repeats are found.** If the same owner of the same property appears twice, the rows become one lead. If two rows only
   *might* be the same, Caller Whale shows them side by side and you decide.
5. **The leads are ready**, waiting in the team to be shared out.

```mermaid
flowchart TB
    F["Any CSV<br/>or Excel file"] --> M["Say what each<br/>column is"]
    M --> T["Fake numbers dropped,<br/>blocked numbers stay blocked"]
    T --> D{"Same owner,<br/>same property?"}
    D -->|"Surely"| J["Made into one lead"]
    D -->|"Maybe"| Y["You decide,<br/>side by side"]
    D -->|"Another team has it"| W["The owner decides"]
    D -->|"No"| N["A new lead"]
    J & Y & W & N --> P["✅ Clean leads in the team's pool,<br/>best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class W wait
    class D ask
```

**Safe by design:** the original file is never changed and is kept for 30 days. A fresh import nobody has worked yet can be
undone within 24 hours. Columns you did not keep are never stored.

**State:** in progress, not finished.

### Checking the numbers (skip tracing)

Not every number on a list is worth calling. Before calling, Caller Whale checks the numbers a list already has:

- **Is it a real number?** Made-up numbers and impossible area codes are marked bad.
- **Is it on a do-not-call list?** The national Do Not Call Registry (which the agency downloads) and the agency's own list.
  A number on either is **always** blocked.
- **What happened last time?** Earlier calls from Caller Whale or from another dialer count: a wrong number or a
  disconnected line counts against it; a person who answered counts for it.
- **Any warning signs?** A number on many unrelated rows, or in a block of numbers nobody uses, is marked suspicious.

```mermaid
flowchart TB
    N["A number on the list"] --> A{"Real number?"}
    A -->|"No"| B["❌ Bad"]
    A -->|"Yes"| C{"Do-not-call?"}
    C -->|"Yes"| X["❌ Blocked"]
    C -->|"No"| D{"Earlier calls?"}
    D -->|"Wrong number"| B
    D -->|"A person answered"| F["✅ Higher"]
    D -->|"None, or nobody answered"| W{"Warning signs?"}
    W -->|"Yes"| E["Lower"]
    W -->|"No"| M["In the middle"]
    F & M & E --> R["✅ Ranked: the best<br/>number goes first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class F,R good
    class B,X stop
    class E wait
    class A,C,D,W ask
```

Every number gets a verdict and a reason, and each lead's best number goes first. The original list is never changed: you save a
checked copy.

> **What it does not do:** it does not find *new* numbers for an owner. It only checks the numbers you already have.

**State:** in progress, not finished, in the desktop app.

### Sharing out the leads

Every lead has **one owner**: the person who works it. The team lead either:

- **gives leads** to callers, or
- **opens the team's pool** so callers can claim leads themselves, up to a limit each.

```mermaid
flowchart LR
    P["The team's pool<br/>leads nobody owns"] -->|"the team lead gives"| C1["Caller A"]
    P -->|"a caller claims,<br/>up to a limit"| C2["Caller B"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C1,C2 person
```

The team lead decides whether callers can see each other's numbers, and whether they can look at (but not change) the rest of
the team's leads.

**State:** in progress, not finished.

### Calling

Calling is the heart of Caller Whale: the part people pay for.

- **Click to call.** Click a lead and talk through the computer. No phone needed.
- **Auto dialing.** Start your shift and pick a list; when you finish a call and save what happened, the next lead is called by itself
  after a 3 second countdown. Callbacks that are due come first, and nobody is called more than twice a day.
- **The lead on screen.** While it rings, you see the lead's details, every earlier call and note, and the script.
- **Answering machines.** Caller Whale notices a machine and either hangs up or leaves your recorded voicemail for you, so you
  only talk to people. Leaving a recorded voicemail is coming soon, once a lawyer has checked it; you can always speak after the beep.
- **Recording.** The owner can record calls for training; a short notice plays first.
- **Help from the team lead.** A team lead can listen in, whisper advice only you hear, or take over the call.
- **Transfer.** Pass an interested person straight to a closer while they are on the line.
- **Callbacks.** When a lead calls back, it rings their own caller first, then everyone who uses that number at once. If nobody
  answers, the lead hears a voicemail greeting and their caller gets a task to call back within the hour.
- **Local numbers.** The agency's numbers are shared out to people or teams. A new lead is called from the number closest to their
  area, and after that always from the number they already know.

These are the agreed standard for every agency ([calls and texts](../../../2-work/plans/in-depth/calls-and-texts/README.md)). Parts of it are not built yet: today a
call back rings one person, and the next lead is picked in the browser.

```mermaid
flowchart TB
    A["Click Call, or the dialer<br/>picks the next lead"] --> B{"Allowed? Not blocked?<br/>Right hours?"}
    B -->|"No"| X["❌ Not called,<br/>and told why"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F["Your voicemail is left,<br/>or it hangs up"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click: the result<br/>and the next step"]
    F & G --> S["Saved by itself"]
    H & S --> I["✅ On the lead;<br/>the next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class I good
    class B,D ask
```

**State:** built, needs work and review; tested end to end with a *simulator* (a pretend phone company), not with real phone lines yet. The calling
screens are built too, and wait for review and their settings. Dialing **several lines at once** (calling 2 or 3 leads together and connecting you to the first
who answers) is decided, not built: it will show as "Coming soon" until a lawyer has checked it, and then only managers can switch it on.

### Writing down what happened

After each call, one click says how it went: reached, no answer, voicemail, call back, not interested, do not call, or
transferred. Add a note and the next step with a date. Then Caller Whale does the rest:

```mermaid
flowchart TB
    R{"One click:<br/>the result"} -->|"Call back Thursday"| A1["A task that<br/>comes back Thursday"]
    R -->|"No answer, voicemail"| V["Tried again later"]
    R -->|"Wrong number"| B2["That number is put aside"]
    R -->|"Not interested"| C2["Closed"]
    R -->|"Do not call"| B1["❌ Blocked for<br/>the whole agency"]
    R -->|"Interested"| C1["Hand off or book"]
    A1 & V & B2 & C2 & B1 & C1 --> N["✅ On the lead, and the<br/>team's numbers update"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class N good
    class B1 stop
    class R ask
```

- "Call back Thursday" becomes a **task** that comes back on Thursday.
- "Do not call" **blocks the number for the whole agency**, so nobody calls it again.
- The lead's **stage** moves on (New, Contacted, Interested, Qualified, Closed).
- The **team's numbers** update.

**State:** in progress, not finished.

### Texting

```mermaid
flowchart TB
    A["Write a text,<br/>or pick a template"] --> B{"Not blocked, consent,<br/>right hours?"}
    B -->|"No"| X["❌ Held back,<br/>and told why"]
    B -->|"Yes"| C["✅ Sent"]
    C --> D{"A reply?"}
    D -->|"No"| N["Nothing more to do"]
    D -->|"STOP"| Y["❌ Blocked at once"]
    D -->|"Yes"| W{"Answered in<br/>15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| Z["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Y stop
    class C,OK good
    class Z wait
    class B,D,W ask
```

- **One conversation per lead**, next to their calls and notes.
- **One person sends**: the lead's caller, unless the team lead takes over the conversation.
- **Notes inside the conversation** that the lead never sees.
- **Templates** with the lead's name filled in, **scheduled texts**, and **one text to many leads** (team leads and up).
- **A reply nobody answers** within 15 minutes alerts the team lead.
- **"STOP"** or "leave me alone" blocks texting at once. If "stop" is only part of a sentence, a person decides.

**State:** built and tested with the simulator, like calling; needs work and review.

### Handing off and booking meetings

When a lead is interested, the caller passes it on in one of two ways:

```mermaid
flowchart TB
    C["Caller"] --> Q{"Hand off,<br/>or book?"}
    Q -->|"Hand off"| W["Waits for the closer"]
    W --> A{"The closer"}
    A -->|"accepts"| CL["✅ The closer owns it"]
    A -->|"declines"| C
    Q -->|"Book"| K["A free time in<br/>the closer's calendar"]
    K --> CL2["✅ The closer meets the lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W wait
    class CL,CL2 good
    class C person
    class Q,A ask
```

- **Handoff:** the caller asks to pass the lead to a closer. The lead moves only when the closer **accepts**. Until then it stays
  with the caller, so it is never lost in between.
- **Booking:** the caller picks a free time in a closer's calendar. Closers set their own hours; if they connect Google
  Calendar, their busy times are left out automatically. Caller Whale never reads their other events.

**State:** in progress, not finished. (Google Calendar needs to be switched on by Caller Whale first.)

### Deals

The closer works the deal through its stages: Qualified, Appointment, Offer preparation, Offer sent, Negotiation, Under
contract, and finally **Closed won** or **Closed lost**. An agency, or a client, can use its own stages.

```mermaid
flowchart TB
    A["Qualified"] --> B["Appointment"] --> C["Offer<br/>preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> Q{"How does it end?"}
    A & B & C & D & E -.->|"can end early"| Q
    Q -->|"Won"| G["✅ Closed won:<br/>caller and closer credited"]
    Q -->|"Lost, with a reason"| H["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class H stop
    class Q ask
```

When a deal is won, **both the closer and the caller who booked it get the credit**. If the owner switches commissions on,
Caller Whale also counts what each person earned (an amount per meeting and a share of each deal). It counts; it never pays
anyone.

**State:** in progress, not finished.

---

## The parts that keep it working

### Calling rules, built in

Calling and texting people is regulated. Caller Whale does not leave the rules to each caller:

```mermaid
flowchart TB
    A["A call or a text"] --> B{"Do-not-call?"}
    B -->|"Yes"| X["❌ Blocked for<br/>the whole agency"]
    B -->|"No"| T{"A text?"}
    T -->|"Yes"| Q{"Consent?"}
    Q -->|"No"| Z["❌ Held back"]
    Q -->|"Yes"| C
    T -->|"No, a call"| C{"8:00 to 21:00 where<br/>the lead lives?"}
    C -->|"No"| Y["Not now"]
    C -->|"Yes"| D["✅ Goes out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Z stop
    class D good
    class Y wait
    class B,T,Q,C ask
```

| Rule | What Caller Whale does | State |
| --- | --- | --- |
| **Do-not-call** | A blocked number is never called or texted, by anyone in the agency. | In progress |
| **Consent to text** | No text goes out unless the person texted first, agreed on a call or a form, or the agency has consent for the list. | Built, to review |
| **Calling hours** | Calls and texts only between 8:00 and 21:00 in the lead's own time, from their area code. | Built, to review |
| **Carrier registration** | US phone companies require every business that texts to register. Each agency registers once, through Caller Whale. | Built, to review |
| **Good standing** | Too many opt-outs or complaints first warn the agency, then limit it, then stop its texting. | Built, to review |
| **Rules of each state** | Entered by area code; the list waits for the lawyer. | Built, to review |

### Team chat

Chats between two people and groups for the team, with replies, mentions, reactions, polls and unread counts. New messages arrive
straight away. The team talks right next to the leads.

**State:** in progress, not finished. Announcements, search and attachments are planned.

### Email with leads

Write to a lead from the agency's own email address. Every email ends with the agency's address and an unsubscribe link, as the
law requires. Replies land on the lead's page. Caller Whale counts link clicks but never tracks whether an email was opened.

**State:** built, needs work and review; it needs the email service switched on.

### The manager's view

```mermaid
mindmap
  root((The manager's view))
    Needs you today
      Overdue callbacks
      Leads to share out
      Unanswered texts
    Live team
      Who started their shift
      Who is calling
      Who is on a break or in a meeting
    Goals and attendance
    Coaching
      Call reviews
      Scripts
      Training
    Reports
      Weekly or monthly, by email
```

- **"Needs you today":** overdue callbacks, leads waiting to be shared out, emails and texts waiting for an answer.
- **Live team:** who started their shift, who is calling, who is on a break or in a meeting (the shift and Meeting are decided, not built).
- **Goals:** a number to reach each day, week or month (built, to review).
- **Call reviews:** score a call against the agency's checklist or a scorecard and leave a comment (scorecards are built, to review).
- **Attendance:** shifts, worked time and timesheets (built, to review).
- **Scripts:** one per client, which callers read but cannot change.
- **Reports by email** every week or month: calls, people reached, meetings, deals won.
- **Training material** given to people with a due date.

**State:** in progress, not finished.

### Clients

Many agencies call on behalf of someone else, such as an investor or a brokerage. Each one is a **client** in Caller Whale. The
agency chooses exactly what each client sees: some leads, a call, a deal, a file. A client can ask to **approve a list before
anyone calls it**.

```mermaid
flowchart LR
    A["The agency<br/>all its leads"] -->|"chooses"| S["Some leads, a call,<br/>a deal, a file"]
    S --> C["The client<br/>sees only this"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
```

**State:** in progress, not finished.

### The leads map

Every lead as a pin on a map, with the list of what is in view beside it, like a property search website. Close pins are grouped
when you zoom out. Pick a pin to see the lead.

**State:** in progress, not finished.

### AI helpers

AI helps people; it never acts on a lead by itself, and it never spends money.

```mermaid
mindmap
  root((AI helpers))
    On a call
      Live captions
      Tips on what to say
    After
      A lead's summary
      Drafted texts and emails
    Connected
      Claude, ChatGPT, Gemini
      The website helper
```

- **Live captions:** the call written out as it happens.
- **Suggestions:** what to say next, during the call. The owner decides whether to use them.
- **Summaries:** a lead's history in a few lines.
- **Drafts:** a text or email written for you to check and send.
- **AI assistants:** connect Claude, ChatGPT or Gemini to Caller Whale, with only the permissions you allow.
- **The website helper:** the chat button on callerwhale.com that answers common questions.

The AI is never sent a lead's phone number, email or address.

**State:** built, needs work and review. AI campaigns (the AI writing and sending a series of messages to many leads) are planned.

### Getting leads in from elsewhere

```mermaid
flowchart TB
    W["A form on the<br/>agency's website"] --> C{"Blocked number?"}
    C -->|"No"| L["✅ New leads"]
    C -->|"Yes"| B["Comes in as do-not-call"]
    T["Another tool"] --> L
    O["Another agency,<br/>with the person's OK"] --> Q{"Accepted?"}
    Q -->|"Yes"| L
    Q -->|"No"| R["Stays with them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class B wait
    class C,Q ask
```

- **Website forms:** put a Caller Whale form on the agency's own website; every answer becomes a lead.
- **Other tools:** connect another tool so it can add leads. A connection can never call, text or spend money.
- **Sending a lead to another agency:** with the person's agreement, pass a lead to another Caller Whale agency.

**State:** in progress, not finished.

### Getting data out, and getting it back

- **Export leads** to a spreadsheet (the owner decides who may).
- **Archived leads** come back with one click; a merge of two leads can be undone for 7 days.
- **Caller Whale backs up everything**, and can restore an agency if something goes badly wrong.
- **A person's data request:** if someone asks what an agency holds about them, or asks to be deleted, the owner finds and
  exports or deletes it all, and their number stays blocked.

**State:** in progress, not finished. A recycle bin for deleted lists, and call lists and reports as PDF, are planned.

### Keeping it safe

```mermaid
flowchart TB
    U["A person signs in"] --> A{"Password and<br/>second step right?"}
    A -->|"No"| X["❌ Kept out"]
    A -->|"Yes"| B{"Their agency's lead,<br/>and one they may see?"}
    B -->|"No"| X
    B -->|"Yes"| D["••• 1234: the number hidden<br/>below team lead"]
    D --> E["✅ Opened, and the<br/>opening is recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class E good
    class X stop
    class A,B ask
```

| Protection | In plain words |
| --- | --- |
| **Second step at sign-in** | After the password, a code from an app, an email or Telegram, or a tap on another device. The owner can require it of everyone. |
| **Each agency sees only its own data** | Enforced by the database itself, not only by the screens. |
| **Each person sees only their leads** | A caller sees their leads; a team lead their teams'. |
| **Hidden numbers** | Callers see "••• 1234" instead of the full number; the dialer still calls the real one. |
| **Who opened what** | Every opened lead and every export is recorded for the owner. |
| **Unusual activity** | Someone opening far more leads than usual raises an alert and is slowed down. |
| **Virus check** | Every file added to a lead is scanned before anyone can open it. |
| **Robot protection** | Sign-in and sign-up are protected against automated attacks. |

**State:** in progress, not finished.

### Plans and payment

Plans are planned as **Solo, Duo, Team and Pro**, with a free trial for a new agency. Calling minutes, texts and AI use are
counted against the plan, and the owner can set monthly limits per team or person. Payments go through a payment company
(Paddle); money never passes through Caller Whale itself.

**State:** built, needs work and review, and waiting: payments are not open yet, and prices are not final.

---

## A day with Caller Whale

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

**08:30, the researcher** uploads a fresh county list, confirms the columns, decides on a few possible repeats, and checks the
numbers. By 09:00 the clean leads are in the team's pool.

**09:00, the team lead** shares the new leads out to five callers and checks "needs you today": two overdue callbacks and a text
nobody answered.

**09:15, a caller** starts the dialer. A machine: the voicemail is left automatically. No answer: next. A person: they talk, with
the lead's history on screen. "Call me back Thursday": one click, and Thursday's task is set.

**11:00, the team lead** listens in on a new caller's call, whispers a tip, then scores the call.

**14:00, the caller** reaches an interested owner and books a meeting in a closer's free slot.

**15:30, the closer** opens today's meetings, accepts two handoffs, and moves a deal to "Offer sent".

**17:00, the owner** looks at the day: calls made, people reached, meetings booked, one deal won. On Monday, the weekly report
arrives by email.

---

## Where each part stands

```mermaid
mindmap
  root((Where it stands))
    In progress, not finished
      The apps
      Lists and checking numbers
      Leads, tasks, handoffs, deals
      Team chat, manager's view, map
      Exports, restore, safety
    Built
      Calling and texting, with a simulator
      Email with leads
      AI helpers
      Goals, scorecards, attendance
      The staff dashboard
      Plans and payment
    ❌ Planned
      Mobile app
      Finding new numbers
      Several lines at once, decided
      AI campaigns
```

| Part | State |
| --- | --- |
| Desktop app, web app, website | In progress |
| Mobile app | Planned |
| Bringing in lists | In progress |
| Checking numbers (skip tracing) | In progress, in the desktop app |
| Finding new numbers for an owner | Planned |
| Leads, tasks, notes, handoffs, booking, deals | In progress |
| Calling and texting | Built and tested with a simulator, to review; real phone lines next |
| Calling from the CRM, live board | Built, to review |
| Goals, scorecards, attendance | Built, to review |
| Invitation links, access that ends | Built, to review |
| The staff dashboard | Built, to review |
| Dialing several lines at once | Decided, not built; "Coming soon" until the lawyer answers |
| Calling rules | Do-not-call in progress; the rest built |
| Team chat | In progress |
| Email with leads | Built, needs switching on, to review |
| Manager's view, reports, clients, map | In progress |
| AI helpers | Built, to review |
| AI campaigns | Planned |
| Exports, restore, data requests | In progress |
| Safety and sign-in | In progress |
| Plans and payment | Built, not open yet, to review |

The full, in-depth version is [where each part stands](../in-depth/status.md).

---

## Words we use

| Word | Means |
| --- | --- |
| **Agency** | One customer of Caller Whale: a team or company, with its people, leads and plan. |
| **Lead** | One person to call, about one property. |
| **List** | A file of leads brought into Caller Whale. |
| **Owner (of a lead)** | The person who works that lead. Every lead has exactly one. |
| **Pool** | A team's leads that nobody owns yet. |
| **Next step** | What happens next with a lead, and when. |
| **Callback** | A promise to call again at a time; it becomes a task. |
| **Handoff** | Passing a lead to someone else; it moves only when they accept. |
| **Deal** | What a closer works towards, until it is won or lost. |
| **Dialer** | The part of Caller Whale that makes the calls. |
| **Auto dialing** | Calling the next lead automatically once the last call's result is saved. |
| **Skip tracing** | Here: checking and ranking the phone numbers a lead already has. |
| **Do-not-call (DNC)** | A number that must not be called or texted. |
| **Consent to text** | Proof a person agreed to get texts. |
| **Voicemail drop** | A recorded message left on a machine in one click. Coming soon, until a lawyer has checked it. |
| **Second step** | The extra check after the password when signing in. |
| **Simulator** | A pretend phone company, used to test calls and texts before real lines. |
| **Client** | Someone the agency calls for, who sees only what is shared with them. |

More words are in the [full word list](../in-depth/glossary.md).

---

## Questions people ask

**Do I need a phone?**
No. You call through the computer, with a headset.

**Can I use my own lists?**
Yes. Any CSV or Excel file, from anywhere.

**Will Caller Whale find phone numbers for my list?**
Not yet. It checks and ranks the numbers your list already has. Finding new numbers is planned.

**Can two callers end up calling the same person?**
No. Every lead has one owner, and repeats are merged when a list comes in.

**What if someone says "don't call me again"?**
The caller picks "Do not call", and the number is blocked for the whole agency at once.

**Can my client see everything?**
No. A client sees only what you choose to share.

**Can my callers copy my leads?**
Callers see hidden numbers unless you allow full ones, they cannot export, and every lead they open is recorded.

**Does it work on a Mac or a phone?**
The web app runs in any browser, including on a Mac. The Mac desktop app and the mobile app are planned.

**Is it live?**
No. Nothing is finished or launched yet: the apps, the website and every part are still being built. Calls and texts are
tested with a simulator, not real phone lines, and payments are not open.

**How do I join?**
Not yet. Caller Whale is not open to customers.
