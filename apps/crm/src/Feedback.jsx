import { useEffect, useRef, useState } from "react";
import { useCrm } from "./context.jsx";
import { Button, Field, Modal } from "./ui.jsx";
import { pageOf, sendFeedback } from "./remote/feedback.ts";

/** "Send feedback" (D295): what the person types goes to Caller Whale's staff with the page's name and the app's version. */
export function Feedback({ onClose }) {
  const { notify } = useCrm();
  const [page] = useState(() => pageOf(window.location.hash));
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const field = useRef(null);
  useEffect(() => field.current?.focus(), []); // after the dialog opened, which goes to its first button
  async function send(event) {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await sendFeedback(note.trim(), page);
      notify("Thank you. We read every note.");
      onClose();
    } catch (reason) {
      setError(reason.message);
      setBusy(false);
    }
  }
  return (
    <Modal title="Send feedback" onClose={onClose}>
      <form onSubmit={send}>
        <Field label="What went wrong, or what should be better?" help="Caller Whale gets your note, the name of this page and the app version. Please leave out lead names and phone numbers.">
          <textarea ref={field} value={note} rows={5} maxLength={3000} required onChange={event => setNote(event.target.value)} />
        </Field>
        {error && (
          <p className="notice" role="alert">
            {error}
          </p>
        )}
        <div className="row confirm-actions">
          <Button type="button" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" variant="primary" disabled={busy || note.trim().length < 3}>
            {busy ? "Sending…" : "Send"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
