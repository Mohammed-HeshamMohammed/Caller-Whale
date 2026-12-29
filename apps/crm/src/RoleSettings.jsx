import { useEffect, useState } from "react";
import { PencilSimple, Plus, ShieldCheck, Trash } from "@phosphor-icons/react";
import { api } from "./remote/api.ts";
import { ABILITIES, REACH, reachWords, roleKeyFrom, roleMay, roleProblem } from "./workspace-settings.ts";
import { Badge, Button, Card, Checkbox, ConfirmDialog, Field, Modal, Select } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const NEW = { key: "", name: "", capabilities: ["edit", "call"], scope: "own", second_step: false };

/** Settings → People & permissions: what each role may do, and the roles the agency makes itself. The server enforces every one of them. */
export function RoleSettings({ notify }) {
  const [roles, setRoles] = useState(null);
  const [chosen, setChosen] = useState("caller");
  const [error, setError] = useState("");
  const [form, setForm] = useState(null);
  const [removing, setRemoving] = useState(null);
  const load = () => api.roles().then(setRoles, reason => setError(reason?.message || "The roles could not be loaded."));
  useEffect(() => {
    let live = true;
    api.roles().then(answer => live && setRoles(answer), reason => live && setError(reason?.message || "The roles could not be loaded."));
    return () => {
      live = false;
    };
  }, []);
  const role = roles?.find(item => item.key === chosen) || roles?.[0];
  const own = role?.source === "custom";
  const may = role?.capabilities || [];

  async function remove() {
    const gone = removing;
    setRemoving(null);
    setError("");
    try {
      await api.removeRole(gone.key);
      setChosen("caller");
      await load();
      notify(`The role ${gone.name} is removed`);
    } catch (reason) {
      setError(reason?.message || "The role could not be removed.");
    }
  }

  return (
    <Card
      title="Roles"
      subtitle="What each role may do. The standard ones stay as they are; you can add your own beside them."
      action={
        roles && (
          <Button icon={Plus} onClick={() => setForm(NEW)}>
            New role
          </Button>
        )
      }
    >
      {error && <p className="notice bad" role="alert">{error}</p>}
      {!roles && !error && <SkeletonLines>Loading the roles…</SkeletonLines>}
      {role && (
        <>
          <Field label="Role">
            <Select aria-label="Role" value={role.key} onChange={event => setChosen(event.target.value)}>
              {roles.map(item => (
                <option value={item.key} key={item.key}>
                  {item.name + (item.source === "custom" ? " · your own" : "")}
                </option>
              ))}
            </Select>
          </Field>
          <div className="permission-scope">
            <ShieldCheck size={22} />
            <div>
              <strong>{may.includes("admin") ? "Sees everyone's leads and changes the agency's settings" : reachWords(role.scope)}</strong>
              <p>{own ? "Your own role. Give it to people on the Members page of your dashboard. Whoever has it uses a seat." : "A standard role."}</p>
            </div>
            {own && (
              <div className="row">
                <Button icon={PencilSimple} onClick={() => setForm(role)}>
                  Change
                </Button>
                <Button icon={Trash} onClick={() => setRemoving(role)}>
                  Remove
                </Button>
              </div>
            )}
          </div>
          <ul className="role-abilities">
            {ABILITIES.map(item => (
              <li key={item.id} className={roleMay(role, item.id) ? "" : "is-off"}>
                <span>{item.label}</span>
                <Badge tone={roleMay(role, item.id) ? "good" : ""}>{roleMay(role, item.id) ? "Yes" : "No"}</Badge>
              </li>
            ))}
          </ul>
        </>
      )}
      {form && (
        <RoleForm
          role={form}
          taken={roles.map(item => item.key)}
          onClose={() => setForm(null)}
          onSaved={async (key, name) => {
            setForm(null);
            await load();
            setChosen(key);
            notify(form.key ? `The role ${name} is changed` : `The role ${name} is ready to give to people`);
          }}
        />
      )}
      {removing && (
        <ConfirmDialog title={`Remove the role ${removing.name}?`} confirmLabel="Remove it" danger onConfirm={remove} onClose={() => setRemoving(null)}>
          Nobody can be given it any more. A role someone still has is not removed: give them another one first.
        </ConfirmDialog>
      )}
    </Card>
  );
}

function RoleForm({ role, taken, onClose, onSaved }) {
  const [name, setName] = useState(role.name);
  const [may, setMay] = useState(role.capabilities || []);
  const [scope, setScope] = useState(REACH.some(item => item.id === role.scope) ? role.scope : "own");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  async function save(event) {
    event.preventDefault();
    const abilities = may.filter(id => roleMay({ capabilities: may, scope }, id));
    const problem = role.key ? (abilities.length ? "" : "Choose at least one thing this role may do.") : roleProblem(name, abilities, taken);
    if (problem) return setError(problem);
    setSaving(true);
    setError("");
    const key = role.key || roleKeyFrom(name);
    try {
      await api.saveRole(key, { capabilities: abilities, scope, second_step: role.second_step });
    } catch (reason) {
      setSaving(false);
      return setError(reason?.message || "The role could not be saved.");
    }
    await onSaved(key, name.trim());
  }
  return (
    <Modal title={role.key ? role.name : "New role"} onClose={onClose}>
      <form className="settings-form" onSubmit={save}>
        {error && <p className="notice bad" role="alert">{error}</p>}
        {!role.key && (
          <Field label="Name">
            <input value={name} maxLength={40} placeholder="Senior closer" onChange={event => setName(event.target.value)} required />
          </Field>
        )}
        <Field label="Which leads" help={REACH.find(item => item.id === scope)?.help}>
          <Select aria-label="Which leads" value={scope} onChange={event => setScope(event.target.value)}>
            {REACH.map(item => (
              <option key={item.id} value={item.id}>
                {item.label}
              </option>
            ))}
          </Select>
        </Field>
        <div className="role-form-abilities">
          {ABILITIES.filter(item => item.id !== "rules" || scope === "organization").map(item => (
            <Checkbox key={item.id} label={item.label} checked={may.includes(item.id)} onChange={event => setMay(event.target.checked ? [...may, item.id] : may.filter(id => id !== item.id))} />
          ))}
        </div>
        <div className="row settings-actions">
          <Button type="submit" variant="primary" disabled={saving}>
            {saving ? "Saving…" : "Save role"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
