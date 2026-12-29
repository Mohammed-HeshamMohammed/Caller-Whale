import { useState, type FormEvent, type ReactNode } from "react";
import { canSearch, changeSearch, foundWords, NO_SEARCH, phoneWords, US_STATES, type NumberSearch } from "@callerwhale/phone-numbers";

export type ForSale = { phone_number: string; place: string; upfront_cost?: string; monthly_cost?: string };
export type Found = { search: NumberSearch; numbers: ForSale[]; close?: boolean };
const A_PAGE = 12;

/** Look for a number by area code, city, state and digits, in any mix (D445): for the agency's owner and for staff. */
export function NumberSearchForm({ busy, onFind }: { busy: boolean; onFind: (search: NumberSearch) => void }) {
  const [search, setSearch] = useState(NO_SEARCH);
  const change = (part: Partial<NumberSearch>) => setSearch(changeSearch(search, part));
  const find = (event: FormEvent) => { event.preventDefault(); if (canSearch(search)) onFind(search); };
  return <form className="phone-add number-search" onSubmit={find}>
    <label><span>Area code</span><input maxLength={5} value={search.area} onChange={event => change({ area: event.target.value })} inputMode="numeric" placeholder="512" /></label>
    <label><span>City</span><input value={search.city} onChange={event => change({ city: event.target.value })} placeholder="Austin" maxLength={60} autoComplete="off" /></label>
    <label><span>State</span><select value={search.state} onChange={event => change({ state: event.target.value })}><option value="">Any state</option>{US_STATES.map(([code, name]) => <option key={code} value={code}>{name}</option>)}</select></label>
    <label><span>Digits</span><input maxLength={10} value={search.digits} onChange={event => change({ digits: event.target.value })} inputMode="numeric" placeholder="777" /></label>
    <label><span>Where the digits are</span><select value={search.where} disabled={!search.digits} onChange={event => change({ where: event.target.value as NumberSearch["where"] })}><option value="contains">Anywhere</option><option value="starts">{search.area ? "Right after the area code" : "At the start"}</option><option value="ends">At the end</option></select></label>
    <button type="submit" className="button raised" disabled={busy || !canSearch(search)}>{busy ? "Searching…" : "Search"}</button>
    <small className="muted">Fill in one or more. Local US numbers for calls and texts.</small>
  </form>;
}

/** What was found, to pick from; more of it when asked. */
export function NumbersFound({ found, busy, legend, picked, setPicked, most = Infinity, about, children }: { found: Found; busy: boolean; legend: string; picked: string[]; setPicked: (phones: string[]) => void; most?: number; about: (number: ForSale) => string; children: ReactNode }) {
  const [shown, setShown] = useState(A_PAGE);
  const words = foundWords(found.search, found.numbers.length, found.close), more = found.numbers.length - shown;
  return <>
    {words && <p className={found.numbers.length ? "notice" : "muted"} role="status">{words}</p>}
    {found.numbers.length > 0 && <fieldset className="numbers-for-sale" disabled={busy}>
      <legend>{legend}</legend>
      {found.numbers.slice(0, shown).map(number => { const on = picked.includes(number.phone_number); return <label key={number.phone_number}><input type="checkbox" checked={on} disabled={!on && picked.length >= most} onChange={() => setPicked(on ? picked.filter(phone => phone !== number.phone_number) : [...picked, number.phone_number])} /> <span>{phoneWords(number.phone_number)}<small>{about(number)}</small></span></label>; })}
      {more > 0 && <button type="button" className="staff-text-button" onClick={() => setShown(shown + A_PAGE)}>Show {Math.min(more, A_PAGE)} more</button>}
      {children}
    </fieldset>}
  </>;
}
