# Pricing and market

What each feature costs Caller Whale, its sell price, and the market and competitors.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

**No price here is final, and checkout is not open.** Each feature is priced on its own (what it costs to run, how much each tier holds,
its sell price); plan prices come after that. The work is task [BIZ-08](../../2-work/tasks/company/in-depth/business.md).

| Looking for | Where | Trust it? |
| --- | --- | --- |
| [Features](features/README.md) | One page per feature, as each is priced again | Not written yet |
| The prices the website shows | `apps/website/src/pricing/plans.ts` | Solo, Duo and Team are the ones billing charges (2026-12-27); not on sale yet |
| Plans and seats | [old docs: pricing and market](../../4-history/old-docs/pricing-and-market/README.md) | Older draft |
| Building a plan from pieces | [custom plans](../../4-history/old-docs/pricing-and-market/custom-plans.md) | Older draft |
| Competitors and where Caller Whale sits | [positioning](../../4-history/old-docs/pricing-and-market/positioning.md) | Check the prices again |
| Ways to pay, currencies | [payment methods](../../4-history/old-docs/pricing-and-market/payment-methods-by-region.md), [localized prices](../../4-history/old-docs/pricing-and-market/paddle-localized-prices.md) | Check again |
| What the carrier costs for calls and texts | [the messaging plan](../../2-work/plans/in-depth/messaging-sms-voice.md#texting-and-calling) | Confirm on the carrier's own page |

## Phone numbers and lookups

Decided 2026-12-28 (D434). Neither can be bought in the app yet. Telnyx's prices are the ones on its [numbers](https://telnyx.com/pricing/numbers) and
[lookup](https://telnyx.com/pricing/number-lookup) pages that day.

| What | Telnyx charges | We sell it for | Left after Stripe's 3.6% |
| --- | --- | --- | --- |
| Extra phone number | $1 once, $1.00 a month, $0.10 a month for texts | $3 a month | $0.79 the first month, $1.79 (60%) each month after |
| Lookup: carrier, line type and caller name | at most $0.007 | 1 credit | 57% to 68%, by credit pack |
| Lookup with the name and address | $0.044 | 5 credits | 47% to 61%, by credit pack |

- At $2 a month, a number given back after one month lost $0.17: Telnyx does not return the $1 it takes at the start.
- The numbers inside the plans cost $5.50 a month on Solo (5) and $11 on Duo (10), plus $1 each once. How many Team includes is not decided.
- A plan's monthly credits all spent on lookups with the address cost $35.20 on Solo, $57.20 on Duo and $30.80 a person on Team.
