# A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## May it be sent?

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

## When it goes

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

## A reply comes in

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

## Who sends in a thread

One person sends in each lead's thread: the lead's caller. A team lead, deputy, admin or the owner can take it over, hand it back,
or be asked to hand it back. Internal notes in the thread are never sent to the lead.
