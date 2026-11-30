# Lists and importing

How a list of leads gets into Caller Whale: upload, say what each column is, tidy, find repeats, merge into leads.

**State:** in progress, not finished, in the desktop and web apps. Code: `services/importing-lists` (takes the upload),
`services/importing-worker` (reads and cleans it), `services/crm-core` (turns rows into leads).

## In pictures

### A list, from file to leads

```mermaid
flowchart TB
    A["Upload a CSV or Excel file<br/>sent in small checked pieces"] --> Q{"Readable?"}
    Q -->|"No"| X["❌ Failed, with the reason"]
    Q -->|"Yes"| B["Say what each column is<br/>Caller Whale guesses, the person confirms"]
    B --> C["Read again: only the kept<br/>columns are stored, already tidied"]
    C --> D{"Same lead?"}
    D -->|"Surely"| E["Merged"]
    D -->|"Maybe"| F["The person decides,<br/>side by side"]
    D -->|"Another team holds it"| G["Waits: the owner or<br/>an admin decides"]
    D -->|"No"| H["A new lead"]
    E & F & G & H --> P["✅ Leads ready in the team,<br/>unassigned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class G wait
    class X stop
    class Q,D ask
```

### What happens to the rows

```mermaid
mindmap
  root((The rows))
    Tidy phones
      Made-up numbers left out
      Type from the heading
    Best number first
      Mobile
      then landline
      then VoIP
    Two owners in one cell
      John and Mary Smith become two owners
    Repeats
      Same name and phone, email or address
      Street equals St
    Do-not-call
      Blocked numbers come in blocked
```

### Safe by design

```mermaid
flowchart TB
    U["Upload"] --> O["Original file kept<br/>30 days, never changed"] --> OD["Then deleted"]
    U --> X["Unkept columns<br/>never stored"]
    U --> R{"Undo it?"}
    R -->|"Within 24 hours,<br/>nobody worked it"| RU["✅ Removed in one go"]
    R -->|"Later, or worked"| RN["Lead by lead"]
    U --> C{"Consent to text<br/>for the list?"}
    C -->|"Yes"| CY["Calls and texts"]
    C -->|"No"| CN["Calls only"]
    U --> A{"A client who<br/>approves lists?"}
    A -->|"Yes"| AY["Nobody calls until<br/>they approve"]
    A -->|"No"| AN["Ready to work"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class RU good
    class AY wait
    class R,C,A ask
```

## What a person does

1. **Upload.** Pick a file: CSV or Excel, from a county, PropStream, another dialer, anywhere. Big files are sent in small checked
   pieces, so a dropped connection carries on where it stopped.
2. **Say what each column is.** Caller Whale reads the file once without storing it, shows each column with a sample, and guesses
   what it is (owner name, mobile, landline, email, property address...). The person confirms or changes the guesses. Empty
   columns and columns about relatives ("Relative 3 MOBILE 2") are not offered.
3. **Wait a moment.** Caller Whale reads the file again and stores only the columns that were kept, already tidied.
4. **Decide on repeats.** Rows that are clearly the same lead are merged. Rows that might be the same are shown side by side for
   the person to decide.
5. **Work the leads.** The new leads appear in the team the list went to, unassigned, ready to be shared out.

## What Caller Whale does with the rows

| Step | What happens |
| --- | --- |
| **Tidy phones** | Made-up numbers and area codes that do not exist are left out. Each number gets its type when the heading says it ("Owner MOBILE 1"). |
| **Best number first** | A lead gets the best phone to call first: a mobile before a landline before an internet (VoIP) number. Every other phone and email stays on the lead. |
| **Two owners in one cell** | "John & Mary Smith" becomes two owners of one lead. |
| **Repeats** | A lead is an owner and a property. The same name with the same phone, email or address is a repeat, unless the rows are for different properties. Nearly the same names are asked about. "Street" and "St", "North" and "N" are the same address. |
| **Another team's lead** | A row that matches a lead another team already holds does not change that lead. It waits, and the owner or an admin decides: keep theirs, keep both, or move it here. |
| **Do-not-call** | A number already blocked in the agency comes in blocked. |

## Safe by design

- **The original is never changed.** The uploaded file is kept for 30 days, then deleted. The screens say until when.
- **Undo a fresh import.** Within 24 hours, an import nobody has worked yet can be removed in one go by whoever imported it, a
  team lead, an admin or the owner.
- **Columns that were not kept are not stored at all.**
- **Consent to text** can be recorded for the whole list while importing. Without it, the list's leads are called but not texted.
- **Client approval.** A list for a client who wants to approve lists first is not called or texted until the client says yes.

## The older Lists desktop app

`apps/lists-desktop` is the first Caller Whale app: lists, areas and skip tracing on one computer, in a project folder. Its
[README](../../../../apps/lists-desktop/README.md) has the full detail. It also combines lists, never adds the same list twice and
shows property pictures and FEMA flood zones. The main CRM app took over importing; skip tracing still runs from this engine.

## Diagram

[A list import, step by step](../../flow-charts/in-depth/list-import.md).
