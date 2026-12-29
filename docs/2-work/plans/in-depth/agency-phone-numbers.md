# Agencies buy and control their own phone numbers

**State:** approved 2026-12-29. Steps 1 (control, D439), 2 (included numbers, D440), 3 (paid numbers, D441) and 4 (over time, D442) are built and not live yet. Step 5, the try for real, is written down in section 11 and waits for a payment provider. The payment provider is not chosen, so paying is built apart from any provider and closed until one is added. It replaces the part of D436 that says an agency cannot change its numbers itself.

The agency's owner picks a phone number, pays for it through Caller Whale, and the system buys it from Telnyx and puts it to work. The owner
then decides who uses it. Caller Whale stays the account holder at Telnyx, so its staff can always stop or remove a number that breaks the rules.

## 1. The rules

| Topic | Rule |
| --- | --- |
| What is free | The numbers the plan comes with: 5 on Solo, 10 on Duo, 2 a person on Team (D436). The owner picks them and pays nothing. |
| What is paid | Every number past those: $3 a month each (D434), by card, on the payment provider's page the first time. |
| Order of events | Reserve, then take the money, then buy, then hand over. Telnyx is never asked to sell before the money is in. |
| If buying fails after paying | The owner picks another number at no extra charge, or gets the money back. Never neither. |
| Who holds the number | Caller Whale, at Telnyx. The agency has the use of it while it pays and follows the rules. |
| Who wins | Staff. A lock by staff cannot be lifted by the owner. |

### Who may do what

| Action | Owner | Admin | Staff (owner, cofounder, system admin) |
| --- | --- | --- | --- |
| See the numbers, their use and history | Yes | Yes | Yes, every agency |
| Buy, give back | Yes, with a code from the last 5 minutes | No | Yes, for an agency, as today |
| Give it to a person, a team or everyone | Yes | Yes | Yes |
| Hold and use again | Yes | No | No: they rest it or lock it |
| Move it to another agency (D444) | Yes: makes a code, or types one in, each with a code from the last 5 minutes | No | Yes, without a code |
| Lock, unlock, remove for abuse, stop an agency buying | No | No | Yes, with a reason. Removing for good, asked by a system admin, waits for a founder (as in D438). |

## 2. Buying, step by step

Built this way: the order goes through the CRM service, which already checks "is this the owner", "a code from the last 5 minutes", the plan and what
staff allow, and already reaches billing and the phone service. So nothing new has to be connected on the server, and billing and the phone service
need not know each other. Holding takes no code; taking or paying does.

```mermaid
sequenceDiagram
    actor O as Owner
    participant C as CRM service
    participant B as Billing
    participant G as Payment provider
    participant P as Phone service
    participant T as Telnyx
    O->>C: Search by area code, city, state or digits, then hold these numbers
    C->>P: Hold them
    P->>T: Check our balance, reserve for 30 minutes
    O->>C: Take them, or pay
    C->>C: Owner? Fresh code? Stopped by staff? How many are past the plan?
    alt All inside the plan
        C->>P: Buy
    else Some are extra
        C->>B: Open an order for the extra ones
        B->>G: Payment page, or the card kept from before
        O->>G: Pays
        G->>B: Signed message: paid
        C->>B: What is paid? (every 30 seconds, and when the page looks)
        C->>P: Buy, it is paid
    end
    P->>T: Order the numbers
    T-->>P: Success
    P->>P: Save them for the agency, in use
    C->>B: How many did not arrive
```

The page the owner comes back to only **shows** the order's state. Coming back never counts as paying: only the provider's signed message does.

### The states of a paid order

```mermaid
stateDiagram-v2
    [*] --> awaiting_payment
    awaiting_payment --> paid: the provider says paid
    awaiting_payment --> closed: 30 minutes, or let go
    paid --> done: all arrived
    paid --> choosing: a number was gone
    choosing --> done: the owner took another
    choosing --> refunding: 24 hours, or the owner asks
    closed --> choosing: paid after all, so all of it goes back
    refunding --> refunded: the provider sent it back
    done --> [*]
    refunded --> [*]
```

One open order per agency at a time, kept by a unique index. Two clicks, or two browser tabs, cannot make two orders.

What an agency pays for is a number of **places**. It may have as many numbers as its plan's and its places together, so taking another in place of one
that was gone is an ordinary free one, and giving money back takes a place away.

### The payment provider

Everything about a provider is behind one small interface, `Gateway` in `services/billing/callerwhale_billing/numbers.py`: take a payment (now, and each
month from then on), close a page, give money back, change the monthly amount, name its own page for paying what is due, and read a signed message. Without one, the owner's page is as in step 2:
nothing to buy and no price. The tests have a provider that takes no money; it is not in the image, so no server can hand out numbers with it.

Who can pay is a setting of billing, `NUMBERS_OPEN_TO`: agencies' ids, or `all`. Empty, as now, means nobody, also once there is a provider; so one agency
can try it before the others see a price.

**To add a provider:** write that class, give it to `create_app`, let its messages in at the gateway (`/api/v1/billing/webhook/numbers`, closed today), and put
its keys in Coolify. It must be able to charge every month by itself, change that amount, give part of a payment back, close an open payment page,
show the payer a page to pay what is due, and sign its messages. The rest of this document says "Stripe" where the plans' provider was meant; a provider with these six fits as well.

### Why the money is a subscription of its own

The numbers get **their own Stripe subscription**, one per agency, with a quantity (3 extra numbers = 3 × $3). They are not added to the plan's
subscription, because today's code and Stripe both depend on that one having a single line:

- Billing reads only the first line of a subscription to know the agency's plan.
- Moving to a bigger plan uses Stripe's own page, and Stripe does not allow that page for a subscription with several products.

The price of this choice is a second small charge a month, about $0.30 in card fees per agency. A single number then leaves about $1.50 a
month after Telnyx ($1.10) and the card fee.

- **First extra number:** Stripe's payment page, where the card is saved.
- **More later:** the owner pays now for the days left of the running month (at least $0.50), then the full price with the others. Our page shows the exact amount, the owner confirms with a code, and the saved card is charged. The quantity goes up only if
  the charge succeeds (`payment_behavior=pending_if_incomplete`). If the bank wants to check, the owner is sent to Stripe's page for that invoice.
- **Shortest time:** an extra number is kept through one full paid month. Without this, one bought two days before the renewal and given back
  would bring in $0.20 and cost $2.10.

## 3. Controlling a number

Three separate switches, each with who set it, when and why. Lifting one never lifts another.

| Switch | Set by | Lifted by | Calls and texts out | Calls and texts in |
| --- | --- | --- | --- | --- |
| **Hold** | Agency owner, or staff | Agency owner, or staff | Stopped | Still arrive |
| **Payment hold** | The system, when a payment is late | Paying | Stopped | Still arrive |
| **Lock** | Staff | Staff only | Stopped | Still arrive, unless staff also stop calls in |

- Texts in are always read, whatever the switch: a lead who writes STOP must be taken off the list. So no switch may turn off the number's
  `texts` setting, which today also drops the texts that come in.
- "Resting" stays as it is: the number goes last but may still be used. Hold is new, because resting never fully stops a number.
- If every number is stopped, the call is refused with the real reason: "All your numbers are on hold", not "no number yet".

### Giving it to someone

| Given to | Who calls and texts from it | Who gets calls in when no lead matches |
| --- | --- | --- |
| Everyone (to start with) | Anyone in the agency | The owner |
| A team | Only that team's leads | The team's lead |
| One person | Only that person | That person |

Today this is only a preference: when the others are tired, anyone's call can go out from a number given to one person. For the owner's choice to mean
something it becomes a rule. When the person leaves the agency or the team is deleted, the number goes back to everyone and the owner is told.

### Over time (step 4)

Every 15 minutes the CRM service compares the numbers an agency has with those its plan and its payments cover. Too many, whether a month was not
paid, the plan got smaller or the numbers' payment was cancelled, is one and the same case:

```mermaid
stateDiagram-v2
    [*] --> Covered
    Covered --> Warned: more numbers than are covered
    Warned --> Payment_hold: 7 days (told at the start and 2 days before)
    Payment_hold --> Gone: 30 days more
    Warned --> Covered: paid, or a bigger plan
    Payment_hold --> Covered: paid, or a bigger plan
```

- Those the owner gives back stop first, then the newest: so giving back is how the owner chooses which to keep.
- **Only numbers the agency took itself** are ever stopped for money. One that staff gave stays until staff take it back.
- When billing does not answer, or does not name a number for the plan, nothing is done.
- **Giving back:** with the end of the paid month; an extra number taken more than 2 days into the month stays through the next one too. An included number leaves
  with the plan's month, within 30 days, and its free place opens then. The next month's price goes down by itself.
- **Rest:** a number that leaves an agency, in any way, waits 90 days before another can have it. The agency that had it can have it again at once. One that **moves** (below) does not wait.
- A number that left stays on Caller Whale's Telnyx account, at $1.10 a month, until staff give it to another agency or delete it in the Telnyx portal.

### Moving to another agency (D444)

```mermaid
sequenceDiagram
    actor A as Owner who has it
    participant C as CRM service
    participant P as Phone service
    actor B as Other agency's owner
    A->>C: Move this number (fresh code)
    C->>P: Make a moving code
    P-->>A: ABCDE-23456, shown once, for 7 days
    A->>B: Gives it to them
    B->>C: Types it in (fresh code)
    C->>P: Take it, if there is room in the plan
    P->>P: Off the first agency's texting registration, then move
    P-->>B: Yours, or "on its way" until the carriers answer
    C-->>A: A task: it moved to that agency
```

- Staff move one from the agency's page without a code; both owners are told.
- Locked, not paid for or given back: it cannot move. One that staff lock on its way waits until they unlock it.
- A paid number leaves its place behind: from the next month the agency pays for as many as it still has.
- What was said stays with the agency that said it. A STOP to the number afterwards also counts for an agency that texted that lead from it before.
- Only a code's hash is kept, a new one ends the one before, and an agency can try 60 an hour.

## 4. Staff: rules and abuse

| What staff see | From |
| --- | --- |
| Few people answer: may be labelled as spam | Built (number health) |
| Too many opt-outs or complaints | Built (texting standing) |
| Many numbers bought in a short time, or bought and dropped | New |
| A bank dispute or a fraud warning | Stripe already tells billing; today it is only written in the log |

1. **Lock one number, or all of an agency's**, at once, with a reason. The owner gets a notice and can appeal, as for texting.
2. **Stop the agency buying.** A bank dispute does this by itself until staff look. Nothing else locks by itself: staff decide.
3. **Remove for good** (not built: the terms come first; until then staff take a number back, which does the same without a founder's yes). The number leaves the agency, its price stops at the next renewal, and nothing is given back. This has to be in the terms first.
4. A removed number **rests 90 days** before another agency can have it, so the next one does not get its bad name or its callers.

Limits: 10 numbers in an order, US local numbers at Telnyx's normal price only, 60 searches and 6 holds an hour. How many numbers an agency may
have without paying is its plan's, and staff can change it for one agency (0 to 200) or stop it taking more. Extra numbers: 25 in all, from step 3.
The owner can set a number's calls a day lower than staff's limit, never higher.

Telnyx holds Caller Whale responsible for what its customers do, and wants fast answers when a call is traced. So who had each number, and from
when to when, is kept for good, also after it is removed.

## 5. Requests between the parts

| Request | Asked by | Does |
| --- | --- | --- |
| `GET /api/v1/phone-numbers` (built) | Owner, admin → CRM service | The agency's numbers and their history; how many are included; the open order |
| `GET /api/v1/phone-numbers/for-sale?area_code=&city=&state=&digits=&where=starts\|contains\|ends` (built, D445) | Owner → CRM service | What Telnyx sells at the normal price, by any mix of these; `close` says nothing fitted exactly and these come close |
| `POST /api/v1/phone-numbers/orders`, `DELETE …/orders/{id}` (built) | Owner → CRM service | Holds included numbers for 30 minutes, or lets them go |
| `POST /api/v1/phone-numbers/orders/{id}/buy` (built) | Owner → CRM service, with a code | Takes them, at no cost |
| `PUT /api/v1/phone-numbers/{phone}` (built) | Owner, admin → CRM service | Who uses it, default; calls a day comes later |
| `PUT /api/v1/phone-numbers/{phone}/hold` (built) | Owner → CRM service | Hold or use again |
| `POST /api/v1/phone-numbers/orders/{id}/pay` (built) | Owner → CRM service, with a code | Answers the page to pay on, or `paid` on a kept card |
| `POST /api/v1/phone-numbers/orders/{id}/refund` (built) | Owner → CRM service | The money back now for paid numbers that did not arrive |
| `GET /v1/orgs/{org}/numbers`, `POST …/number-orders`, `…/{id}/close`, `PUT …/{id}/outcome`, `POST /v1/number-orders/tend` (built) | CRM service → billing | What is paid for; open, close and end an order; which agencies have something left to do |
| `POST /api/v1/billing/webhook/numbers` (built, closed at the gateway) | Provider → billing | Its signed messages |
| `PUT /api/v1/phone-numbers/{phone}/give-back {on}` (built) | Owner → CRM service, with a code | It leaves at the end of the paid time; `on: false` keeps it after all, until then |
| `PUT /api/v1/phone-numbers/{phone}/move {on}` (built) | Owner → CRM service, with a code | Makes the moving code, or ends it |
| `POST /api/v1/phone-numbers/receive {code}` (built) | The other owner → CRM service, with a code | Takes the number |
| `POST /api/v1/platform/agencies/{org}/phone-numbers/{phone}/move {to_org}` (built) | Staff → CRM service | Moves it without a code |
| `POST /api/v1/phone-numbers/pay-to-keep` (built) | Owner → CRM service, with a code | The page to pay for numbers that are not covered |
| `POST /api/v1/phone-numbers/payment-page` (built) | Owner → CRM service, with a code | The provider's page to pay what is due or change the card |
| `PUT /v1/orgs/{org}/numbers/next`, `POST …/numbers/page` (built) | CRM service → billing | How many are paid for from the next month on; the provider's page |
| `GET /internal/v1/numbers/agencies`, `PUT …/unpaid`, `PUT …/{phone}/ending` (built) | CRM service → phone service | Which agencies took numbers; which numbers are on payment hold; when one leaves |
| `PUT /api/v1/platform/agencies/{org}/phone-numbers/{phone}/lock` (built) | Staff → CRM service | Lock or unlock, with a reason |
| `GET`, `PUT /api/v1/platform/agencies/{org}/number-buying` (built) | Staff → CRM service | Allow or stop buying, and the limits |
| `POST /internal/v1/numbers/reserve`, `/orders/{id}/buy`, `/orders/{id}/release`, `/receive`, `/{phone}/move`, `/{phone}/move-to` (built) | CRM service → phone service | Inside only |

Removing a number for good will go through the sign-in service, where the founders' approvals are kept. The price and what is included are always worked
out on the server; the page sends the amount it showed only so that a changed price is refused.

### What is kept

| Where | New |
| --- | --- |
| Billing | `number_orders`: agency, payer, numbers, how many included and paid, amount, state, Stripe's ids, times. `number_places`: how many each agency pays for, apart from its plan. `number_price`. How many numbers a plan includes, as a plan limit (today it is only in the website's code). |
| Phone service | On `numbers`: included, extra or given by staff; the order; the three switches; when it ends. `number_purchases`: one per order, with Telnyx's reservation and order ids. `number_log`: also what owners and the system did. |

## 6. When something goes wrong

| What happens | What the system does |
| --- | --- |
| The owner pays and closes the page | Nothing is lost: Stripe tells billing, and the number is bought. |
| Stripe sends the same message twice, or late | Each is applied once, and the order's own state decides. |
| The reservation runs out while they pay | It lasts 30 minutes, the same as Stripe's shortest payment page, so it is extended once and let go when the page closes. |
| A number is gone after paying | "Choose another", free, for 24 hours; then the money goes back by itself. |
| Some of an order is sold, some not | Those sold start working; the rest are chosen again or refunded. |
| Telnyx does not answer after we ordered | Never order again blindly: its documents name no protection against ordering twice. First look the order up by our own order id, then on our account. |
| Telnyx says "pending" | The order waits and is asked about again. The number is not in use yet. Today's code counts "pending" as bought. |
| Our Telnyx balance is too low | Checked before the owner pays. They see "try again later", staff get an alert, nobody is charged. |
| The phone service is down after payment | Billing keeps asking until it answers; staff are alerted after 15 minutes. |
| The card is refused on a new number | No number is added; the ones they have go on working. |
| A monthly payment for the numbers fails | 7 days of warnings, as for plans; then payment hold on the extra numbers only; 30 days later they are given up. |
| The agency's plan goes unpaid | The plan's own rules already stop calling. Numbers are kept until the agency is closed for good. |
| The plan gets smaller | The owner chooses which numbers to keep free. After 7 days the newest become payment hold, unless paid for. |
| The owner cancels the numbers on Stripe's page | Read as giving back all extra numbers at the end of the paid time. |
| A number is given back while on the texting registration | It is taken off the registration first, as "Take back" does now. |
| An included number is given back | Its free place opens again at the plan's next renewal, so nobody swaps numbers daily at $1 each to us. |
| The agency texts as an individual | The carriers allow one texting number: the page says before paying that others are for calls only. |

## 7. What must change in today's code first

1. `stripe_provider.py`, `_in_use`: counts **every** subscription of the agency. With one for numbers, an owner could no longer buy a plan or move to a bigger one.
   It must look at plan subscriptions only.
2. `stripe_provider.py`, `checkout`: closes every open payment page of the agency, a number's too. Each kind closes only its own.
3. `numbers.go`, `numberFor`: only sorts numbers and never leaves one out. Held and locked ones must be left out, for calls, texts and scheduled texts,
   and the spare number in `TELNYX_FROM_NUMBER` must not be used in their place. *Done in step 1.*
4. `staff_numbers.go`, `orderNumbers`: send our order id, keep Telnyx's order id, and wait for "success". *Done in step 2, for staff's own buying too (`number_purchases.go`).*
5. Stripe's restricted key needs refunds too, and the webhook needs `checkout.session.expired`.
6. Billing and the phone service cannot reach each other on the server. *They need not: the CRM service goes between them (step 3).*

## 8. The order of building

Each step works by itself and goes out by itself.

1. **Control.** The owner's Numbers page: see, give to someone, hold. Staff's lock. No money.
2. **Included numbers.** Search, reserve, buy, put to work, with staff's limits.
3. **Paid numbers.** Paying, refunds, choosing another, for any provider. The provider's own class comes when it is chosen, in its test mode and the Telnyx simulator first.
4. **Over time.** Late payments, giving back, a smaller plan, the 90 days of rest.
5. **For real.** One real number bought with a real card and given back, watched from end to end, before any agency sees the page.

**Before anyone can pay:** the provider's class and its settings in Coolify, the try in section 11, money on the Telnyx account with automatic top-up, and terms that say the number is Caller Whale's and
when it can be locked or removed.

## 9. To decide

| Question | Proposed |
| --- | --- |
| Which payment provider takes the money for numbers | Not decided. If it is Stripe, points 1, 2 and 5 of section 7 come with its class |
| Numbers during a free trial | 1, US only: each costs $2.10 in its first month and a trial pays nothing |
| Can an agency take its number to another phone company when it leaves? | Yes, if nothing is owed and it is not locked. Staff do it by hand. The lawyer confirms what the law asks. |
| Tax on numbers | Ask the accountant: phone service can be taxed differently from software |

## 10. Still to check

- Telnyx's documents do not say how many times a reservation can be extended, whether a deleted number can come back, or whether any of its price is returned. This design
  counts on none of these except the one extension, which is tried on the real account before step 3.
- How Stripe charges a part-month amount under its smallest charge, in its test mode.

## 11. The try for real (step 5)

Two halves. The first needs no payment provider. Each line is done by the person named; nothing here spends money by itself.

**A. A number the plan comes with** (about $2.10 at Telnyx: $1 once, $1.10 a month)

| | Who | Does | It is right when |
| --- | --- | --- | --- |
| 1 | Whoever releases | Releases steps 1 to 4: the databases of billing, CRM and phone service move by themselves | The page loads; "Phone numbers" is in the owner's dashboard |
| 2 | Staff | On every other agency's page, sets "The owner can take new ones" to No, until the try is over | Their owners see why, and cannot take any |
| 3 | Founder | Telnyx portal: at least $10 on the account | The page does not say "try again later" when holding a number |
| 4 | The test agency's owner | Finds an area code, holds one number, takes it with a code | It says "In use" within minutes; the Telnyx portal shows **one** order, with our id as its customer reference |
| 5 | The same | Calls a phone of ours from it; calls it back; texts it | All three arrive, and the call shows this number |
| 6 | The same | Puts it on hold, then calls | The call goes out from another number, or is refused with the reason; a call in still arrives |
| 7 | The same | Gives it back, keeps it, gives it back again | The state shows the day it leaves; keeping clears it |
| 8 | Staff | After that day, looks at another agency's page | The number is not offered there; "1 more number rests" is |

**B. A number paid for** ($3 on a real card, and about $2.10 at Telnyx), once a provider is chosen

| | Who | Does | It is right when |
| --- | --- | --- | --- |
| 1 | Developer | Writes the provider's class, tries A4 to A8 and every row of section 6 in **its test mode** | All of them end as section 6 says |
| 2 | Founder | Puts the provider's live keys in Coolify, and the test agency's id in `NUMBERS_OPEN_TO` | Only that agency sees a price |
| 3 | The test agency's owner | With the plan's numbers all taken, holds one more and pays with their own card | The provider shows one payment of $3 and one monthly payment; the number is in use; staff's page says "it pays for 1 more" |
| 4 | The same | Gives it back | The provider's monthly payment ends with the month, and nothing is given back |
| 5 | Founder | After the month's end, looks at both accounts | No second payment; the number has left the agency |
| 6 | Founder | Sets `NUMBERS_OPEN_TO` to `all` | Every owner with a full plan sees the price |

**To stop at any time:** empty `NUMBERS_OPEN_TO` stops new payments at once; numbers already paid for go on. "The owner can take new ones: No" stops one agency.
Two alerts watch: "Phone numbers cannot be bought" and "A payment for phone numbers needs a look".

Sources: Telnyx [reservations](https://developers.telnyx.com/docs/numbers/phone-numbers/number-reservations.md),
[orders](https://developers.telnyx.com/api-reference/phone-number-orders/create-a-number-order.md) and [terms](https://telnyx.com/terms-and-conditions-of-service.md);
Stripe [payment pages](https://docs.stripe.com/api/checkout/sessions/create.md), [customer pages](https://docs.stripe.com/customer-management.md),
[pending updates](https://docs.stripe.com/billing/subscriptions/pending-updates.md) and [fulfilment](https://docs.stripe.com/checkout/fulfillment.md).
