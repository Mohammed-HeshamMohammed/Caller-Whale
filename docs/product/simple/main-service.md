# The main service: dialer, auto dialing and SMS

Calling and texting leads from inside Caller Whale. This is the part people pay for; everything else in the product is there to
make the calling better.

## What it does

| Feature | What it means | State (2026-11-29) |
| --- | --- | --- |
| **Click to call** | Call a lead from the app, on the desktop or the web app. No phone or other app needed. | Built on the server, tried with the simulator. The Calls screen still shows its demo. |
| **Auto dialing** | The next lead is called as soon as a call ends, down a list or a queue. | Built on the server, tried with the simulator. |
| **Several lines at once** | A caller dials a few numbers together and is connected to the first person who answers. | Planned. |
| **Texts (SMS)** | Send and receive texts with a lead, kept beside the lead's calls and notes. | Built on the server, tried with the simulator. |
| **Call log and results** | Every call is saved on the lead: when, who called, how long, and what happened. | Works. |
| **Recording, voicemail drops and machine detection** | Calls can be recorded, a recorded voicemail can be left in one click, and answering machines are detected so callers only talk to people. | Built on the server, tried with the simulator. |
| **Live captions and call help** | The call is written out as it happens, and the AI can suggest what to say next. | Built; the agency owner switches it on or off. |
| **Local numbers** | Each team picks its own phone numbers, so leads see a number from their area. | Built on the server, tried with the simulator. |

## How it is built

Calls and texts go through **Telnyx**, the first phone carrier. A second carrier (Twilio) has a place kept for it but is not built.
Each customer gets its own numbers and settings.

Calling rules are part of the product, not left to the caller:

- **Do-not-call:** a number marked do-not-call is blocked for the whole agency, and the dialer will not call it. Works.
- **Consent to text:** a list or a website form must carry the lead's consent before texts go out. Works.
- **Contact hours:** calls and texts only between 8:00 and 21:00 in the agency's time zone. Built.
- **The lead's own time zone and state rules**, checked before each call: planned.

**State (2026-11-29):** built and tested against a simulator of Telnyx. Not live with real calls yet. The details and what is
left are in [Dialer and SMS](../detailed/dialer-and-sms.md).
