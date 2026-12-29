import { useEffect, useState, type FormEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import { gatewayCall } from "./ReviewsInbox.tsx";
import { downloadCsv } from "./staff-health.ts";
import { Loading } from "./ui.tsx";

const PATH = "/api/v1/platform/do-not-call/numbers";
const words = (key: string) => (key.length === 10 ? `(${key.slice(0, 3)}) ${key.slice(3, 6)}-${key.slice(6)}` : key);
const kindWords = (kind: string) => (kind === "complainer" ? "Known complainer" : "No calls from anyone");
const statusWords = (item: any) => (item.confirmed_at ? "Blocked for every agency" : "Waiting to be confirmed");

/** The numbers in a pasted list or a file: one on each line, or separated by commas. */
export const numbersIn = (text: string) => text.split(/[\n\r,;\t]+/).map(part => part.trim()).filter(part => part.replace(/\D/g, "").length >= 7 && !/[a-z]/i.test(part));

/** Caller Whale's do-not-call database: every number in it, a download of them all, and adding more. */
export function SharedNumbers({ auth, canAct }: { auth: Auth; canAct: boolean }) {
  const [search, setSearch] = useState("");
  const [page, setPage] = useState<{ numbers: any[]; next: string } | null>(null);
  const [text, setText] = useState("");
  const [kind, setKind] = useState("complainer");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [again, setAgain] = useState(0);
  const ask = (after: string): Promise<{ numbers: any[]; next: string }> => gatewayCall(auth, "GET", `${PATH}?q=${encodeURIComponent(search.replace(/\D/g, ""))}&after=${after}`);
  const work = async (job: () => Promise<void>) => {
    setBusy(true); setMessage("");
    try { await job(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "That could not be done."); }
    setBusy(false);
  };

  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => ask("").then(found => live && setPage(found), error => live && setMessage(error.message)), search ? 300 : 0);
    return () => { live = false; clearTimeout(timer); };
  }, [search, again]);

  const download = () => work(async () => {
    const all: any[] = [];
    let after = "";
    do {
      const found: { numbers: any[]; next: string } = await gatewayCall(auth, "GET", `${PATH}?after=${after}`);
      all.push(...found.numbers);
      after = found.next;
    } while (after);
    downloadCsv("callerwhale-do-not-call", [["Number", "Kind", "Status", "Agencies that reported it", "Added", "Note"],
      ...all.map(item => [item.phone_key, kindWords(item.kind), statusWords(item), item.agencies, item.created_at.slice(0, 10), item.note])]);
  });

  const add = (event: FormEvent) => {
    event.preventDefault();
    const numbers = numbersIn(text);
    if (!numbers.length) return setMessage("No phone numbers were found in that.");
    if (!confirm(`Block ${numbers.length.toLocaleString()} ${numbers.length === 1 ? "number" : "numbers"} from calls and texts for every agency?`)) return;
    void work(async () => {
      let added = 0, already = 0, invalid = 0;
      for (let at = 0; at < numbers.length; at += 5000) {
        const result = await gatewayCall(auth, "POST", PATH, { numbers: numbers.slice(at, at + 5000), kind, note });
        added += result.added; already += result.already; invalid += result.invalid;
      }
      setText(""); setAgain(n => n + 1);
      setMessage(`${added.toLocaleString()} added, ${already.toLocaleString()} already there, ${invalid.toLocaleString()} not ten-digit numbers.`);
    });
  };

  return <>
    <h3>All numbers</h3>
    <p className="muted">Every agency is checked against these. Leads with a blocked number stay in their lists, marked do not call.</p>
    {message && <p className="notice" role="status">{message}</p>}
    <div className="invitation-row-actions">
      <input maxLength={40} type="search" value={search} onChange={event => setSearch(event.target.value)} placeholder="Search by number" aria-label="Search by number" />
      <button type="button" className="staff-text-button" disabled={busy} onClick={() => void download()}>Download all (CSV)</button>
    </div>
    {page === null ? <Loading kind="table" /> : page.numbers.length === 0 ? <p className="muted">{search ? "No number matches." : "No numbers yet."}</p> : <div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Number</th><th>Kind</th><th>Status</th><th>Agencies</th><th>Note</th></tr></thead><tbody>
      {page.numbers.map(item => <tr key={item.id}><td>{words(item.phone_key)}</td><td>{kindWords(item.kind)}</td><td>{statusWords(item)}</td><td>{item.agencies} {item.agencies === 1 ? "agency" : "agencies"}</td><td className="reviews-text">{item.note || "—"}</td></tr>)}
    </tbody></table></div>}
    {page?.next && <button type="button" className="staff-text-button" disabled={busy} onClick={() => void work(async () => { const more = await ask(page.next); setPage({ numbers: [...page.numbers, ...more.numbers], next: more.next }); })}>Show more</button>}
    {canAct && <form className="invite-form" onSubmit={add}>
      <h3>Add numbers</h3>
      <p className="notice subtle">Never add numbers from the National Do Not Call Registry: each agency must use its own registry access.</p>
      <div className="invite-grid">
        <label>Numbers, one on each line<textarea maxLength={500000} rows={4} value={text} onChange={event => setText(event.target.value)} /></label>
        <label>Or a .txt or .csv file of numbers<input type="file" accept=".txt,.csv" onChange={event => { const file = event.target.files?.[0]; if (!file) return; if (file.size > 5 * 1048576) setMessage("That file is over 5 MB. Split it and add each part."); else void file.text().then(words => words.includes("\0") ? setMessage("That file is not a text list.") : setText(words)); }} /></label>
      </div>
      <div className="invite-grid">
        <label>Kind<select value={kind} onChange={event => setKind(event.target.value)}><option value="complainer">Known complainer</option><option value="anyone">No calls from anyone</option></select></label>
        <label>Where they come from<input value={note} onChange={event => setNote(event.target.value)} minLength={3} maxLength={500} required /></label>
      </div>
      <button type="submit" className="button primary" disabled={busy || !text.trim()}>Add and block</button>
    </form>}
  </>;
}
