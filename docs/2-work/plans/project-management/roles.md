# Roles

**Who is on the team, what each person owns, and who does what. R does the work, A answers for it, C is asked first, I is told.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The team

| Person | Role | Owns |
| --- | --- | --- |
| Mohammed | Founder · CEO | All Go code, architecture, production approval; the company, EIN and bank; legal and compliance, with the lawyer; carriers, the Telnyx account, 10DLC, numbers and SIP setup |
| Ahmed | Co-lead with Mohammed · strongest in AI, agentic, CNN | Directs the engineers and builds with them; the customer demo; the dialer security review; checks Reem's pull requests; AI and agentic work, AI prompts; specs and the API contract |
| Magdy | Co-founder · COO | Leads engineering day to day; merges pull requests; the servers |
| Reem | Lead developer · eager to learn | The CRM and website front ends; learning Go; data quality, pre-merge checks, second reviewer on Go pull requests, browser tests |
| Rana | Tech researcher | Research on the tech only: carriers, Telnyx, numbers and SIP, and the tools the product is built on. Nothing else: no legal, business or other work |
| JooJoo | CRO | Sales, demos, first-line support |
| Geeha | Mobile | The mobile app |
| Joe | Security | Security: reviews, hardening and the security task list |

## Who owns what

```mermaid
mindmap
  root((The team))
    Mohammed, CEO
      All Go code
      Architecture
      Production approval
      Company, EIN, bank
      Legal and compliance
      Carriers, Telnyx, 10DLC, SIP
    Ahmed, co-lead
      Directs the engineers
      Customer demo
      Dialer security review
      AI, agentic, prompts
      Specs and API contract
    Magdy, COO
      Engineering day to day
      Merges pull requests
      Servers
    Reem, lead developer
      CRM and website screens
      Data quality
      Pre-merge checks, browser tests
    Rana, tech researcher
      Research on the tech only
    JooJoo, CRO
      Sales and demos
      First-line support
    Geeha
      Mobile app
    Joe
      Security
```

## How a change reaches the customers

```mermaid
flowchart LR
    B["Built<br/>(Reem, Geeha, Mohammed)"] --> C{{"Pre-merge checks<br/>Reem"}}
    C -->|"fail"| B
    C -->|"pass"| R{{"Review<br/>Ahmed checks Reem's work;<br/>Reem second on Go"}}
    R -->|"changes asked"| B
    R -->|"approved"| M["Merged<br/>Magdy"]
    M --> P{{"Production approval<br/>Mohammed"}}
    P -->|"rejected"| B
    P -->|"approved"| S(("Live on the servers<br/>Magdy"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    class C,R,P ask
    class S good
```

Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.

## The RACI chart

| Work | Mohammed | Ahmed | Magdy | Reem | Rana | JooJoo | Geeha | Joe | Lawyer |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Open decisions | **A, R** | C | C | | | | | | |
| Server features (Go) and architecture | **A, R** | C | I | C | | | | | |
| CRM screens and the website | I | **A** | C | **R** | | | | | |
| Mobile app | I | C | **A** | | | | **R** | | |
| AI, agentic work and prompts | C | **A, R** | | | | | | | |
| Specs and the API contract | C | **A, R** | | C | | | | | |
| Carriers, Telnyx, 10DLC, numbers, SIP | **A, R** | | | | | | | | C |
| Terms, privacy, compliance | **A** | | | | | | | | **R** |
| Tech research | | | | | **A, R** | | | | |
| Security review | I | C | | | | | | **A, R** | |
| Dialer security review | I | **A, R** | | | | | | R | |
| Data quality | C | | | **A, R** | | | | | |
| Pre-merge checks and browser tests | | C | C | **A, R** | | | | | |
| Merging pull requests | | C | **A, R** | R | | | | | |
| Servers | C | | **A, R** | | | | | | |
| Customer demo | I | **A, R** | | | | R | | | |
| Sales and first-line support | I | C | | | | **A, R** | | | |
| Company, EIN and bank | **A, R** | | | | | | | | |
| Pilot | **A** | R | R | R | | R | | | |
| Go / no-go | **A, R** | C | C | C | | C | | C | C |
| Release and publish | **A** (production approval) | | **R** | | | | | | |

One person answers (A) for each row. **Rana does only research, and only on the tech**: carriers, Telnyx, numbers and SIP, and the tools the product is built on. She does no legal, business or other work that is not tech, and she works on her own: she is not paired with anyone, and she is on no other row. The topics are on [tech research topics](../../research/tech-research-topics.md).
