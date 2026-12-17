// Handoff answers a caller saves during a call (the Calls card's Handoff form), kept on this device per lead until "Qualify & hand
// off" sends them. Nothing leaves the device until then.

export type HandoffDraft = { answers: Record<string, unknown>; extra: string; note: string; savedAt: number };

const key = (leadId: string) => "callerwhale.handoff-draft." + leadId;

export function loadDraft(leadId: string): HandoffDraft | null {
  try {
    const raw = window.localStorage.getItem(key(leadId));
    return raw ? (JSON.parse(raw) as HandoffDraft) : null;
  } catch {
    return null;
  }
}

export function saveDraft(leadId: string, draft: Omit<HandoffDraft, "savedAt">): void {
  try {
    window.localStorage.setItem(key(leadId), JSON.stringify({ ...draft, savedAt: Date.now() }));
  } catch {
    /* a full or blocked store: the answers stay in the open window */
  }
}

export function clearDraft(leadId: string): void {
  try {
    window.localStorage.removeItem(key(leadId));
  } catch {
    /* nothing to clear */
  }
}
