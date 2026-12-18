import { useEffect, useState } from "react";
import { api } from "./remote/api.ts";
import { useCrm } from "./context.jsx";
import { Badge, Button, Card, Checkbox, DataTable, Modal, Select, useTableView } from "./ui.jsx";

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

const SAMPLE_ITEMS = ["Said who they are and why they called", "Asked for the decision maker", "Confirmed the property", "Set a clear next step"];

/** The window that makes a scorecard: its name, whether it is the agency's or one team's, and its lines with points each. */
function ScorecardForm({ cards, teams, onSaved, onClose }) {
  const agency = Boolean(cards?.can_make_agency);
  const managed = teams.filter(team => (cards?.managed_team_ids || []).includes(team.id));
  const choices = agency ? teams : managed;
  const [name, setName] = useState("");
  const [teamID, setTeamID] = useState(agency ? "" : managed[0]?.id || "");
  const [items, setItems] = useState(SAMPLE_ITEMS.map(label => ({ label, points: 1 })));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const set = (index, change) => setItems(current => current.map((item, at) => (at === index ? { ...item, ...change } : item)));
  const total = items.reduce((sum, item) => sum + (Number(item.points) || 0), 0);
  const save = async event => {
    event.preventDefault();
    const lines = items.map(item => ({ label: item.label.trim(), points: Number(item.points) })).filter(item => item.label);
    if (!lines.length) return setError("Add at least one line.");
    if (lines.some(item => !Number.isInteger(item.points) || item.points < 1 || item.points > 100)) return setError("Each line is worth 1 to 100 points.");
    setBusy(true);
    setError("");
    try {
      await api.saveQaScorecard({ name: name.trim(), team_id: teamID, items: lines });
      onSaved(`Scorecard "${name.trim()}" saved.`);
    } catch (reason) {
      setError(reason?.message || "The scorecard could not be saved.");
      setBusy(false);
    }
  };
  return (
    <Modal title="New scorecard" onClose={onClose}>
      <form className="qa-card-form" onSubmit={save}>
        <label>Name<input required maxLength={120} value={name} onChange={event => setName(event.target.value)} placeholder="Opening and qualifying" /></label>
        {(agency || managed.length > 1) && (
          <label>
            For
            <Select aria-label="For" value={teamID} onChange={event => setTeamID(event.target.value)}>
              {agency && <option value="">The whole agency</option>}
              {choices.map(team => <option key={team.id} value={team.id}>{team.name}</option>)}
            </Select>
          </label>
        )}
        <fieldset className="qa-lines">
          <legend>What the caller should do, and what each is worth</legend>
          {items.map((item, index) => (
            <div key={index} className="qa-line">
              <input aria-label={`Line ${index + 1}`} maxLength={200} value={item.label} onChange={event => set(index, { label: event.target.value })} placeholder="Asked for the decision maker" />
              <input aria-label={`Points for line ${index + 1}`} type="number" min="1" max="100" value={item.points} onChange={event => set(index, { points: event.target.value })} />
              <span className="muted">pts</span>
              <button type="button" className="text-button" aria-label={`Remove line ${index + 1}`} onClick={() => setItems(current => current.filter((_, at) => at !== index))}>Remove</button>
            </div>
          ))}
          <div className="qa-line-foot">
            <Button onClick={() => setItems(current => [...current, { label: "", points: 1 }])}>Add a line</Button>
            <span className="muted">{total} points in all</span>
          </div>
        </fieldset>
        {error && <p className="notice bad" role="alert">{error}</p>}
        <div className="qa-actions">
          <Button type="submit" variant="primary" disabled={busy}>{busy ? "Saving…" : "Save scorecard"}</Button>
          <Button onClick={onClose}>Cancel</Button>
        </div>
      </form>
    </Modal>
  );
}

/** Quality, for those who manage callers: scorecards, the calls to review and the reviews given. A caller sees their own reviews. */
export function Quality() {
  const { state } = useCrm();
  const teams = state.remote?.teams || [];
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
  const [making, setMaking] = useState(false);

  const loadCards = () => api.qaScorecards().then(setCards, () => setCards({ scorecards: [] }));
  const loadCalls = () => api.qaCalls(onlyReached).then(answer => setCalls(answer.calls || []), () => setCalls([]));
  const loadReviews = () => api.qaReviews().then(setReviews, () => setReviews({ reviews: [], averages: [] }));
  useEffect(() => { void loadCards(); void loadReviews(); }, []);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- reloads when the filter changes
  useEffect(() => { void loadCalls(); }, [onlyReached]);

  const scorecards = cards?.scorecards || [];
  const canMake = Boolean(cards?.can_make_agency) || (cards?.managed_team_ids || []).length > 0;
  const table = useTableView(
    calls,
    {
      when: { value: call => new Date(call.occurred_at).getTime() },
      lead: { value: call => call.lead_name },
      outcome: { value: call => call.outcome },
      recording: { value: call => (call.recording_url ? 1 : 0) },
    },
    "team-qa-calls",
  );
  // Someone who reviews no one (a caller) sees the reviews of their own calls instead.
  if (cards && !canMake && !calls.length && !scorecards.length) return <MyReviews />;
  const card = scorecards.find(item => item.id === (cardID || scorecards[0]?.id));

  const start = call => { setReviewing(reviewing?.id === call.id ? null : call); setAnswers({}); setComment(""); setMessage(""); setCardID(scorecards[0]?.id || ""); };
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
  const removeCard = async item => {
    if (!confirm(`Remove the scorecard "${item.name}"? Reviews already given keep it.`)) return;
    try { await api.removeQaScorecard(item.id); await loadCards(); } catch (reason) { setMessage(reason?.message || "Could not remove it."); }
  };
  const teamName = id => teams.find(team => team.id === id)?.name || "a team";
  const averages = new Map((reviews?.averages || []).map(row => [row.agent_id, row]));
  const reviewForm = call => (
    <form className="qa-review-form" onSubmit={submit}>
      <h3>Review: {call.lead_name} · {when(call.occurred_at)} · {call.outcome}</h3>
      {call.recording_url ? <audio controls preload="none" src={call.recording_url} /> : <p className="muted">This call has no recording.</p>}
      {scorecards.length > 1 && <label>Scorecard<Select aria-label="Scorecard" value={card?.id || ""} onChange={event => { setCardID(event.target.value); setAnswers({}); }}>{scorecards.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}</Select></label>}
      {card ? (card.items || []).map(item => (
        <label key={item.key} className="qa-check"><input type="checkbox" checked={Boolean(answers[item.key])} onChange={event => setAnswers(current => ({ ...current, [item.key]: event.target.checked }))} /> {item.label} <small className="muted">({item.points})</small></label>
      )) : <p className="muted">Make a scorecard first.</p>}
      <label>Comment for the caller<textarea rows={3} maxLength={4000} value={comment} onChange={event => setComment(event.target.value)} /></label>
      <div className="qa-actions"><Button type="submit" variant="primary" disabled={busy || !card}>{busy ? "Saving…" : "Save review"}</Button><Button onClick={() => setReviewing(null)}>Cancel</Button></div>
    </form>
  );

  return (
    <Card title="Call quality" subtitle="Score your callers' calls against a checklist. They see the score and your comment." className="qa-card">
      {message && <p className="notice" role="status">{message}</p>}
      <div className="qa-section">
        <div className="qa-section-head">
          <h3>Calls to review</h3>
          <Checkbox label="Only calls where someone answered" checked={onlyReached} onChange={event => setOnlyReached(event.target.checked)} />
        </div>
        {!scorecards.length && canMake && <p className="muted">Make a scorecard below to start reviewing.</p>}
        {calls.length === 0 ? <p className="muted">No calls from your people in the last 30 days.</p> : (
          <DataTable
            view={table}
            paged
            rowKey={call => call.id}
            rowClass={call => (reviewing?.id === call.id ? "selected" : "")}
            detail={call => (reviewing?.id === call.id ? reviewForm(call) : null)}
            columns={[
              { id: "when", label: "When", cell: call => when(call.occurred_at) },
              { id: "lead", label: "Lead", cell: call => call.lead_name },
              { id: "outcome", label: "Outcome", cell: call => call.outcome },
              { id: "recording", label: "Recording", cell: call => (call.recording_url ? "Yes" : "—") },
            ]}
            trailing={{
              head: <span className="sr-only">Action</span>,
              cell: call => (call.reviewed ? <Badge tone="good">Reviewed</Badge> : <button type="button" className="text-button" disabled={!scorecards.length} onClick={() => start(call)}>{reviewing?.id === call.id ? "Close" : "Review"}</button>),
            }}
          />
        )}
      </div>
      {(reviews?.averages || []).length > 0 && (
        <div className="qa-section"><h3>Scores, last 30 days</h3>
          <ul className="qa-averages">{[...averages.values()].map(row => <li key={row.agent_id}><span>{(reviews.reviews.find(review => review.agent_id === row.agent_id) || {}).agent_name || "Caller"}</span> <strong>{row.percent ?? "—"}%</strong> <small className="muted">{row.reviews} reviews</small></li>)}</ul>
        </div>
      )}
      {canMake && (
        <div className="qa-section">
          <div className="qa-section-head"><h3>Scorecards</h3><Button onClick={() => setMaking(true)}>New scorecard</Button></div>
          {scorecards.length === 0 ? <p className="muted">No scorecards yet.</p> : (
            <ul className="qa-cards">{scorecards.map(item => <li key={item.id}><strong>{item.name}</strong> <small className="muted">{(item.items || []).length} lines · {(item.items || []).reduce((sum, line) => sum + (line.points || 0), 0)} points · {item.team_id ? teamName(item.team_id) : "whole agency"}</small> <button type="button" className="text-button" onClick={() => void removeCard(item)}>Remove</button></li>)}</ul>
          )}
        </div>
      )}
      {making && <ScorecardForm cards={cards} teams={teams} onClose={() => setMaking(false)} onSaved={done => { setMaking(false); setMessage(done); void loadCards(); }} />}
    </Card>
  );
}
