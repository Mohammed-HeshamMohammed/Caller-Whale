# Work breakdown

**The whole project as a tree: workstreams, then the pieces of work in each.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Building it

```mermaid
mindmap
  root((Building it))
    Server
      People, teams, chats, clients
      Messaging, texting, calling
      Repository moves 48 to 54
      Billing and monitoring
    Screens
      CRM screens on the server
      Desktop app
      Website rebuild
    Outside setup
      Telnyx account
      Carrier registration
      DNS and hosting
      Code signing
```

## Around it

```mermaid
mindmap
  root((Around it))
    Legal
      Terms of service
      Privacy policy
      Data processing agreement
      Calling and texting law
    Business
      The company and its accounts
      Prices and plans
      A first agency for the pilot
    Checks
      Security review
      Checks by hand
      The pilot
    After launch
      AI connections 2 to 4
      Twilio and group texts
      Provisioning
```

## Work packages and their task lists

<!-- work packages: written by tools/docs-tasks.py -->
| Work package | Owner | Task list | Not built | Built, to review |
| --- | --- | --- | --- | --- |
| CRM server | Mohammed | [CRM backend](../../tasks/engineering/in-depth/crm-backend.md) | 2 | 46 |
| Calls and texts | Mohammed | [Calls and texts](../../tasks/engineering/in-depth/calls-and-texts.md) | 29 | 16 |
| Tech research | Mohammed | [Tech research](../../tasks/engineering/in-depth/tech-research.md) | 2 | 0 |
| Screens and website | Reem and Nadra | [Web screens](../../tasks/engineering/in-depth/web-frontend.md) | 28 | 10 |
| Lists and skip tracing | Reem and Nadra | [Data and imports](../../tasks/engineering/in-depth/data.md) | 9 | 4 |
| AI | Ahmed | [AI and connections](../../tasks/engineering/in-depth/ai-and-connections.md) | 12 | 7 |
| Security | Joe | [Security](../../tasks/engineering/in-depth/security.md) | 13 | 3 |
| Hosting and releases | Magdy | [Infrastructure](../../tasks/engineering/in-depth/infrastructure.md) | 18 | 9 |
| Desktop app | Reem and Nadra (screens), Geeha (mobile) | [Mobile and desktop](../../tasks/engineering/in-depth/mobile-and-desktop.md) | 7 | 1 |
| Checks | Reem and Nadra | [Testing](../../tasks/engineering/in-depth/testing.md) | 8 | 0 |
| Specs | Ahmed | [Product specs](../../tasks/product/in-depth/product-specs.md) | 6 | 0 |
| Legal | Mohammed, with the lawyer | [Legal and compliance](../../tasks/company/in-depth/legal.md) | 24 | 0 |
| Business | Mohammed, JooJoo | [Company and business](../../tasks/company/in-depth/business.md) | 16 | 0 |
| Docs | Mohammed | [Docs](../../tasks/product/in-depth/docs.md) | 3 | 7 |
<!-- /work packages -->

Every task, with its ID, in the [task lists](../../tasks/README.md), and every task under its phase in [tasks by phase](../../tasks/by-phase.md).
