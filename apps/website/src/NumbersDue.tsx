import { useState } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";
import { dueWords, money, type Buying } from "@callerwhale/phone-numbers";

/** Numbers that are not paid for or that the plan no longer covers, and the way to pay for them (D442). */
export function NumbersDue({ auth, orgId, buying, reload }: { auth: Auth; orgId: string; buying?: Buying; reload: () => Promise<unknown> }) {
  const [problem, setProblem] = useState("");
  const [busy, setBusy] = useState(false);
  const second = useSecondStep(auth, "Paying needs a code entered just now.");
  const words = dueWords(buying), due = buying?.not_covered, paid = buying?.paid;
  if (!words) return null;

  const pay = (path: string, body?: object) => second.guard(async () => {
    setBusy(true); setProblem("");
    try {
      const answer = await gatewayCall(auth, "POST", `/api/v1/phone-numbers${path}`, body, orgId);
      if (typeof answer.url === "string" && answer.url.startsWith("https://")) window.location.assign(answer.url);
      await reload();
    } catch (reason) {
      if (needsSecondStep(reason)) throw reason;
      setProblem(reason instanceof Error ? reason.message : "That could not be done.");
    } finally { setBusy(false); }
  });
  return <div className="notice bad numbers-due" role="status">
    <p>{words}</p>
    {paid?.status === "past_due" ? <button type="button" className="button primary" disabled={busy} onClick={() => void pay("/payment-page")}>Go to the payment page</button>
      : due && (paid?.open ? <><button type="button" className="button primary" disabled={busy} onClick={() => void pay("/pay-to-keep", { amount_minor: due.now_minor })}>Pay {money(due.now_minor, paid.currency)} to keep {due.how_many > due.pay_for ? `${due.pay_for} of them` : due.how_many === 1 ? "it" : "them"}</button>
        <small>Then {money(due.pay_for * paid.price_minor, paid.currency)} more a month. Tax may be added.</small></> : <small>To keep {due.how_many === 1 ? "it" : "them"}, write to us under Support.</small>)}
    {second.prompt}
    {problem && <p role="alert">{problem}</p>}
  </div>;
}
