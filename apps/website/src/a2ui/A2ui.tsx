import { useId, useMemo, useState } from "react";
import { openCrm } from "../crm-url.ts";
import { chosenWorkspace, leaveFor, sectionsFor } from "../dashboard-link.ts";
import { go } from "../nav.tsx";
import { PLANS, planContact, saveMeeting } from "../pricing/plans.ts";
import { routeFor } from "../routes.ts";
import { boundTo, failing, fits, MAX_DEPTH, press, resolve, surfacesFrom, textOf, withValue, type Action, type Component, type Surface } from "./a2ui.ts";
import { AccountCard, ActivityTable, DashboardMenu, FeatureList, HelpResults, PlanCard, PlanTable, PriceList, StatusList, useChat, WorkspaceCard, type Chat } from "./parts.tsx";

// Draws the surfaces in an answer (a2ui.ts reads them). Words are only ever drawn as words: nothing a message holds becomes HTML, a link or code.

/** Where the page went: "page" somewhere that needs the room (the chat closes), "dashboard" to something to look at beside the chat. */
export type Went = "page" | "dashboard";
interface Props { busy: boolean; onAction: (action: Action) => void; onWent: (where: Went) => void }
type Done = { went?: Went; note?: string } | null;

/** Opens a dashboard section. False when this person's dashboard does not have it: they get its overview. */
const toDashboard = (chat: Chat, section: string): boolean => {
  const known = sectionsFor(chat, chosenWorkspace()).some(item => item.key === section);
  go(known && section !== "overview" ? `/dashboard#${section}` : "/dashboard");
  return known;
};

const FILLED = "Filled in on your dashboard. Check it and send it there.";

/** The functions a button may run in this page. None of them sends, saves or changes anything: that is the person's own press, on the page. */
const FUNCTIONS: Record<string, (args: Record<string, string>, chat: Chat) => Done> = {
  openMeetingRequest({ plan: id, pay, when = "", people = "" }) {
    const plan = PLANS.find(p => p.id === id && p.open);
    if (!plan) return null;
    saveMeeting({ plan: plan.id, when, people });
    go(planContact(plan, pay === "yearly" ? "yearly" : "monthly"));
    return { went: "page" };
  },
  openPage({ page = "" }) {
    if (routeFor(page).key === "notfound") return null;
    go(page);
    return { went: "page" };
  },
  openDashboard({ section = "", days }, chat) {
    if (days) leaveFor("activity", { days: Number(days) });
    toDashboard(chat, section);
    return { went: "dashboard" };
  },
  openSettings({ tab = "" }, chat) {
    leaveFor("settings", { tab });
    // Someone who runs a workspace or works here has Settings inside the dashboard; everyone else has the page.
    if (sectionsFor(chat, chosenWorkspace()).some(item => item.key === "account")) toDashboard(chat, "account");
    else go("/account");
    return { went: "dashboard" };
  },
  fillInvitation({ email = "", role = "" }, chat) {
    if (!toDashboard(chat, "invitations")) return { went: "dashboard", note: "Only someone who runs a workspace can invite people." };
    leaveFor("invite", { email: email.trim(), role });
    return { went: "dashboard", note: FILLED };
  },
  fillSupport({ subject = "", message = "" }, chat) {
    if (!toDashboard(chat, "support")) return { went: "dashboard", note: "Only an owner or admin has this page. Anyone can use the contact page." };
    leaveFor("support", { subject: subject.trim(), message: message.trim() });
    return { went: "dashboard", note: FILLED };
  },
  openCrm(_args, chat) {
    void openCrm(chat.auth);
    return {};
  },
  resizeChat({ to }, chat) {
    chat.grow(to === "full" ? "full" : "wide");
    return {};
  },
};

/** One of a few children at a time, for when they do not fit beside each other. */
function Tabs({ tabs, draw }: { tabs: { title: string; child: unknown }[]; draw: (child: unknown) => React.ReactNode }) {
  const [at, setAt] = useState(0);
  const id = useId();
  return (
    <div className="a2ui-tabs">
      <div role="tablist">{tabs.map((tab, i) => <button key={i} type="button" role="tab" id={`${id}-${i}`} aria-selected={i === at} aria-controls={`${id}-panel`} onClick={() => setAt(i)}>{tab.title}</button>)}</div>
      <div role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${at}`}>{draw(tabs[at]?.child)}</div>
    </div>
  );
}

function SurfaceView({ surface, busy, onAction, onWent }: { surface: Surface } & Props) {
  const chat = useChat();
  const [data, setData] = useState(surface.data);
  const [note, setNote] = useState("");
  const prefix = useId();
  const write = (path: string | null, value: unknown) => {
    if (!path) return;
    setNote(""); // it was about what the form held before
    setData(current => withValue(current, path, value));
  };

  const act = (name: string, args: Record<string, string>) => {
    const done = Object.hasOwn(FUNCTIONS, name) ? FUNCTIONS[name](args, chat) : null;
    if (done?.note) setNote(done.note);
    if (done?.went) onWent(done.went);
  };
  const run = (button: Component) => {
    const pressed = press(button, surface, data);
    if (pressed?.kind === "event") onAction(pressed.action);
    else if (pressed?.kind === "function") act(pressed.name, pressed.args);
  };

  const draw = (id: unknown, depth: number): React.ReactNode => {
    const c = typeof id === "string" && Object.hasOwn(surface.components, id) ? surface.components[id] : undefined;
    if (!c || depth > MAX_DEPTH || !fits(c, chat.room)) return null;
    const key = `${prefix}-${c.id}`;
    const children = () => (Array.isArray(c.children) ? c.children : []).map((child, i) => <Part key={i}>{draw(child, depth + 1)}</Part>);
    switch (c.component) {
      case "Text": return <p className={c.variant === "caption" ? "fine" : undefined}>{textOf(c.text, data)}</p>;
      case "Column": return <div className="a2ui-column">{children()}</div>;
      case "Row": return <div className="a2ui-row">{children()}</div>;
      case "Grid": return <div className="a2ui-grid" style={{ "--min": `${Math.min(Math.max(Number(c.minColumn) || 200, 80), 600)}px` } as React.CSSProperties}>{children()}</div>;
      case "Card": return <div className="a2ui-card">{draw(c.child, depth + 1)}</div>;
      case "Divider": return <hr />;
      case "Tabs": return <Tabs tabs={(Array.isArray(c.tabs) ? c.tabs : []).map(tab => ({ title: textOf(tab?.title, data), child: tab?.child }))} draw={child => draw(child, depth + 1)} />;
      case "PlanCard": return <PlanCard id={c.plan} pay={textOf(c.pay, data)} compact={c.compact === true} />;
      case "PlanTable": return <PlanTable pay={textOf(c.pay, data)} />;
      case "PriceList": return <PriceList what={c.what} />;
      case "FeatureList": return <FeatureList />;
      case "HelpResults": return <HelpResults query={textOf(c.query, data)} />;
      case "StatusList": return <StatusList />;
      case "AccountCard": return <AccountCard />;
      case "DashboardMenu": return <DashboardMenu act={act} />;
      case "WorkspaceCard": return <WorkspaceCard />;
      case "ActivityTable": return <ActivityTable days={textOf(c.days, data)} />;
      case "TextField": {
        const common = { value: textOf(c.value, data), placeholder: textOf(c.placeholder, data), onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => write(boundTo(c.value), e.target.value) };
        return (
          <label className="a2ui-field">{textOf(c.label, data)}
            {c.variant === "longText" ? <textarea rows={chat.room === "small" ? 3 : 5} maxLength={5000} {...common} /> : <input maxLength={300} inputMode={c.variant === "number" ? "numeric" : undefined} {...common} />}
          </label>
        );
      }
      case "ChoicePicker": {
        const picked = resolve(c.value, data);
        return (
          <fieldset className="a2ui-choice">
            <legend>{textOf(c.label, data)}</legend>
            {(Array.isArray(c.options) ? c.options : []).map((option: { label?: unknown; value?: unknown }) => (
              <label key={String(option?.value)}>
                <input type="radio" name={key} checked={Array.isArray(picked) && picked.includes(option?.value)} onChange={() => write(boundTo(c.value), [option?.value])} />
                <span>{textOf(option?.label, data)}</span>
              </label>
            ))}
          </fieldset>
        );
      }
      case "Button": {
        // "Make the chat bigger" is not offered where it cannot get bigger.
        if (!chat.canGrow && (c.action as { functionCall?: Record<string, unknown> } | undefined)?.functionCall?.["@call"] === "resizeChat") return null;
        const problem = failing(c, data);
        const label = surface.components[String(c.child)];
        return (
          <div className="a2ui-action">
            <button type="button" className={c.variant === "borderless" ? "text-button" : `button ${c.variant === "primary" ? "primary" : "raised"}`} disabled={busy || problem !== null} aria-describedby={problem ? `${key}-why` : undefined} onClick={() => run(c)}>{label ? textOf(label.text, data) : "Continue"}</button>
            {problem && <small id={`${key}-why`}>{problem}</small>}
          </div>
        );
      }
      default: return null;
    }
  };
  return <div className="a2ui" onClick={e => { if ((e.target as Element).closest("a")) onWent("page"); }}>{draw("root", 0)}{note && <p className="a2ui-note" role="status" ref={line => line?.scrollIntoView({ block: "nearest" })}>{note}</p>}</div>;
}

const Part = ({ children }: { children: React.ReactNode }) => <>{children}</>;

/** Every surface one answer brought. */
export function A2ui({ messages, ...rest }: { messages: unknown } & Props) {
  const surfaces = useMemo(() => surfacesFrom(messages), [messages]);
  return <>{surfaces.map(surface => <SurfaceView key={surface.id} surface={surface} {...rest} />)}</>;
}
