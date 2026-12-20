# To review

The newest work that is in the code and **has not been reviewed by a person**. Merged means its automatic tests passed, nothing more.
When a part is reviewed, write the review in this folder and take its line out of here. Older work that also waits is in
[where each part stands](../../1-product/what-it-is/in-depth/status.md) and marked `built` in the [task lists](../tasks/README.md).

## Calling

| Part | Pull requests | What to look at |
| --- | --- | --- |
| Calls screen through the dialer, and Option B | [#178](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/178) | Calls on the simulator; a call ended early; a lost answer; that Option B can only reach the team's phones |
| Phone panel, Call button, live board, the caller's audio | [#231](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/231) | Needs its address first ([owner settings](../owner-settings.md)); listen, whisper, take over |
| SIP logins, legs, transfers, codes and the webhook handler | older work, and [#231](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/231) | Real voice both ways; a closed browser; a transfer abroad; a removed person's login; a forged or repeated webhook |
| Hours in the lead's own time zone | [#226](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/226) | The area codes against a trusted list; area codes in two zones; moved numbers |
| Calling rules by area code | [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240) | The lawyer's list; that an empty list changes nothing |
| Stops, caps, closed countries, refused texts | [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239) | That a stop works at once; texts stopped by mistake |

## Managers

| Part | Pull requests | What to look at |
| --- | --- | --- |
| Goals | [#227](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/227) | Who may set what; the numbers against the reports |
| QA scorecards | [#229](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/229) | Who sees whose reviews; recordings that no longer play |
| Team page tabs: Activity, Goals, Call quality, Time & shifts | [#753](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/753), [#754](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/754), [#755](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/755) | Each tab's sections; the live board against a real phone service; editing and removing goals; editing a scorecard does not change past reviews |
| Calls page and Leads page | [#756](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/756), [#757](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/757) | The due-callback marker against the real time; the phone quality and callback-due filters (only where the device holds every lead); a live call with the grouped outcomes |
| Give leads | [#748](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/748), [#750](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/750), [#751](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/751) | Taking leads back; random picks and restarting a run; that the pool and the holder are refused |
| Shifts, attendance, timesheets | [#230](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/230) | Worked time, late and absent. The 12-hour cap is replaced by the shift indicator and Meeting (D406, [dialing style](../plans/in-depth/calls-and-texts/02-dialing-style.md#3-shift-break-and-meeting-d406)), not built. Pay may depend on it: ask the lawyer |

## Invitations and access

| Part | Pull requests | What to look at |
| --- | --- | --- |
| Invitation links, open links, names, card, withdrawing | [#197](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/197), [#200](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/200), [#203](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/203), [#205](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/205), [#207](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/207), [#209](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/209), [#219](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/219), [#220](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/220) | Every state of the page signed in; a guessed link name; a forwarded link |
| Access history, end dates, requests, check-up | [#222](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/222), [#223](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/223), [#224](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/224), [#225](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/225) | That access really ends; what each role sees |
| Support and Viewer, second approval | [#235](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/235), [#236](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/236), [#241](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/241) | That Viewer can change nothing; that nobody approves their own request |

## The staff dashboard

| Part | Pull requests | What to look at |
| --- | --- | --- |
| Reviews, agencies, search, switches, announcements, agency numbers | [#232](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/232), [#233](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/233), [#237](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/237), [#238](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/238) | Who can open each page; what is recorded |
| People, legal hold, traceback, staff work, health, usage and money, heartbeats | [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239) | Disabling an account; the money numbers against billing; legal hold on every way of deleting |
| Bulk changes, surveys, help editor, drafted replies, practice agencies | [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240) | What is sent to the AI; emails that go out by themselves |
| Monitoring screens | [#242](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/242) | Against the real Prometheus and Loki: only tried with made-up data |
| Members page, person notes, support actions | [#752](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/752) | Every filter against the real member list; that each role sees only what it may do; the confirmation and reset emails |
| Costs and income: debts | [#747](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/747) | A debt paid in several currencies; that payments never change "Left"; who can see it |

## Questions found while writing this

1. **Two ways to call.** The Calls screen and the phone panel use different settings and different code. [Decided](../plans/in-depth/calls-and-texts/01-how-a-caller-calls.md): both screens, one phone underneath. ([TEL-32](../tasks/engineering/in-depth/calls-and-texts.md))
2. **Two ways to score a call.** Call reviews (1 to 5) and QA scorecards (points) both exist. Decided: keep both (D426). A call review checks the script was followed; a scorecard checks what the team expects. ([CRM-49](../tasks/engineering/in-depth/crm-backend.md))
3. **An incoming call nobody takes is logged as Reached.** The dialer answers every incoming call itself, and an answered incoming call is logged as Reached, voicemail included (`calls.go`, `outcome.go`). Decided: nobody taking it means voicemail and a callback task within the hour (D400, [how a caller calls](../plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#8-after-somebody-else-takes-it-or-nobody-does-d400)). ([TEL-42](../tasks/engineering/in-depth/calls-and-texts.md))
4. **An incoming call rings one person only.** When they do not pick up, nobody else is rung. [Decided](../plans/in-depth/calls-and-texts/01-how-a-caller-calls.md): then everyone on the number at once. ([TEL-33](../tasks/engineering/in-depth/calls-and-texts.md))
5. **The privacy notice** still says to confirm how long contact form messages are kept; the code keeps them 180 days. ([LAW-23](../tasks/company/in-depth/legal.md))
6. **Tasks in an earlier phase that need a later one.** TEL-06 (phase 1) needs TEL-05 (4), AI-08 (1) and AI-10 (2) need AI-07 (4), CRM-17 (1) needs LAW-17 (6), WEB-34 (3) needs DAT-12 (6). Move the phase, or drop the need? ([DOC-09](../tasks/product/in-depth/docs.md))
7. **A transfer can go anywhere.** An agent can transfer their own call to any phone number or any SIP address: the allowed countries and the block list are not checked. That can cost money. ([TEL-37](../tasks/engineering/in-depth/calls-and-texts.md))
8. **A SIP login outlives its person.** Nothing in the phone service ends it when someone is disabled or removed. ([TEL-39](../tasks/engineering/in-depth/calls-and-texts.md))
9. **"Available" does not mean connected.** A lead can be put through to a browser phone that is closed. Decided: a person's calls are active in one place at a time, which must be connected (D393, [how a caller calls](../plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#1-one-person-one-active-place-d393)). ([TEL-38](../tasks/engineering/in-depth/calls-and-texts.md))
10. **The browser phone answers anything for two minutes after a call is placed**, so another lead calling in could be answered by itself. ([TEL-40](../tasks/engineering/in-depth/calls-and-texts.md))
11. **Machine detection that is not sure** connects nobody and hangs up on nobody. What should happen? ([TEL-43](../tasks/engineering/in-depth/calls-and-texts.md))
12. **An answered call with no caller.** When a person answers and the caller's browser phone does not pick up, the lead hears nobody. That is an abandoned call. ([TEL-44](../tasks/engineering/in-depth/calls-and-texts.md))
13. **A scheduled text sent late** does not check the hours again. ([TEL-45](../tasks/engineering/in-depth/calls-and-texts.md))
14. **Server addresses and security notes** are in the public old docs. ([SEC-16](../tasks/engineering/in-depth/security.md))
