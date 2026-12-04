# Tech research topics

What to research about the technology behind Caller Whale and the market around it: 20 topics in 6 groups, each with the
questions that need answering. Law, compliance and company setup are not here.

Each topic becomes its own research page in this folder when it is researched: the question, what was found with its source
and date, and what it means for the decision.

## The groups

```mermaid
mindmap
  root((Tech research))
    How calls work
      VoIP in dialers
      PBX
      Self-hosted telephony
      Call routing and queues
      Scaling the voice side
    Dialing features
      Dialer types
      Answering-machine detection and voicemail drop
      Desktop and mobile softphones
    Numbers and getting answered
      Phone numbers and caller ID
      Number reputation
      SMS tech
    Providers and reliability
      Telephony providers
      Call quality monitoring
      Security of the phone system
    AI on calls
      Recording, transcription and AI
      Voice AI agents
    Market and competitors
      Competitors
      Pricing models
      Lead data sources
      CRM integrations
```

**Start with:** dialer types, telephony providers, phone numbers and caller ID, competitors, answering-machine detection and
number reputation. They decide whether calls connect, which is what customers pay for.

| Group | Topics |
| --- | --- |
| [How calls work](#1-how-calls-work) | [VoIP in dialers](#voip-in-dialers), [PBX](#pbx), [Self-hosted telephony](#self-hosted-telephony), [Call routing and queues](#call-routing-and-queues), [Scaling the voice side](#scaling-the-voice-side) |
| [Dialing features](#2-dialing-features) | [Dialer types](#dialer-types), [Answering-machine detection and voicemail drop](#answering-machine-detection-and-voicemail-drop), [Desktop and mobile softphones](#desktop-and-mobile-softphones) |
| [Numbers and getting answered](#3-numbers-and-getting-answered) | [Phone numbers and caller ID](#phone-numbers-and-caller-id), [Number reputation](#number-reputation), [SMS tech](#sms-tech) |
| [Providers and reliability](#4-providers-and-reliability) | [Telephony providers](#telephony-providers), [Call quality monitoring](#call-quality-monitoring), [Security of the phone system](#security-of-the-phone-system) |
| [AI on calls](#5-ai-on-calls) | [Recording, transcription and AI](#recording-transcription-and-ai), [Voice AI agents](#voice-ai-agents) |
| [Market and competitors](#6-market-and-competitors) | [Competitors](#competitors), [Pricing models](#pricing-models), [Lead data sources](#lead-data-sources), [CRM integrations](#crm-integrations) |

---

## 1. How calls work

### VoIP in dialers

- How a call travels: SIP sets it up, RTP carries the voice, WebRTC in the browser
- Codecs (Opus, G.711, G.722): sound quality against bandwidth
- Jitter, latency and packet loss: the limits where a call starts to sound bad
- Calls through firewalls and home routers (NAT, STUN, TURN)
- Echo cancellation and noise suppression

### PBX

- A cloud PBX against our own, and whether one is needed at all
- Call transfer: warm (talk first) and cold (pass straight on)
- IVR menus ("press 1 for…")
- Ring groups and hunt groups
- Voicemail, voicemail to text, greetings
- Call park, hold music, conference calls

### Self-hosted telephony

- FreeSWITCH, Asterisk and Kamailio: what each is for
- Monthly cost: self-hosted against a provider charging per minute
- The skills and time it takes to run
- What a carrier is still needed for (numbers, reaching the phone networks)
- At what call volume it starts to pay off

### Call routing and queues

- Round-robin, skills-based and availability-based routing
- When no one answers: overflow, voicemail, callback
- Sending calls on to an agent's own cell phone
- Business hours and after hours
- How other dialers handle a lead calling back

### Scaling the voice side

- Calls at once per server: media servers, WebSockets
- What breaks first as traffic grows
- Load testing tools for voice (SIPp and others)
- Cost per 100 more seats
- How competitors scale

## 2. Dialing features

### Dialer types

- Preview, power, progressive, predictive and parallel dialing: how each works
- Calls per hour for each
- Abandoned calls (answered with no agent free) and how to keep them low
- Which types real-estate teams actually use
- The tech each needs (line counts, connecting an answered call fast)

### Answering-machine detection and voicemail drop

- How detection works: beep detection, voice patterns, AI
- Accuracy and time to decide, provider by provider
- Cost per call
- Voicemail drop: recorded messages, timed to the beep
- Dead air (the gap after "hello") and how it costs answers

### Desktop and mobile softphones

- Electron or native for calling on the desktop
- iOS CallKit and Android ConnectionService
- Push alerts for incoming calls while the app is closed
- Calls that keep going in the background and with the screen locked
- Headsets, Bluetooth, switching audio devices

## 3. Numbers and getting answered

### Phone numbers and caller ID

- Local presence: calling from the lead's own area code
- STIR/SHAKEN: the A, B and C levels and how to get A
- Number rotation: how many calls a number can safely make a day
- Buying numbers: cost, which area codes are available, how fast they are ready
- Moving numbers between providers (porting)

### Number reputation

- How the networks label calls "Spam Likely" (Hiya, First Orion, TNS)
- The Free Caller Registry and registering our numbers
- CNAM: a business name on the caller ID
- Branded caller ID (logo and reason for calling) and its cost
- Checking and repairing a flagged number

### SMS tech

- 10DLC, toll-free and short codes: speed, cost, sending limits
- Delivery rates and why texts get filtered
- MMS (pictures): support and cost
- Delivery reports and what they really say
- Message length, emoji and special characters, and how they change the cost

## 4. Providers and reliability

### Telephony providers

- Telnyx, Twilio, Plivo, Bandwidth and SignalWire
- Price per minute (out and in), per text, per number
- Call quality and network coverage
- How good each API is, and its WebRTC SDK
- Support and uptime record
- Lock-in: how hard it is to leave

### Call quality monitoring

- MOS score, packet loss and jitter for each call
- Tools: the provider's dashboards or our own (Homer, VoIPmonitor)
- Seeing a carrier problem early
- Switching to a backup provider by itself
- Alerts when quality drops

### Security of the phone system

- Toll fraud: what it is, with real cost examples
- SIP attacks and password guessing
- Spending limits and blocking calls to costly countries
- Keeping SIP credentials safe
- What providers protect against, and what is left to us

## 5. AI on calls

### Recording, transcription and AI

- Speech to text (Deepgram, AssemblyAI, Whisper, the provider's own): accuracy, speed, cost
- Live captions against transcripts after the call
- AI call summaries and next steps
- AI coaching: talk-time ratio, objections, scoring
- Spanish
- Recording storage: size and cost

### Voice AI agents

- Retell, Vapi, Bland and Telnyx AI
- Cost per minute
- How long the AI takes to answer, and how natural it sounds
- What they do in real estate: qualifying leads, booking appointments
- What competitors already offer

## 6. Market and competitors

### Competitors

- The list: Mojo, Vulcan7, REDX, BatchDialer, Readymode, CallTools, Follow Up Boss, kvCORE
- Their features side by side
- What users complain about (reviews on G2, Capterra, Reddit)
- Their dialer tech and speed
- Where Caller Whale can win

### Pricing models

- Per seat, per minute, unlimited plans
- What costs extra: numbers, texts, recordings, add-ons
- Free trials and contracts
- Why customers leave: price, call quality, being flagged as spam
- The price that fits Caller Whale

### Lead data sources

- Expireds, FSBOs, pre-foreclosures, absentee owners
- Skip-tracing providers: cost per record, accuracy
- List providers (REDX, Landvoice, Vulcan7's data)
- How competitors bring lists in: built in or uploaded files
- Cleaning the data: duplicates, wrong numbers, landline or mobile

### CRM integrations

- Follow Up Boss, kvCORE, Sierra and Lofty: what each one's API allows
- Which integrations customers expect on day one
- Zapier and webhooks for everything else
- Two-way sync: no duplicates, and which side wins
- What competitors connect to
