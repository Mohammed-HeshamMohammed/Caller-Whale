// An agency's clients (crm-core clients.go): the businesses and people it works for, who sees a lead from outside, and the words about it.
// Pure functions: the pages and the tests use them the same way.

export type Client = { id: string; name: string; own_business?: boolean; ended_at?: string | null; leads?: number; team_ids?: string[]; members?: { user_id: string; main: boolean }[] };
/** The client's work in totals (crm-core clientSummary), with no names or numbers in it. */
export type ClientSummary = { leads: number; calls: number; by_stage: Record<string, number>; deals: DealTotals };
export type DealTotals = { open: number; open_value: number; won: number; won_value: number };
export type Shares = { client_id: string | null; shared_with_client: boolean; user_ids: string[] };
type Someone = { id: string; name: string; roles?: string[] };

/** The clients there are to choose from: not the agency's own business, and none whose work has ended. */
export const workingClients = (clients: Client[]): Client[] => clients.filter(item => !item.own_business && !item.ended_at);

/** The people who joined as a client, who see only what is shared with them. */
export const clientPeople = <T extends Someone>(people: T[]): T[] => people.filter(person => person.roles?.length && person.roles.every(role => role === "client"));

/** The client somebody belongs to, if any. */
export const clientOf = (clients: Client[], userId: string): Client | undefined => clients.find(item => item.members?.some(member => member.user_id === userId));

/** What to link and unlink for a client to have these people or teams. */
export function linkChanges(before: string[], after: string[]): { id: string; linked: boolean }[] {
  return [...before.filter(id => !after.includes(id)).map(id => ({ id, linked: false })), ...after.filter(id => !before.includes(id)).map(id => ({ id, linked: true }))];
}

/** Whether partners have notes of their own: only once somebody is linked to a client. Until then whoever is shared a lead is the client. */
export const partnersApart = (clients: Client[]): boolean => clients.some(item => item.members?.length);

/** "Ann, Bob and Cara" */
export const inWords = (names: string[]): string => (names.length < 2 ? names.join("") : `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`);

/** The switches on a lead's page. A lead from a client's list is shared with that client, with all its people at once; the agency's own lead with
 * one person at a time. Whoever sees it already always has a switch, so it can be stopped. No client has to be set up for it: only once somebody
 * is linked to one is anyone else a partner (a lender, another agent), who reads the notes shared with partners instead (crm-core 0090). */
export function shareChoices(shares: Shares, clients: Client[], people: Someone[]): { userId: string; label: string; help: string; shared: boolean; partner?: boolean }[] {
  const client = shares.client_id ? clients.find(item => item.id === shares.client_id) : undefined;
  const outside = clientPeople(people);
  const apart = partnersApart(clients);
  const members = client ? outside.filter(person => client.members?.some(member => member.user_id === person.id)).map(person => person.name) : [];
  return [
    ...(shares.client_id
      ? [{ userId: "", label: client?.name || "Its client", shared: shares.shared_with_client, help: members.length ? inWords(members) : "Nobody has joined from this client yet. Whoever does will see it." }]
      : []),
    ...outside
      .filter(person => !shares.client_id || shares.user_ids.includes(person.id))
      .map(person => {
        const theirs = clientOf(clients, person.id);
        return { userId: person.id, label: person.name, shared: shares.user_ids.includes(person.id), partner: apart && !theirs, help: theirs ? `${theirs.name}. Reads notes shared with the client.` : apart ? "Partner, linked to no client. Reads notes shared with partners." : "" };
      }),
  ];
}

/** The totals of the deals at hand: the open and the won, as the server counts a client's (clientSummary). */
export function dealTotals(deals: { stage: string; amount: number }[]): DealTotals {
  const sum = (list: { amount: number }[]) => list.reduce((total, deal) => total + (deal.amount || 0), 0);
  const open = deals.filter(deal => !deal.stage.startsWith("Closed"));
  const won = deals.filter(deal => deal.stage === "Closed won");
  return { open: open.length, open_value: sum(open), won: won.length, won_value: sum(won) };
}

/** What an empty list of leads says: how to fill it, to whoever can. */
export function noLeadsYet({ client = false, imports = false, edits = false }: { client?: boolean; imports?: boolean; edits?: boolean }): string {
  if (client) return "Nothing is shared with you yet. The properties your agency shares appear here.";
  if (imports) return "No leads yet. Add one with New lead, or upload a list in Source lists.";
  return edits ? "No leads yet. Add one with New lead, or wait for leads to be given to you." : "No leads yet.";
}
