import { useEffect, useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { NumberSearchForm, NumbersFound, type Found } from "./NumberSearch.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { dayWords, money, numbersLeft, numbersToBuy, orderEnded, paidWords, phoneWords, searchQuery, type Buying, type NumberOrder, type NumberSearch } from "@callerwhale/phone-numbers";

const MOST_AT_ONCE = 10;
const count = (n: number) => `${n} ${n === 1 ? "number" : "numbers"}`;

/** The owner looks for numbers (NumberSearch.tsx), holds some numbers for 30 minutes, then takes them with a code: those the plan comes with (D440), and more
    paid by the month (D441). What they cost, and whether they are paid, is only ever what the server says. */
export function NewNumbers({ auth, orgId, buying, order, has, reload }: { auth: Auth; orgId: string; buying?: Buying; order?: NumberOrder | null; has: number; reload: () => Promise<unknown> }) {
  const [sale, setSale] = useState<Found | null>(null);
  const [picked, setPicked] = useState<string[]>([]);
  const [message, setMessage] = useState<{ words: string; bad?: boolean } | null>(null);
  const [busy, setBusy] = useState(false);
  const second = useSecondStep(auth, "Taking a number needs a code entered just now.");
  const left = numbersLeft(buying, has), toBuy = numbersToBuy(buying), most = Math.min(left + toBuy, MOST_AT_ONCE);
  const paid = buying?.paid, bill = paid?.order, paying = bill?.state === "awaiting_payment";

  // The payment and Telnyx may take a while: the page asks again until the order has ended.
  const waiting = order?.state === "buying" || paying || bill?.state === "paid" || bill?.state === "refunding";
  useEffect(() => {
    if (!waiting) return;
    const timer = setInterval(() => void reload().catch(() => undefined), 4000);
    return () => clearInterval(timer);
  }, [waiting, reload]);

  const work = async (job: () => Promise<unknown>, done = "") => {
    setBusy(true); setMessage(null);
    try { await job(); if (done) setMessage({ words: done }); }
    catch (reason) {
      if (needsSecondStep(reason)) { setBusy(false); throw reason; }
      setMessage({ words: reason instanceof Error ? reason.message : "That could not be done.", bad: true });
    }
    await reload().catch(() => undefined); // also after an error: something may have changed
    setBusy(false);
  };
  const ask = (method: string, path: string, body?: object) => gatewayCall(auth, method, `/api/v1/phone-numbers${path}`, body, orgId);
  const find = (search: NumberSearch) => void work(async () => { setPicked([]); setSale(null); setSale({ search, ...await ask("GET", `/for-sale?${searchQuery(search)}`) }); });
  const hold = () => work(async () => { await ask("POST", "/orders", { phone_numbers: picked }); setPicked([]); setSale(null); });
  const take = (id: string) => second.guard(() => work(async () => {
    const { order: now } = await ask("POST", `/orders/${id}/buy`);
    if (now?.state === "done" && !now.missed.length) setMessage({ words: `${now.phone_numbers.map(phoneWords).join(", ")} ${now.phone_numbers.length === 1 ? "is" : "are"} yours. Everyone in your agency can call from ${now.phone_numbers.length === 1 ? "it" : "them"} now.` });
  }));

  const pay = (id: string, amount: number) => second.guard(() => work(async () => {
    const answer = await ask("POST", `/orders/${id}/pay`, { amount_minor: amount });
    if (typeof answer.url === "string" && answer.url.startsWith("https://")) window.location.assign(answer.url);
  }));

  const ended = bill && (bill.state !== "refunded" || bill.id === order?.id) ? "" : orderEnded(order), owed = paidWords(paid);
  const extraPicked = Math.max(picked.length - left, 0);
  return <div className="new-numbers">
    <h3>Get new numbers</h3>
    {buying?.stopped ? <p className="notice bad">Caller Whale stopped new phone numbers for your agency: {buying.reason}</p>
      : buying?.unavailable || !buying ? <p className="muted">We can't check your plan right now, so new numbers can't be taken. Try again in a moment.</p>
        : toBuy > 0 || paid?.places ? <p className="muted">{buying.included ? `Your plan comes with ${count(buying.included)}. ` : ""}{paid?.places ? `You pay for ${paid.places} more${paid.next_places != null && paid.period_end ? `, and from ${dayWords(paid.period_end)} for ${paid.next_places || "none"}` : ""}. ` : ""}{left ? `You can take ${left} more at no extra cost. ` : ""}{toBuy > 0 && paid ? `Each ${left || paid.places ? "one after that" : "extra number"} is ${money(paid.price_minor, paid.currency)} a month.` : ""}</p>
        : <p className="muted">{buying.included ? `Your plan comes with ${count(buying.included)}. ` : "Your plan does not come with phone numbers. Write to us under Support. "}{buying.included ? left ? `You can take ${left} more at no extra cost.` : "You have them all." : ""}</p>}
    {message && <p className={`notice${message.bad ? " bad" : ""}`} role={message.bad ? "alert" : "status"}>{message.words}</p>}
    {owed && !message && <p className={`notice${bill?.state === "choosing" ? " bad" : ""}`} role="status">{owed}{bill?.state === "choosing" && order?.state !== "reserved" && order?.state !== "buying" && <> <button type="button" className="staff-text-button" disabled={busy} onClick={() => void work(() => ask("POST", `/orders/${bill.id}/refund`))}>Get the money back now</button></>}</p>}
    {ended && !message && <p className="notice bad" role="status">{ended}</p>}
    {second.prompt}
    {order?.state === "buying" ? <p className="notice" role="status">Getting {order.phone_numbers.map(phoneWords).join(", ")} from the phone company. This can take a few minutes; you can leave this page.</p>
      : order?.state === "reserved" && !buying?.stopped ? <div className="phone-add held-numbers">
        <div><strong>{order.phone_numbers.map(phoneWords).join(", ")}</strong><small className="muted">Held for you until {new Date(order.expires_at || "").toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })}</small>
          {paying ? <small role="status">Waiting for your payment. We get the numbers as soon as it arrives.</small>
            : buying?.to_pay && paid && <small>{buying.to_pay.quantity < order.phone_numbers.length ? `${order.phone_numbers.length - buying.to_pay.quantity} at no extra cost, ${buying.to_pay.quantity} paid: ` : ""}{money(buying.to_pay.now_minor, paid.currency)} today, then {money(buying.to_pay.quantity * paid.price_minor, paid.currency)} more a month{buying.to_pay.now_minor < buying.to_pay.quantity * paid.price_minor ? ". Today's part is for the days left of this month" : ""}. Tax may be added.</small>}</div>
        {paying ? <a className="button primary" href={bill.url}>Go to the payment page</a>
          : buying?.to_pay && paid ? <button type="button" className="button primary" disabled={busy} onClick={() => void pay(order.id, buying.to_pay!.now_minor)}>{busy ? "One moment…" : `Pay ${money(buying.to_pay.now_minor, paid.currency)}`}</button>
            : <button type="button" className="button primary" disabled={busy} onClick={() => void take(order.id)}>{busy ? "One moment…" : `Take ${order.phone_numbers.length === 1 ? "it" : "them"}`}</button>}
        <button type="button" className="staff-text-button" disabled={busy} onClick={() => void work(() => ask("DELETE", `/orders/${order.id}`), "They were let go.")}>Let {order.phone_numbers.length === 1 ? "it" : "them"} go</button>
      </div>
        : most > 0 && <>
          <NumberSearchForm busy={busy} onFind={find} />
          {sale && <NumbersFound found={sale} busy={busy} legend={`Pick up to ${most}`} picked={picked} setPicked={setPicked} most={most} about={number => number.place}>
            <button type="button" className="button primary" disabled={!picked.length} onClick={() => void hold()}>{picked.length ? `Hold ${count(picked.length)} for 30 minutes` : "Hold"}</button>
            {extraPicked > 0 && paid && <small className="muted">{extraPicked} of them {extraPicked === 1 ? "is" : "are"} past your plan: {money(extraPicked * paid.price_minor, paid.currency)} a month. Holding them costs nothing.</small>}
          </NumbersFound>}
        </>}
  </div>;
}
