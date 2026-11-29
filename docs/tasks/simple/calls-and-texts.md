# Calls and texts, simply

**18 left, 9 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#D97706', 'pie3': '#16A34A'}}}%%
pie showData
    title Calls and texts
    "Left" : 17
    "Being worked on" : 1
    "Done" : 9
```

## Done

```mermaid
mindmap
  root((Done))
    TEL-16 Click to call and auto dialing
    TEL-17 Machine detection
    TEL-18 Listen, whisper, take over and transfer
    TEL-19 Incoming calls
    TEL-20 Texts
    TEL-21 Consent to text
    TEL-22 Budgets
    TEL-23 Opt-outs by word rules
    TEL-24 The built-in Telnyx simulator
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    TEL-01 Learn the Telnyx setup as it runs today
    TEL-02 Open the real Telnyx account in the...
    TEL-03 Decide who registers with the carriers
    TEL-04 10DLC campaign per agency
    TEL-05 Move the dialer from simulate mode to...
    TEL-06 Split traffic from dialer-sms onto the...
    TEL-07 Each lead's own time zone for calling...
    TEL-08 Number checks and number health
    TEL-09 Captions on incoming calls
    TEL-10 Tune complaint and opt-out rate limits...
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    TEL-11 Budgets for bulk texts
    TEL-12 Opt-out and consent rules for texts
    TEL-13 The AI reading replies and captions for...
    TEL-14 Test the microphone and browser calling...
    TEL-15 Wire the CRM's Calls screen to the... - Ahmed, in review
    TEL-25 Several lines at once
    TEL-26 A second carrier Twilio
    TEL-27 Texts with leads in the Inbox
```

## What has to come first

An arrow means the first task must be done before the next.

```mermaid
flowchart LR
    BIZ_02["BIZ-02<br/>Register the US company..."]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    SEC_03["SEC-03<br/>Review the dialer before..."]
    TEL_06["TEL-06<br/>Split traffic from..."]
    TEL_10["TEL-10<br/>Tune complaint and..."]
    TEL_25["TEL-25<br/>Several lines at once"]
    TEL_26["TEL-26<br/>A second carrier (Twilio)"]
    BIZ_02 --> TEL_02
    TEL_02 --> TEL_04
    LAW_10 --> TEL_04
    TEL_02 --> TEL_05
    SEC_03 --> TEL_05
    TEL_05 --> TEL_06
    TEL_05 --> TEL_10
    TEL_05 --> TEL_25
    TEL_05 --> TEL_26
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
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
```

```mermaid
flowchart LR
    WEB_04["WEB-04<br/>Lead threads"]
    TEL_27["TEL-27<br/>Texts with leads in the..."]
    WEB_04 --> TEL_27
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Calls and texts](../detailed/calls-and-texts.md).
