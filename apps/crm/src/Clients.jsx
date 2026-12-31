import { useEffect, useState } from "react";
import { capability, closesLabel, dayLabel, notSentYet } from "./model.ts";
import { useCrm } from "./context.jsx";
import { SITE, api } from "./remote/api.ts";
import { clientOf, clientPeople, dealTotals, linkChanges, partnersApart, shareChoices, workingClients } from "./clients.ts";
import { Badge, Button, Card, Checkbox, Empty, Field, Modal, count, money } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const counted = (number, one) => `${number} ${one}${number === 1 ? "" : "s"}`;

const dealWords = deal => [deal.amount ? money(deal.amount) : "No price yet", deal.stage, ...(deal.closeDate ? [closesLabel(deal.closeDate)] : [])].join(" · ");

/** On a lead's page, for the client: the deal the agency shared with them. */
export function SharedDeal({ deal }) {
  return (
    <Card title="The deal">
      <div className="shared-deal">
        <strong>{deal.amount ? money(deal.amount) : "No price yet"}</strong>
        <Badge tone={deal.stage === "Closed won" ? "good" : undefined}>{deal.stage}</Badge>
      </div>
      {deal.closeDate && <p className="muted">{deal.stage.startsWith("Closed") ? "Closing date" : "Expected to close"}: {dayLabel(deal.closeDate)}</p>}
    </Card>
  );
}

/** On a client's Overview: the totals of the agency's work for them. Somebody linked to no client, or whose client has no list yet, has the
 * totals of the deals shared with them; nothing shows while there is neither. */
export function ClientFigures() {
  const { state } = useCrm();
  const [work, setWork] = useState(null);
  const changed = state.leads.length + state.deals.map(deal => deal.id + deal.stage + deal.amount).join(); // asked again when the records at hand change
  useEffect(() => {
    let live = true;
    api
      .clients()
      .then(mine => mine[0] && api.clientSummary(mine[0].id))
      .then(found => live && setWork(found?.leads ? found : null), () => {}); // not known (offline): the shared deals' totals
    return () => {
      live = false;
    };
  }, [changed]);
  const deals = work?.deals || dealTotals(state.deals);
  if (!work && !deals.open && !deals.won) return null;
  const rows = [
    ...(work ? [["Leads in your lists", count(work.leads)], ["Calls made", count(work.calls)]] : []),
    [counted(deals.open, "open deal"), money(deals.open_value)],
    [counted(deals.won, "deal") + " won", money(deals.won_value)],
  ];
  return (
    <Card title={work ? "Your work in numbers" : "Your deals in numbers"} subtitle={work ? "Everything your project team does for you, shared here or not." : "The deals your project team shared with you."}>
      <dl className="client-figures">
        {rows.map(([label, value]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </Card>
  );
}

/** Settings → Clients: who the agency works for, the people who joined for each, and the teams on their work (crm-core clients.go). */
export function Clients({ notify }) {
  const { state } = useCrm();
  const [clients, setClients] = useState(null);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState(null); // a client, or {} for a new one
  const load = () => api.clients().then(setClients, reason => setError(reason?.message || "The clients could not be loaded."));
  useEffect(() => void load(), []);
  const { people = [], teams = [] } = state.remote;
  const nameOf = (list, id) => list.find(item => item.id === id)?.name;
  const about = client => {
    const names = (client.members || []).map(member => nameOf(people, member.user_id)).filter(Boolean);
    const working = (client.team_ids || []).map(id => nameOf(teams, id)).filter(Boolean);
    return [names.join(", ") || "Nobody linked yet", ...(working.length ? [working.join(", ")] : []), counted(client.leads || 0, "lead")].join(" · ");
  };
  const shown = workingClients(clients || []);
  return (
    <>
      <Card
        title="Clients"
        subtitle="Who you work for. Their people see the leads you share, and totals of your work for them: leads, calls, and deals with their value."
        action={<Button variant="primary" onClick={() => setEditing({})}>Add client</Button>}
      >
        {error && <p className="notice bad" role="alert">{error}</p>}
        {!clients && !error && <SkeletonLines />}
        {shown.map(client => (
          <div className="list-row" key={client.id}>
            <div>
              <strong>{client.name}</strong>
              <small>{about(client)}</small>
            </div>
            <Button aria-label={"Change " + client.name} onClick={() => setEditing(client)}>Change</Button>
          </div>
        ))}
        {clients && !shown.length && <Empty title="No clients yet">You can share a lead from its page without adding anything here. Add your clients when you work for more than one, to keep their leads apart.</Empty>}
      </Card>
      {editing && (
        <ClientForm
          client={editing}
          clients={clients || []}
          onClose={() => {
            setEditing(null);
            void load();
          }}
          onSaved={name => {
            setEditing(null);
            void load();
            notify(`${name} is saved`);
          }}
        />
      )}
    </>
  );
}

function ClientForm({ client, clients, onClose, onSaved }) {
  const { state } = useCrm();
  const people = clientPeople(state.remote.people || []);
  const teams = state.remote.teams || [];
  // What the server has: kept up with as each part is saved, so that trying again after a failure sends only what is left.
  const [kept, setKept] = useState({ id: client.id || "", name: client.name || "", members: (client.members || []).map(member => member.user_id), teams: client.team_ids || [] });
  const [name, setName] = useState(kept.name);
  const [members, setMembers] = useState(kept.members);
  const [working, setWorking] = useState(kept.teams);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const pick = set => (id, on) => set(current => (on ? [...current, id] : current.filter(item => item !== id)));
  async function save(event) {
    event.preventDefault();
    setSaving(true);
    setError("");
    const now = { ...kept };
    try {
      if (!now.id) Object.assign(now, { id: (await api.addClient(name.trim())).id, name: name.trim() });
      else if (now.name !== name.trim()) now.name = (await api.renameClient(now.id, name.trim())).name;
      for (const [kind, wanted] of [["members", members], ["teams", working]])
        for (const change of linkChanges(now[kind], wanted)) {
          await api.linkClient(now.id, kind, change.id, change.linked);
          now[kind] = change.linked ? [...now[kind], change.id] : now[kind].filter(id => id !== change.id);
        }
      onSaved(now.name);
    } catch (reason) {
      setKept(now);
      setError(reason?.message || "The client could not be saved.");
      setSaving(false);
    }
  }
  return (
    <Modal title={client.id ? "Change client" : "Add client"} onClose={onClose}>
      <form className="settings-form" onSubmit={save}>
        {error && <p className="notice bad" role="alert">{error}</p>}
        <Field label="Client's name">
          <input value={name} maxLength={120} onChange={event => setName(event.target.value)} placeholder="Blue Door Homes" required />
        </Field>
        <div className="client-links" role="group" aria-label="Their people">
          <strong>Their people</strong>
          {people.map(person => {
            const other = clientOf(clients.filter(item => item.id !== kept.id), person.id);
            return <Checkbox key={person.id} label={other ? `${person.name} (with ${other.name})` : person.name} checked={members.includes(person.id)} disabled={saving || Boolean(other)} onChange={event => pick(setMembers)(person.id, event.target.checked)} />;
          })}
          {!people.length && (
            <small className="muted">
              Nobody has joined as a client yet. The owner invites them in <a className="text-link" href={`${SITE}/dashboard#team`} target="_blank" rel="noopener noreferrer">Manage access</a> with the role Client / partner.
            </small>
          )}
        </div>
        {teams.length > 0 && (
          <div className="client-links" role="group" aria-label="Teams on their work">
            <strong>Teams on their work</strong>
            {teams.map(team => <Checkbox key={team.id} label={team.name} checked={working.includes(team.id)} disabled={saving} onChange={event => pick(setWorking)(team.id, event.target.checked)} />)}
          </div>
        )}
        <div className="row confirm-actions">
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="primary" disabled={saving || !name.trim()}>{saving ? "Saving…" : "Save client"}</Button>
        </div>
      </form>
    </Modal>
  );
}

/** Whether a note can be shared with partners apart from the client. Not known (offline) counts as yes: neither choice is lost. */
export function usePartnersApart(asked) {
  const [apart, setApart] = useState(false);
  useEffect(() => {
    if (!asked) return;
    let live = true;
    api.clients().then(listed => live && setApart(partnersApart(listed)), () => live && setApart(true));
    return () => {
      live = false;
    };
  }, [asked]);
  return apart;
}

/** On a lead's page, for whoever hands out leads: who outside the agency sees it. No client has to be set up first; while nobody has joined as
 * one, the owner, who invites, is told how. */
export function LeadShare({ lead, notify }) {
  const { state, dispatch } = useCrm();
  const [clients, setClients] = useState([]);
  const [shares, setShares] = useState(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [dealShared, setDealShared] = useState(null); // what was just chosen, until the records say it too
  const known = Boolean(state.deals.find(item => item.leadId === lead.id)?.shared);
  useEffect(() => setDealShared(null), [known]);
  const may = Boolean(state.remote) && capability(state, "assign");
  const waits = notSentYet(state, lead.id); // asked once the server has the lead
  useEffect(() => {
    if (!may || waits) return;
    let live = true;
    Promise.all([api.leadShares(lead.id), api.clients()]).then(
      ([found, listed]) => live && (setShares(found), setClients(listed)),
      reason => live && setError(reason?.message || "Who sees this lead could not be loaded."),
    );
    return () => {
      live = false;
    };
  }, [may, waits, lead.id]);
  const choices = shares ? shareChoices(shares, clients, state.remote?.people || []) : [];
  // One deal to a lead. Its switch shows once a client sees the lead; a partner is never sent a deal.
  const deal = capability(state, "finance") && choices.some(choice => choice.shared && !choice.partner) ? state.deals.find(item => item.leadId === lead.id) : null;
  const invites = Boolean(shares) && !choices.length && Boolean(state.remote?.roles?.includes("owner"));
  if (!may || (!choices.length && !invites && !error)) return null;
  async function change(choice, shared) {
    setSaving(true);
    setError("");
    try {
      await api.shareLead(lead.id, choice.userId, shared);
      setShares(current =>
        choice.userId
          ? { ...current, user_ids: shared ? [...current.user_ids, choice.userId] : current.user_ids.filter(id => id !== choice.userId) }
          : { ...current, shared_with_client: shared },
      );
      dispatch({ type: "SYNC" }); // the notes' "who sees this" follows
      notify(shared ? `${choice.label} can now see this lead` : `${choice.label} no longer sees this lead`);
    } catch (reason) {
      setError(reason?.message || "That could not be saved. Try again.");
    }
    setSaving(false);
  }
  async function changeDeal(shared) {
    setSaving(true);
    setError("");
    try {
      await api.shareDeal(deal.id, shared);
      setDealShared(shared);
      dispatch({ type: "SYNC" });
      notify(shared ? "The client can now see this deal" : "The client no longer sees this deal");
    } catch (reason) {
      setError(reason?.message || "That could not be saved. Try again.");
    }
    setSaving(false);
  }
  return (
    <Card title="Share with a client" subtitle="They see the property, its stage, and the notes, tasks and documents you share. Never the phone number or the calls.">
      {error && <p className="notice bad" role="alert">{error}</p>}
      <div className="client-links">
        {choices.map(choice => (
          <div key={choice.userId}>
            <Checkbox label={choice.label} checked={choice.shared} disabled={saving} onChange={event => change(choice, event.target.checked)} />
            {choice.help && <small className="muted">{choice.help}</small>}
          </div>
        ))}
        {deal && (
          <div>
            <Checkbox label="Show them the deal" checked={dealShared ?? Boolean(deal.shared)} disabled={saving} onChange={event => changeDeal(event.target.checked)} />
            <small className="muted">{dealWords(deal)}. Your fee is never shown.</small>
          </div>
        )}
      </div>
      {invites && (
        <>
          <p className="muted">Nobody has joined as a client yet. Invite yours with the role Client / partner, then turn on sharing here.</p>
          <a className="button" href={`${SITE}/dashboard#team`} target="_blank" rel="noopener noreferrer">Invite a client</a>
        </>
      )}
    </Card>
  );
}
