# How Caller Whale works

The whole product on one page: the path a lead takes, from a list someone brings in to a deal or a closed lead. Simple words
only; each step links to the page that explains it in detail.

**State (2026-11-29):** describes the product as designed. Some steps are not finished yet; [what works today](../detailed/status.md) says
which.

## The path of a lead

```mermaid
flowchart TD
    A["Step 1: Bring in a list"] --> B["Step 2: Clean it and<br/>check the numbers"]
    B --> C["Step 3: Share out<br/>the leads"]
    C --> D["Step 4: Call or text"]
    D --> E["Step 5: Write down<br/>what happened"]
    E --> F{"What next?"}
    F -->|"Call back later"| D
    F -->|"Ready for a closer"| G["Step 6: Hand off<br/>or book a meeting"]
    F -->|"Not interested /<br/>do not call"| H["Closed"]
    G --> I["Step 7: Deal"]
    I -->|"Won or lost"| H
```

## The seven steps

1. **Bring in a list.** A researcher or the owner uploads a list: a county export, a PropStream file, any CSV or Excel file. Caller
   Whale asks what each column is (name, phone, address...) and keeps the original file untouched.
   → [Lists and importing](../detailed/lists-and-importing.md)

2. **Clean it and check the numbers.** Repeats are found and merged, made-up numbers are dropped, the best number to call is put
   first, and numbers on do-not-call lists are blocked.
   → [Skip tracing](../detailed/skip-tracing.md)

3. **Share out the leads.** The manager gives leads to teams and callers, or lets callers claim them from the team's pool. Every
   lead has one owner.
   → [CRM](../detailed/crm.md)

4. **Call or text.** The caller works down their leads from inside the app: click to call, or let the dialer call the next lead
   by itself. Texts sit in the same place.
   → [Dialer and SMS](../detailed/dialer-and-sms.md)

5. **Write down what happened.** One click for the result (no answer, call back, not interested, do not call, transfer), a note,
   and the next step with a date. The call itself is saved on the lead.
   → [CRM](../detailed/crm.md)

6. **Hand off or book a meeting.** When a lead is ready, the caller hands it to a closer, or books a time in the closer's
   calendar. The closer sees everything that was said before.
   → [CRM](../detailed/crm.md)

7. **Deal.** The closer moves the deal through its stages until it is won or lost. A won deal credits the caller and the closer.
   → [CRM](../detailed/crm.md)

## Around the path

These are not steps, but they keep the steps working:

| What | What it does | Read |
| --- | --- | --- |
| Team chat | The team talks beside the leads. | [Team chat and inbox](../detailed/team-chat-and-inbox.md) |
| The manager's view | Who is calling now, what is overdue, today's numbers, weekly reports. | [CRM](../detailed/crm.md) |
| Calling rules | Do-not-call lists, consent to text, calling hours. Built into the product, not left to the caller. | [Dialer and SMS](../detailed/dialer-and-sms.md) |
| Safety | Two-step sign-in, roles, masked numbers, a record of who opened what. | [Accounts, security and billing](../detailed/accounts-security-billing.md) |

## Who does which step

| Step | Usually done by |
| --- | --- |
| 1. Bring in a list, 2. Clean it | Researcher, or the owner |
| 3. Share out the leads | Manager (team lead) or the owner |
| 4. Call or text, 5. Write it down | Caller |
| 6. Hand off or book | Caller |
| 7. Deal | Closer |

A solo operator does all seven. [A day with Caller Whale](../detailed/roles.md) walks through each person's day.

The same path, drawn in more detail, is in [the flow charts](../../flow-charts/README.md).
