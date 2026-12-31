// Handoff answers a caller saves during a call (the Calls card's Handoff form), kept on this device per person and lead until "Qualify &
// hand off" sends them. Nothing leaves the device until then, and whoever signs in next on the same computer never gets them.

export type HandoffDraft = { answers: Record<string, unknown>; extra: string; note: string; savedAt: number };

const key = (person: string, leadId: string) => "callerwhale.handoff-draft." + (person && person + ".") + leadId;

export function loadDraft(person: string, leadId: string): HandoffDraft | null {
  try {
    const raw = window.localStorage.getItem(key(person, leadId));
    return raw ? (JSON.parse(raw) as HandoffDraft) : null;
  } catch {
    return null;
  }
}

export function saveDraft(person: string, leadId: string, draft: Omit<HandoffDraft, "savedAt">): void {
  try {
    window.localStorage.setItem(key(person, leadId), JSON.stringify({ ...draft, savedAt: Date.now() }));
  } catch {
    /* a full or blocked store: the answers stay in the open window */
  }
}

/** Signing out leaves none of them on the computer. */
export function clearDrafts(): void {
  try {
    for (const name of Object.keys(window.localStorage)) if (name.startsWith("callerwhale.handoff-draft.")) window.localStorage.removeItem(name);
  } catch {
    /* nothing to clear */
  }
}

export function clearDraft(person: string, leadId: string): void {
  try {
    window.localStorage.removeItem(key(person, leadId));
  } catch {
    /* nothing to clear */
  }
}
