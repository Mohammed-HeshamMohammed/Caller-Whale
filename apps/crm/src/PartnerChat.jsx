import { useState } from "react";
import { useCrm } from "./context.jsx";
import { capability } from "./model.ts";
import { isTeam } from "./remote/messaging.ts";
import { Button, Checkbox, Empty, Modal } from "./ui.jsx";

// The conversation between a client and the agency (D137, D448). The messaging service opens it by itself and says who is in it, so
// nobody starts one here: these say why there is none yet, and let the owner and admins choose who of the agency takes part.

const NOT_YET = {
  loading: <p className="muted" role="status">Loading…</p>,
  error: <Empty title="Messages did not load">The server did not answer. This page keeps trying.</Empty>,
};

/** Why a client or partner has no conversation in the Inbox, and what they can do instead. */
export function PartnerEmpty() {
  const { state, navigate } = useCrm();
  const agency = state.remote.organization || "the agency";
  if (NOT_YET[state.chatStatus]) return NOT_YET[state.chatStatus];
  if (state.chatStatus === "ready") return <Empty title="Your conversation is not open yet">It opens by itself the next time someone at {agency} uses Caller Whale.</Empty>;
  // A partner who is no client's person, or a workspace without the chat service: what is said about a property is on the property.
  return (
    <Empty title="Write on the property itself" action={<Button onClick={() => navigate("work/leads")}>Shared properties</Button>}>
      Open a property shared with you and add a note. {agency} reads it there.
    </Empty>
  );
}

/** What the team reads under Partner while no client has a conversation they are in. */
export function NoPartnerChats() {
  const { state } = useCrm();
  return NOT_YET[state.chatStatus] || (
    <Empty title="No client conversations">
      {capability(state, "admin") ? "Each client gets one by itself, once their first person has signed in." : "The owner or an admin adds you to a client's conversation."}
    </Empty>
  );
}

const ALWAYS = ["owner", "solo", "admin"];

/** Who of the agency is in a client's conversation. The owner, admins and the client's own people always are. */
export function PartnerPeople({ thread, onClose }) {
  const { state, dispatch, notify } = useCrm();
  const inside = id => thread.memberIds.includes(String(id).toLowerCase());
  const team = state.remote.people.filter(isTeam);
  const choice = team.filter(person => !person.roles?.some(role => ALWAYS.includes(role)));
  const [chosen, setChosen] = useState(() => choice.filter(person => inside(person.id)).map(person => person.id));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const add = chosen.filter(id => !inside(id));
  const remove = choice.filter(person => inside(person.id) && !chosen.includes(person.id)).map(person => person.id);
  const save = async () => {
    setSaving(true);
    setError("");
    const refused = await dispatch({ type: "CHAT_MEMBERS", id: thread.id, add, remove });
    setSaving(false);
    if (refused) return setError(refused);
    notify("Saved who talks with " + thread.title);
    onClose();
  };
  return (
    <Modal title={"Who talks with " + thread.title} onClose={onClose}>
      <form
        className="poll-form"
        onSubmit={event => {
          event.preventDefault();
          void save();
        }}
      >
        <p className="muted">The client sees the names of the people in this conversation and everything written in it. The owner and admins are always in it.</p>
        {choice.length ? (
          <fieldset className="group-members">
            <legend>Also in it</legend>
            {choice.map(person => (
              <Checkbox key={person.id} label={person.name} checked={chosen.includes(person.id)} onChange={event => setChosen(event.target.checked ? [...chosen, person.id] : chosen.filter(id => id !== person.id))} />
            ))}
          </fieldset>
        ) : (
          <p className="muted">Nobody else is in the workspace yet.</p>
        )}
        {error && <p className="notice bad" role="alert">{error}</p>}
        <div className="poll-form-actions">
          <button type="submit" className="button primary" disabled={saving || !state.online || (!add.length && !remove.length)}>
            {saving ? "Saving…" : "Save"}
          </button>
        </div>
      </form>
    </Modal>
  );
}
