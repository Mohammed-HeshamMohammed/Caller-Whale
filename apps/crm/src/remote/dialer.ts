// The dialer service (services/telnyx) from the app: place a call, follow it, hang up, and say how it went.
// The dialer is the record of every call it places: it logs the finished call in crm-core itself (call.record), so the
// app must not log the same call again (calling.ts decides that).

import { request } from "./api.ts";
import { wallTimeInstant } from "../data.ts";

const remembered = key => {
  try {
    return window.localStorage.getItem(key) || "";
  } catch {
    return "";
  }
};

/** Where the dialer is (VITE_CALLERWHALE_DIALER_URL). Empty: this build places no calls and keeps the demo call. */
export function dialerBase(): string {
  return (remembered("callerwhale.dialer.url") || import.meta.env?.VITE_CALLERWHALE_DIALER_URL || "").replace(/\/$/, "");
}

/** The dialer's view of one call (callRow in services/telnyx/calls.go), only the fields the app reads. */
export type DialerCall = {
  id: string;
  lead_id: string | null;
  answered_at: string | null;
  ended_at: string | null;
  hangup_source: string; // "caller" (our side), "callee" (the lead) or "unknown"
  hangup_cause: string; // the carrier's reason, such as "user_busy"
  outcome: string;
  report_state: string;
  notes?: string;
};

/** A finished call to or from a number that is not a lead (typedCalls in services/telnyx/dial_pad.go). The CRM has no lead to log it on. */
export type TypedCall = { id: string; user_id: string; direction?: "incoming" | "outgoing"; phone: string; recording_url?: string; started_at: string; answered_at: string | null; ended_at: string; ended_by_contact: boolean; outcome: string };

/** A call's captions (callCaptions in services/telnyx/captions.go). */
export type CaptionLine = { id: number; at: string; speaker: "lead" | "agent"; text: string; confidence: number | null; translation?: string | null };
export type CallCaptions = {
  captions: CaptionLine[];
  speaking: { at: string; speaker: "lead" | "agent"; text: string }[];
  captions_on: boolean;
  captions_paused: boolean;
  language: string;
  /** The language the lead's lines are also shown in ("" for none), and the call's last few translations (AI-19). */
  translate_to?: string;
  translations?: { id: number; translation: string }[];
};

/** The agency's captions languages: heard in `language`, the lead's lines also shown in `translate_to` ("" for none). */
/** A practice's signed speech-engine address, good for two minutes; the practice itself lasts up to `seconds`. */
export type CaptionsTry = { url: string; language: string; translate_to: string; seconds: number };
export type CaptionsSettings = { language: string; translate_to: string; languages: string[]; can_change: boolean };

/** Calls to numbers that are not leads (dialPad in services/telnyx/dial_pad.go): whether they are on for this person, and, for someone who
 * manages callers, who they are on for: `teams` and `leads` are team ids, those it is on for and those the person leads. */
export type DialPad = { on: boolean; can_change: boolean; can_change_everyone?: boolean; everyone?: boolean; me?: boolean; teams?: string[]; leads?: string[] };

/** What the owner or an admin chose for the agency's calls and texts (phoneSettings in services/telnyx/live.go). `keep_days` null: kept for good. */
export type PhoneSettings = {
  record: boolean; record_team_ids: string[]; keep_days: number | null; wait_minutes: number; contact_from: number; contact_until: number; local_presence: boolean; practice: boolean;
};
export type AgencyNumber = { phone_number: string; user_id: string | null; calls: boolean; texts: boolean };

/** The agency's registration for texts with the phone carriers (GET /api/v1/carrier in services/telnyx/carrier.go). */
export type CarrierBusiness = {
  entity_type: string; legal_name: string; display_name: string; ein: string; first_name: string; last_name: string;
  email: string; phone: string; street: string; city: string; state: string; postal_code: string; website: string;
};
export type CarrierWords = { description: string; message_flow: string; sample1: string; sample2: string; sample3: string; privacy_link: string; terms_link: string };
export type Carrier = {
  state: "not_submitted" | "code_needed" | "brand_pending" | "brand_failed" | "campaign_pending" | "campaign_failed" | "approved";
  registration: { business: Partial<CarrierBusiness>; campaign: Partial<CarrierWords>; brand_entity: string; brand_failure: string; campaign_failure: string };
  /** Where an individual's code went (all but the last digits hidden), and why it could not be sent; null when none is needed. */
  code: { to: string; sent_at: string | null; failure: string } | null;
  may_text: boolean;
  moving: boolean; // texts still go out on the individual's registration while the company's is checked
  can_submit: boolean;
  practice: boolean;
  words: CarrierWords; // what the carriers are told unless the owner writes their own; {agency} is the business's name
};

/** Whether a text may go to a lead now, and when not, why (texting in services/telnyx/inbox.go). `code` picks the help the page offers. */
export type MayWrite = { allowed: boolean; code: string; message: string; opens_at?: string };
/** One line of the Inbox (textConversation in services/telnyx/inbox.go): the lead as this person may see them, and the latest text. */
export type TextConversation = {
  /** Instead of lead_id: a number that is no lead of the agency's yet (services/telnyx/strangers.go). */
  stranger_id?: string;
  lead_id: string; name: string; address: string; phone: string; direction: "incoming" | "outgoing" | ""; body: string; status: string; user_id: string | null; at: string;
  sender_id: string; waiting_since: string | null; unread: boolean; archived: boolean;
};
/** One text (smsRow in services/telnyx/sms.go), only the fields the app reads. */
export type LeadText = {
  id: string; user_id: string | null; direction: "incoming" | "outgoing"; body: string; status: string; error: string; created_at: string; send_at: string | null; opt_out_question: string;
};
export type TextThread = {
  messages: LeadText[]; texting: MayWrite; sender_id: string; may_send: boolean; may_take_over: boolean; may_hand_back: boolean; may_ask_back: boolean;
  control: { holder_id: string | null; back_asked_at: string | null };
  /** For a number that is no lead yet: whether this person may add it as one, or give it to a lead there is. */
  may_add?: boolean; may_link?: boolean;
};

type Send = (method: string, path: string, body?: unknown, options?: { base?: string; timeout?: number }) => Promise<any>;

// What the person may choose after a call (dispositions in services/telnyx/outcome.go) that the CRM also offers.
const DIALER_OUTCOMES = new Set(["Reached", "Not interested", "Callback", "Transfer", "Language barrier", "Wrong person", "Wrong number", "Do not call", "Dead call"]);

/** Placing a call may wait 10 seconds for a free phone line (services/telnyx/account_limit.go), so it gets longer than other requests. */
export const PLACE_TIMEOUT = 30000;

/** The CRM's outcome as the dialer takes it. Voicemail and Not available are what the carrier saw: "auto". */
export function toDialerOutcome(label: string): string {
  return DIALER_OUTCOMES.has(label) ? label : "auto";
}

export function dialerClient(send: Send = request, base: () => string = dialerBase) {
  const call = (method: string, path: string, body?: unknown) => send(method, path, body, { base: base() });
  const place = (body: unknown) => send("POST", "/api/v1/calls", body, { base: base(), timeout: PLACE_TIMEOUT });
  return {
    /** The server dials the lead's number from the CRM; the browser sends no number. `scenario` works in simulate mode only. */
    place: (leadId: string, scenario = ""): Promise<DialerCall> => place({ lead_id: leadId, ...(scenario ? { scenario } : {}) }),
    /** Calls a number typed on the dial pad. The server checks it like a lead's, and answers with a lead_id when it is one of theirs. */
    placeNumber: (phone: string): Promise<DialerCall> => place({ phone }),
    /** Whether this person may call numbers that are not leads, and who managers turned it on for (GET, PUT /api/v1/calls/dial-pad). */
    dialPad: (): Promise<DialPad> => call("GET", "/api/v1/calls/dial-pad"),
    setDialPad: (who: "everyone" | "team" | "me", on: boolean, teamId = ""): Promise<DialPad> => call("PUT", "/api/v1/calls/dial-pad", { for: who, team_id: teamId, on }),
    /** A link that plays a call's recording, good for a few minutes (playRecording in services/telnyx/recordings.go). */
    recording: (id: string): Promise<string> => call("GET", `/api/v1/calls/${encodeURIComponent(id)}/recording`).then(answer => answer.url),
    /** The last 90 days' calls to and from numbers that are not leads: the person's own, or everyone's for someone who sees the whole agency. */
    typedCalls: (): Promise<TypedCall[]> => call("GET", "/api/v1/calls/typed").then(answer => answer.calls || []),
    get: (id: string): Promise<DialerCall> => call("GET", `/api/v1/calls/${encodeURIComponent(id)}`),
    /** The call's captions after line `after` (0: all of them), what each side is still saying, and the signals read from them. */
    captions: (id: string, after = 0): Promise<CallCaptions> => call("GET", `/api/v1/calls/${encodeURIComponent(id)}/captions${after ? `?after=${after}` : ""}`),
    /** The agency's captions languages (GET /api/v1/calls/captions-settings); the owner or an admin changes them. */
    captionsSettings: (): Promise<CaptionsSettings> => call("GET", "/api/v1/calls/captions-settings"),
    /** A practice address for trying captions without a call (POST /api/v1/calls/captions-try): "" asks for the agency's language. */
    tryCaptions: (language = ""): Promise<CaptionsTry> => call("POST", "/api/v1/calls/captions-try", { language }),
    setCaptionsLanguage: (language: string): Promise<unknown> => call("PUT", "/api/v1/calls/captions-language", { language }),
    setCaptionsTranslation: (to: string): Promise<unknown> => call("PUT", "/api/v1/calls/captions-translation", { to }),
    /** The agency's call and text settings, and its phone numbers (Settings, Communication). */
    phoneSettings: (): Promise<PhoneSettings> => call("GET", "/api/v1/calls/settings"),
    numbers: (): Promise<AgencyNumber[]> => call("GET", "/api/v1/numbers").then(answer => answer.numbers || []),
    setRecording: (on: boolean, teamId = ""): Promise<unknown> => call("PUT", "/api/v1/recording", { team_id: teamId, on }),
    setCallKeep: (days: number | null): Promise<unknown> => call("PUT", "/api/v1/calls/keep", { days }),
    saveTextSettings: (body: { wait_minutes?: number; contact_from?: number; contact_until?: number; local_presence?: boolean }): Promise<unknown> => call("PUT", "/api/v1/sms/settings", body),
    /** The text conversations of the leads the person sees, newest first; with `since`, only those that changed. `at` is what to ask from next. */
    textThreads: (since = ""): Promise<{ at: string; conversations: TextConversation[]; linked?: Record<string, string>; more: boolean }> => call("GET", "/api/v1/sms/threads" + (since ? "?since=" + encodeURIComponent(since) : "")),
    textThread: (leadId: string): Promise<TextThread> => call("GET", `/api/v1/sms/threads/${encodeURIComponent(leadId)}`),
    /** read, archive and unarchive are this person's own; takeover, handback and ask-back say who answers the lead. */
    textAction: (leadId: string, action: "read" | "archive" | "unarchive" | "takeover" | "handback" | "ask-back"): Promise<TextThread> => call("POST", `/api/v1/sms/threads/${encodeURIComponent(leadId)}/${action}`, {}),
    /** A number that is no lead yet becomes one: a new lead by that name, or a lead there is, whose number it then is. */
    strangerLead: (id: string, made: { name?: string; leadId?: string }): Promise<{ lead_id: string }> =>
      call("POST", `/api/v1/sms/threads/${encodeURIComponent(id)}/${made.leadId ? "link-lead" : "add-lead"}`, made.leadId ? { lead_id: made.leadId } : { name: made.name }),
    /** Texts the lead from the agency's number. `sendAt` (a moment) waits for it, and for the lead's hours. Asked for again with the same
     * `id`, it is not sent again. */
    sendText: (leadId: string, text: string, sendAt = "", id = ""): Promise<LeadText> => call("POST", "/api/v1/sms", { lead_id: leadId, text, ...(sendAt ? { send_at: sendAt } : {}), ...(id ? { id } : {}) }),
    /** The lead agreed to texts, on a form or on a call. */
    textConsent: (leadId: string, source: "form" | "call"): Promise<unknown> => call("POST", "/api/v1/sms/consent", { lead_id: leadId, source }),
    /** The person's answer to whether a lead's reply means "stop texting me". */
    answerOptOut: (textId: string, optOut: boolean): Promise<unknown> => call("POST", `/api/v1/sms/${encodeURIComponent(textId)}/opt-out`, { opt_out: optOut }),
    carrier: (): Promise<Carrier> => call("GET", "/api/v1/carrier"),
    submitCarrier: (details: { business?: CarrierBusiness; campaign: CarrierWords }): Promise<Carrier> => call("POST", "/api/v1/carrier/submit", details),
    confirmCarrierCode: (code: string): Promise<Carrier> => call("POST", "/api/v1/carrier/code", { code }),
    resendCarrierCode: (): Promise<Carrier> => call("POST", "/api/v1/carrier/code/resend", {}),
    hangup: (id: string): Promise<DialerCall> => call("POST", `/api/v1/calls/${encodeURIComponent(id)}/hangup`, {}),
    wrapUp: (id: string, { outcome, callbackAt = "", notes = "" }: { outcome: string; callbackAt?: string; notes?: string }): Promise<DialerCall> =>
      call("POST", `/api/v1/calls/${encodeURIComponent(id)}/disposition`, {
        outcome: toDialerOutcome(outcome),
        // The picker's time is the workspace's clock, not the caller's computer's.
        callback_at: callbackAt ? wallTimeInstant(callbackAt) : "",
        notes,
        dnc_kind: outcome === "Do not call" ? "agency" : "",
      }),
  };
}

export const dialer = dialerClient();
