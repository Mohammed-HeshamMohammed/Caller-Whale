# Calls and texts at a glance

**31 not built, 15 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Calls and texts
    "Not built" : 31
    "Built, to review" : 15
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 17
    bar [1, 6, 4, 15, 2, 0, 3]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    TEL-16 Click to call and auto dialing, tried with the simulator
    TEL-17 Machine detection, voicemail drops and recording with its spoken notice
    TEL-18 Listen, whisper, take over and transfer
    TEL-19 Incoming calls: the lead's agent, then free agents, then team leads, then voicemail
    TEL-20 Texts
    TEL-21 Consent to text, contact hours, carrier registration and texting standing
    TEL-22 Budgets: every call and text checked with billing before it goes and charged after
    TEL-23 Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts
    TEL-24 The built-in Telnyx simulator, with the scenario tests every call plays
    TEL-07 Each lead's own time zone for calling hours and scheduled texts
    TEL-15 Wire the CRM's Calls screen to the dialer, so a click calls through it
    TEL-28 The caller's browser phone joined to an outgoing call when a person answers
    TEL-29 Texts stopped before they go link shorteners, refused topics, requests for secrets
    TEL-34 SIP logins and short-lived tokens for the browser phone
    TEL-35 The carrier's webhook handler
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#DB2777', 'pie3': '#0D9488', 'pie4': '#9333EA'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 19
    "Rana" : 8
    "Ahmed" : 2
    "Reem" : 2
```

## Left (1 of 4)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-05 Move the dialer from simulate mode to real calls, one test agency first
      TEL-06 Split traffic from dialer-sms onto the six telnyx- containers
      TEL-08 Number checks and number health
      TEL-11 Budgets for bulk texts
      TEL-25 Several lines at once, keeping dropped calls under 3%
      TEL-26 A second carrier Twilio; the place for it is kept in the code
      TEL-27 Texts with leads in the Inbox, beside the team's chats
      TEL-30 The phone service keeps its own copy of recordings, so older calls can still be played
      TEL-31 A guard against the same call placed twice a lost answer, two tabs
      TEL-32 One way to call from the CRM
```

## Left (2 of 4)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-33 An incoming call rings the next available person when the first one does not pick up
      TEL-37 Limit where a call may be transferred
      TEL-38 Ring only people whose browser phone is connected
      TEL-39 A SIP login ends when its person is disabled, removed or loses the calling role
      TEL-41 Our own SIP server
      TEL-42 Fix
      TEL-43 Fix
      TEL-44 Fix
      TEL-45 Fix
    Rana
      TEL-01 Learn the Telnyx setup as it runs today
```

## Left (3 of 4)

```mermaid
mindmap
  root((Left))
    Rana
      TEL-02 Open the real Telnyx account in the company's name and start 10DLC brand registration
      TEL-03 Decide who registers with the carriers
      TEL-04 10DLC campaign per agency, with the lawyer's wording
      TEL-10 Tune complaint and opt-out rate limits with real traffic
      TEL-12 Opt-out and consent rules for texts
      TEL-36 Make the credential SIP connection at Telnyx and set it
      TEL-46 Check the area code and time zone table against the official list
    Ahmed
      TEL-09 Captions on incoming calls; the agent's own words in captions; Spanish
      TEL-13 The AI reading replies and captions for opt-outs today: word rules
    Reem
      TEL-14 Test the microphone and browser calling inside the desktop app's window
```

## Left (4 of 4)

```mermaid
mindmap
  root((Left))
    Reem
      TEL-40 The browser phone answers by itself only the leg it expects
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_02["BIZ-02<br/>Register the US company..."]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    BIZ_02 --> TEL_02
    TEL_02 --> TEL_04
    LAW_10 --> TEL_04
    TEL_02 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    SEC_03["SEC-03<br/>Review the dialer before..."]
    TEL_36["TEL-36<br/>Make the credential SIP..."]
    TEL_37["TEL-37<br/>Limit where a call may be..."]
    TEL_38["TEL-38<br/>Ring only people whose..."]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    SEC_03 --> TEL_05
    TEL_36 --> TEL_05
    TEL_37 --> TEL_05
    TEL_38 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_39["TEL-39<br/>A SIP login ends when its..."]
    TEL_40["TEL-40<br/>The browser phone answers..."]
    TEL_42["TEL-42<br/>Fix"]
    TEL_43["TEL-43<br/>Fix"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_39 --> TEL_05
    TEL_40 --> TEL_05
    TEL_42 --> TEL_05
    TEL_43 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_44["TEL-44<br/>Fix"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_06["TEL-06<br/>Split traffic from..."]
    TEL_10["TEL-10<br/>Tune complaint and..."]
    TEL_25["TEL-25<br/>Several lines at once"]
    TEL_44 --> TEL_05
    TEL_05 --> TEL_06
    TEL_05 --> TEL_10
    TEL_05 --> TEL_25
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_26["TEL-26<br/>A second carrier (Twilio)"]
    TEL_36["TEL-36<br/>Make the credential SIP..."]
    TEL_41["TEL-41<br/>Our own SIP server"]
    TEL_05 --> TEL_26
    TEL_02 --> TEL_36
    TEL_26 --> TEL_41
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_09["LAW-09<br/>The opt-out word list for..."]
    TEL_12["TEL-12<br/>Opt-out and consent rules..."]
    TEL_13["TEL-13<br/>The AI reading replies..."]
    LAW_09 --> TEL_12
    TEL_12 --> TEL_13
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    WEB_04["WEB-04<br/>Lead threads"]
    TEL_27["TEL-27<br/>Texts with leads in the..."]
    WEB_04 --> TEL_27
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Calls and texts](../in-depth/calls-and-texts.md).
