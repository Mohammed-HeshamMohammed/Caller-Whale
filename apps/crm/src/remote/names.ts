/**
 * Two people of the same name. The screens, filters and changes go by a person's name, so people who share one carry their tag in it
 * ("Sam Reed #K7QP", D187) from the moment the agency's people are loaded, and nobody's work is ever taken for someone else's.
 * Everyone else's name stays as it is.
 */
type Person = { id: string; name: string; tag?: string };

let tagged = new Map<string, string>();

const key = (name: string): string => name.trim().toLowerCase();

/** The agency's people, each with a name of their own. */
export function distinctPeople<T extends Person>(people: T[]): T[] {
  const times = new Map<string, number>();
  for (const { name } of people) times.set(key(name), (times.get(key(name)) || 0) + 1);
  tagged = new Map();
  return people.map(person => {
    if (times.get(key(person.name)) === 1) return person;
    const name = `${person.name.trim()} #${person.tag || person.id.slice(-4).toUpperCase()}`;
    tagged.set(person.id, name);
    return { ...person, name };
  });
}

/** What a person is called here: `name`, unless they share it with someone. */
export const knownAs = (id: string | null | undefined, name: string): string => tagged.get(id || "") || name;

/** People a service answered with ({ user_id, name }), called what they are called everywhere here. */
export const withKnownNames = <T extends { user_id: string; name: string }>(people: T[]): T[] =>
  tagged.size ? people.map(person => ({ ...person, name: knownAs(person.user_id, person.name) })) : people;
