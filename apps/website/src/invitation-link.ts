// An invitation link opened in this browser is accepted by itself once the person is signed in with the invited address: signed in
// already, after signing in, or right after signing up inside the link. This remembers which invitation the link was for (it lasts
// only as long as the tab), and, once accepted, what it gave, for the dashboard to say.

const toAccept = "cw-accept-invitation";
const accepted = "cw-invitation-accepted";

function read(key: string, clear = false): string {
  try {
    const value = window.sessionStorage.getItem(key) || "";
    if (clear) window.sessionStorage.removeItem(key);
    return value;
  } catch {
    return "";
  }
}

function write(key: string, value: string) {
  try { window.sessionStorage.setItem(key, value); } catch { /* the dashboard still lists the invitation, with its Accept button */ }
}

/** The invitation link for this invitation was opened here. */
export function rememberInvitationLink(id: string) { write(toAccept, id); }

/** Whether the invitation link for this invitation was opened here. */
export function openedInvitationLink(id: string): boolean { return Boolean(id) && read(toAccept) === id; }

/** Whether an invitation link was opened here and is still to be accepted. */
export function waitingInvitationLink(): boolean { return read(toAccept) !== ""; }

/** The invitation was accepted: say so on the next page, once. */
export function noteAccepted(words: string) { read(toAccept, true); write(accepted, words); }

/** What the invitation just accepted gave, in words, once; empty when none was. */
export function takeAccepted(): string { return read(accepted, true); }

/** A link name as the server makes it (link_names.go): letters and digits, words joined by dashes, at most 40 characters
 * ("Rana the smartest" is rana-the-smartest). */
export const linkSlug = (typed: string) => typed.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 40).replace(/-+$/, "");
