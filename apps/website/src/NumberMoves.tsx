import { useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { dayWords, movedWords, phoneWords, tidyMoveCode, type MoveCode } from "@callerwhale/phone-numbers";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { needsSecondStep, useSecondStep } from "./SecondStep.tsx";

/** The code for a number that moves to another agency (D444). It is shown this once; a new one ends it. */
export function MoveCodeShown({ code, onDone }: { code: MoveCode; onDone: () => void }) {
  const [copied, setCopied] = useState(false);
  return <div className="move-code" role="status">
    <strong>Give this code to the other agency's owner</strong>
    <output>{code.code}</output>
    <p className="muted">They type it in under Phone numbers, and {phoneWords(code.phone_number)} moves to them. It works once, until {dayWords(code.expires_at)}. Anyone who runs an agency can use it, so send it only to them. Your leads, calls and messages stay with you.</p>
    <div><button type="button" className="button primary" onClick={() => void navigator.clipboard.writeText(code.code).then(() => setCopied(true), () => undefined)}>{copied ? "Copied" : "Copy the code"}</button><button type="button" className="staff-text-button" onClick={onDone}>Done</button></div>
  </div>;
}

/** The other side: the owner types in the code they were given, and the number becomes their agency's. */
export function ReceiveNumber({ auth, orgId, reload }: { auth: Auth; orgId: string; reload: () => Promise<unknown> }) {
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ words: string; bad?: boolean } | null>(null);
  const second = useSecondStep(auth, "Moving a number here needs a code entered just now.");
  const take = (event: FormEvent) => {
    event.preventDefault();
    void second.guard(async () => {
      setBusy(true); setMessage(null);
      try { setMessage({ words: movedWords(await gatewayCall(auth, "POST", "/api/v1/phone-numbers/receive", { code }, orgId)) }); setCode(""); }
      catch (reason) {
        if (needsSecondStep(reason)) { setBusy(false); throw reason; }
        setMessage({ words: reason instanceof Error ? reason.message : "That could not be done.", bad: true });
      }
      await reload().catch(() => undefined);
      setBusy(false);
    });
  };
  return <div className="new-numbers">
    <h3>Move a number here</h3>
    <p className="muted">Another agency's owner can give you one of their numbers. They choose Move to another agency beside it, and send you the code. It counts as one of yours.</p>
    {message && <p className={`notice${message.bad ? " bad" : ""}`} role={message.bad ? "alert" : "status"}>{message.words}</p>}
    {second.prompt}
    <form className="phone-add" onSubmit={take}>
      <label><span>Code from the other owner</span><input maxLength={20} value={code} onChange={event => setCode(tidyMoveCode(event.target.value))} placeholder="ABCDE-23456" autoComplete="off" autoCapitalize="characters" spellCheck={false} required minLength={11} /></label>
      <button type="submit" className="button raised" disabled={busy || code.length !== 11}>{busy ? "One moment…" : "Move it here"}</button>
    </form>
  </div>;
}
