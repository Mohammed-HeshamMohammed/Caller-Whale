import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { Badge, Button, Card, Select } from "./ui.jsx";

const when = value => (value ? new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }) : "—");
const percent = (score, max) => (max ? Math.round((score / max) * 100) + "%" : "—");

/** The checklist of one review: each item ticked or not, with its points. */
function ReviewItems({ items, answers }) {
  return (
    <ul className="qa-items">
      {(items || []).map(item => <li key={item.key} className={answers?.[item.key] ? "done" : ""}>{answers?.[item.key] ? "✓" : "✗"} {item.label} <small className="muted">({item.points})</small></li>)}
    </ul>
  );
}

/** A caller's own reviews: score, the checklist and the comment, marked seen once opened. */
export function MyReviews() {
  const [data, setData] = useState(null);
  const [open, setOpen] = useState("");
  const load = () => api.qaReviews().then(setData, () => setData({ reviews: [] }));
  useEffect(() => { void load(); }, []);
  const reviews = data?.reviews || [];
  if (!reviews.length) return null;
  const unseen = reviews.filter(review => !review.seen_at).length;
  const show = review => {
    setOpen(open === review.id ? "" : review.id);
    if (!review.seen_at) api.seeQaReview(review.id).then(load, () => undefined);
  };
  return (
    <Card title="Call reviews" subtitle={unseen ? `${unseen} new from your team lead.` : "What your team lead said about your calls."} className="qa-card">
      <ul className="qa-reviews">
        {reviews.slice(0, 10).map(review => (
          <li key={review.id}>
            <button type="button" className="qa-review-head" aria-expanded={open === review.id} onClick={() => show(review)}>
              <strong>{review.lead_name}</strong> <span className="muted">{when(review.occurred_at)}</span> <Badge tone={review.score >= review.max_score * 0.8 ? "good" : ""}>{percent(review.score, review.max_score)}</Badge>{!review.seen_at && <Badge tone="peach">New</Badge>}
            </button>
            {open === review.id && (
              <div className="qa-review-body">
                <p className="muted">{review.scorecard_name} · reviewed by {review.reviewer_name || "your team lead"}</p>
                <ReviewItems items={review.items} answers={review.answers} />
                {review.comment && <blockquote>{review.comment}</blockquote>}
                {review.recording_url && <audio controls preload="none" src={review.recording_url} />}
              </div>
            )}
          </li>
        ))}
      </ul>
    </Card>
  );
}

/** Quality, for those who manage callers: scorecards, the calls to review and the reviews given. */
export function Quality() {
  const [cards, setCards] = useState(null);
  const [calls, setCalls] = useState([]);
  const [reviews, setReviews] = useState(null);
  const [onlyReached, setOnlyReached] = useState(true);
  const [reviewing, setReviewing] = useState(null);
  const [cardID, setCardID] = useState("");
  const [answers, setAnswers] = useState({});
  const [comment, setComment] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [draft, setDraft] = useState({ name: "", team_id: "", items: "Said who they are and why they called\nAsked for the decision maker\nConfirmed the property\nSet a clear next step" });

  const loadCards = () => api.qaScorecards().then(setCards, () => setCards({ scorecards: [] }));
  const loadCalls = () => api.qaCalls(onlyReached).then(answer => setCalls(answer.calls || []), () => setCalls([]));
  const loadReviews = () => api.qaReviews().then(setReviews, () => setReviews({ reviews: [], averages: [] }));
  useEffect(() => { void loadCards(); void loadReviews(); }, []);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- reloads when the filter changes
  useEffect(() => { void loadCalls(); }, [onlyReached]);

  const scorecards = cards?.scorecards || [];
  const canMake = Boolean(cards?.can_make_agency) || (cards?.managed_team_ids || []).length > 0;
  if (cards && !canMake && !calls.length && !scorecards.length) return null;
  const card = scorecards.find(item => item.id === (cardID || scorecards[0]?.id));

  const start = call => { setReviewing(call); setAnswers({}); setComment(""); setMessage(""); setCardID(scorecards[0]?.id || ""); };
  const submit = async event => {
    event.preventDefault();
    if (!card) return;
    setBusy(true); setMessage("");
    try {
      const result = await api.addQaReview({ call_id: reviewing.id, scorecard_id: card.id, answers, comment });
      setMessage(`Review saved: ${percent(result.score, result.max_score)}. The caller sees it on their overview.`);
      setReviewing(null);
      await Promise.all([loadCalls(), loadReviews()]);
    } catch (reason) { setMessage(reason?.message || "The review could not be saved."); }
    setBusy(false);
  };
  const makeCard = async event => {
    event.preventDefault();
    const items = draft.items.split("\n").map(line => line.trim()).filter(Boolean).map(label => ({ label, points: 1 }));
    setBusy(true); setMessage("");
    try {
      await api.saveQaScorecard({ name: draft.name, team_id: cards?.can_make_agency ? draft.team_id : draft.team_id || cards?.managed_team_ids?.[0] || "", items });
      setDraft(current => ({ ...current, name: "" }));
      await loadCards();
      setMessage("Scorecard saved.");
    } catch (reason) { setMessage(reason?.message || "The scorecard could not be saved."); }
    setBusy(false);
  };
  const removeCard = async item => {
    if (!confirm(`Remove the scorecard "${item.name}"? Reviews already given keep it.`)) return;
    try { await api.removeQaScorecard(item.id); await loadCards(); } catch (reason) { setMessage(reason?.message || "Could not remove it."); }
  };
  const averages = new Map((reviews?.averages || []).map(row => [row.agent_id, row]));

  return (
    <Card title="Call quality" subtitle="Score your callers' calls against a checklist. They see the score and your comment." className="qa-card">
      {message && <p className="notice" role="status">{message}</p>}
      {reviewing && (
        <form className="qa-review-form" onSubmit={submit}>
          <h3>Review: {reviewing.lead_name} · {when(reviewing.occurred_at)} · {reviewing.outcome}</h3>
          {reviewing.recording_url ? <audio controls preload="none" src={reviewing.recording_url} /> : <p className="muted">This call has no recording.</p>}
          {scorecards.length > 1 && <label>Scorecard<Select aria-label="Scorecard" value={card?.id || ""} onChange={event => { setCardID(event.target.value); setAnswers({}); }}>{scorecards.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}</Select></label>}
          {card ? (card.items || []).map(item => (
            <label key={item.key} className="qa-check"><input type="checkbox" checked={Boolean(answers[item.key])} onChange={event => setAnswers(current => ({ ...current, [item.key]: event.target.checked }))} /> {item.label} <small className="muted">({item.points})</small></label>
          )) : <p className="muted">Make a scorecard first.</p>}
          <label>Comment for the caller<textarea rows={3} maxLength={4000} value={comment} onChange={event => setComment(event.target.value)} /></label>
          <div className="qa-actions"><Button variant="primary" disabled={busy || !card}>{busy ? "Saving…" : "Save review"}</Button><Button onClick={() => setReviewing(null)}>Cancel</Button></div>
        </form>
      )}
      <div className="qa-section">
        <div className="qa-section-head"><h3>Calls to review</h3><label className="qa-check"><input type="checkbox" checked={onlyReached} onChange={event => setOnlyReached(event.target.checked)} /> Only calls where someone answered</label></div>
        {calls.length === 0 ? <p className="muted">No calls from your people in the last 30 days.</p> : (
          <div className="table-scroll"><table><thead><tr><th>When</th><th>Lead</th><th>Outcome</th><th>Recording</th><th><span className="sr-only">Action</span></th></tr></thead><tbody>
            {calls.slice(0, 30).map(call => <tr key={call.id}><td>{when(call.occurred_at)}</td><td>{call.lead_name}</td><td>{call.outcome}</td><td>{call.recording_url ? "Yes" : "—"}</td><td>{call.reviewed ? <Badge tone="good">Reviewed</Badge> : <button type="button" className="text-button" disabled={!scorecards.length} onClick={() => start(call)}>Review</button>}</td></tr>)}
          </tbody></table></div>
        )}
      </div>
      {(reviews?.averages || []).length > 0 && (
        <div className="qa-section"><h3>Scores, last 30 days</h3>
          <ul className="qa-averages">{[...averages.values()].map(row => <li key={row.agent_id}><span>{(reviews.reviews.find(review => review.agent_id === row.agent_id) || {}).agent_name || "Caller"}</span> <strong>{row.percent ?? "—"}%</strong> <small className="muted">{row.reviews} reviews</small></li>)}</ul>
        </div>
      )}
      {canMake && (
        <div className="qa-section"><h3>Scorecards</h3>
          {scorecards.length > 0 && <ul className="qa-cards">{scorecards.map(item => <li key={item.id}><strong>{item.name}</strong> <small className="muted">{(item.items || []).length} items{item.team_id ? " · team" : " · agency"}</small> <button type="button" className="text-button" onClick={() => void removeCard(item)}>Remove</button></li>)}</ul>}
          <form className="qa-card-form" onSubmit={makeCard}>
            <label>Name<input required maxLength={120} value={draft.name} onChange={event => setDraft(current => ({ ...current, name: event.target.value }))} placeholder="Opening and qualifying" /></label>
            <label>Items, one per line<textarea rows={4} value={draft.items} onChange={event => setDraft(current => ({ ...current, items: event.target.value }))} /></label>
            <Button variant="primary" disabled={busy}>Save scorecard</Button>
          </form>
        </div>
      )}
    </Card>
  );
}
