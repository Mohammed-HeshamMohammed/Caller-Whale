import { useState } from "react";
import { callPeriod } from "./callLog.ts";
import { DatePicker, Segmented } from "./ui.jsx";

const RANGES = [["all", "All"], ["today", "Today"], ["week", "7 days"], ["month", "30 days"], ["dates", "Dates"]].map(([id, label]) => ({ id, label }));
const moment = at => (at ? new Date(at).toISOString() : "");

/** The period a page counts or lists over: the moments it begins and ends (0: open), how the server is asked for it, and its chooser. */
export function usePeriod(start) {
  const [range, setRange] = useState(start);
  const [days, setDays] = useState({ first: "", last: "" });
  const { from, to } = callPeriod(range, days.first, days.last);
  const chooser = <>
    <Segmented label="Period" value={range} options={RANGES} onChange={setRange} />
    {range === "dates" && <>
      <DatePicker aria-label="From" placeholder="From" max={days.last || undefined} value={days.first} onChange={event => setDays({ ...days, first: event.target.value })} />
      <DatePicker aria-label="To" placeholder="To" min={days.first || undefined} value={days.last} onChange={event => setDays({ ...days, last: event.target.value })} />
    </>}
  </>;
  const name = range === "dates" ? [days.first && "from " + days.first, days.last && "to " + days.last].filter(Boolean).join(" ") || "All time"
    : { all: "All time", today: "Today", week: "Last 7 days", month: "Last 30 days" }[range];
  return { from, to, asked: { from: moment(from), to: moment(to) }, chooser, name };
}
