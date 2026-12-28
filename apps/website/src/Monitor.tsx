// The monitoring screens: the server, its containers, the services, their traffic, logs and alerts. The numbers come through the sign-in
// service from Prometheus and Loki; Grafana's own screens stay in the last tab.
import { useEffect, useRef, useState, type FormEvent, type PointerEvent, type KeyboardEvent } from "react";
import type { Auth } from "@callerwhale/auth-client";
import type { Api } from "./OwnerViews.tsx";
import { MonitoringPanel } from "./MonitoringPanel.tsx";
import { answered, answersOf, axisTop, byLabel, last, lasted, now, serviceName, trafficOf, words, type PageData, type Series, type Unit } from "./monitor-data.ts";

const TABS = [["server", "Server"], ["containers", "Containers"], ["services", "Services"], ["traffic", "Traffic"], ["logs", "Logs"], ["alerts", "Alerts"], ["grafana", "Grafana"]] as const;
type Tab = (typeof TABS)[number][0];
const RANGES: [string, string][] = [["1h", "Last hour"], ["6h", "Last 6 hours"], ["24h", "Last 24 hours"], ["7d", "Last 7 days"], ["30d", "Last 30 days"]];
const rangesOf = (tab: Tab) => RANGES.filter(([key]) => tab === "traffic" ? ["1h", "6h", "24h"].includes(key) : tab === "logs" ? key !== "30d" : true);
const LINES = ["#2a78d6", "#eb6834", "#1baf7a"]; // in this order, never by rank
const time = (seconds: number, span: number) => new Date(seconds * 1000).toLocaleString([], span > 2 * 86400 ? { month: "short", day: "numeric", hour: "2-digit" } : { hour: "2-digit", minute: "2-digit" });

export function Monitor({ request, auth }: { request: Api; auth: Auth }) {
  const [tab, setTab] = useState<Tab>("server");
  const [range, setRange] = useState("1h");
  const allowed = rangesOf(tab);
  const span = allowed.some(([key]) => key === range) ? range : "24h";
  return <div className="monitor">
    <div className="settings-tabs" role="tablist" aria-label="Monitoring">{TABS.map(([key, label]) => <button key={key} type="button" role="tab" aria-selected={tab === key} onClick={() => setTab(key)}>{label}</button>)}</div>
    {tab !== "alerts" && tab !== "grafana" && <div className="access-history-tools"><label>Time<select value={span} onChange={event => setRange(event.target.value)}>{allowed.map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label></div>}
    {tab === "grafana" ? <MonitoringPanel auth={auth} /> : tab === "logs" ? <Logs request={request} range={span} /> : tab === "alerts" ? <Alerts request={request} /> : <Page key={tab} request={request} page={tab} range={span} />}
  </div>;
}

/** A page's numbers, read again every minute while the page is on the screen. The last ones stay while new ones load. */
function Page({ request, page, range }: { request: Api; page: "server" | "containers" | "services" | "traffic"; range: string }) {
  const [data, setData] = useState<PageData | null>(null);
  const [shown, setShown] = useState("");
  const [error, setError] = useState("");
  const [at, setAt] = useState(0);
  useEffect(() => {
    let live = true;
    const load = () => request("GET", `/v1/admin/monitoring/${page}?range=${range}`).then(result => { if (live) { setData(result); setShown(range); setError(""); setAt(Date.now()); } }, reason => live && setError(reason instanceof Error ? reason.message : "The monitoring data could not be read."));
    void load();
    const timer = setInterval(() => { if (!document.hidden) void load(); }, 60_000);
    return () => { live = false; clearInterval(timer); };
  }, [page, range]);
  if (!data) return error ? <p role="alert" className="card admin-feedback">{error}</p> : <p className="muted" role="status">Loading…</p>;
  return <div className={`monitor-page${shown !== range ? " is-old" : ""}`} aria-busy={shown !== range}>
    {error && <p className="notice bad" role="alert">{error} These numbers are from {new Date(at).toLocaleTimeString()}.</p>}
    {data.failed.length > 0 && <p className="notice bad" role="alert">Some numbers could not be read just now ({data.failed.join(", ").replace(/_/g, " ")}). They show as —.</p>}
    {page === "server" ? <Server data={data} /> : page === "containers" ? <Containers data={data} /> : page === "services" ? <Services data={data} /> : <TrafficPage data={data} />}
    <p className="muted">Read at {new Date(at).toLocaleTimeString()}, and again every minute while this page is open.</p>
  </div>;
}

type Level = "" | "warn" | "bad";
const level = (value: number | null, warn: number, bad: number): Level => value === null ? "" : value >= bad ? "bad" : value >= warn ? "warn" : "";

function Stat({ name, value, state = "", note = "" }: { name: string; value: string; state?: Level; note?: string }) {
  return <div className={state ? `stat-${state}` : ""}><span className="muted">{name}</span><strong>{state && <span aria-hidden="true">{state === "bad" ? "✕ " : "! "}</span>}{value}</strong><small>{state === "bad" ? "Needs action" : state === "warn" ? "Getting high" : note}</small></div>;
}

type Line = { name: string; values: (number | null)[] };

/** One measure over time: up to three lines on one axis, a readout under the pointer or the arrow keys, and the numbers as a table. */
export function LineChart({ title, unit, data, lines }: { title: string; unit: Unit; data: PageData; lines: Line[] }) {
  const [at, setAt] = useState<number | null>(null);
  const box = useRef<HTMLDivElement>(null);
  const there = lines.filter(line => line.values.some(value => value !== null));
  const points = data.points, spanSeconds = points * data.step;
  const top = axisTop(Math.max(0, ...there.flatMap(line => line.values.map(value => value || 0))), unit);
  const x = (i: number) => points > 1 ? (i / (points - 1)) * 100 : 50;
  const y = (value: number) => 100 - (value / top) * 100;
  const path = (values: (number | null)[]) => { let out = "", pen = false; values.forEach((value, i) => { if (value === null) { pen = false; return; } out += `${pen ? "L" : "M"}${x(i).toFixed(2)} ${y(value).toFixed(2)}`; pen = true; }); return out; };
  const move = (event: PointerEvent) => { const rect = box.current!.getBoundingClientRect(); setAt(Math.max(0, Math.min(points - 1, Math.round(((event.clientX - rect.left) / rect.width) * (points - 1))))); };
  const key = (event: KeyboardEvent) => {
    const step = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
    if (step) { event.preventDefault(); setAt(current => Math.max(0, Math.min(points - 1, (current ?? points - 1) + step))); }
    if (event.key === "Escape") setAt(null);
  };
  return <figure className="line-chart card">
    <figcaption><strong>{title}</strong>{lines.length > 1 && <span className="line-legend">{lines.map((line, i) => <span key={line.name}><i style={{ background: LINES[i] }} aria-hidden="true" />{line.name}</span>)}</span>}</figcaption>
    {there.length === 0 ? <p className="muted">No numbers for this time.</p> : <>
      <div className="line-plot">
        <span className="line-y" aria-hidden="true"><span>{words(top, unit)}</span><span>{words(top / 2, unit)}</span><span>{words(0, unit)}</span></span>
        <div ref={box} className="line-area" tabIndex={0} role="img" aria-label={`${title}. ${lines.map(line => `${line.name}: now ${words(last(line.values), unit)}`).join("; ")}. Use the left and right arrows to read it.`}
          onPointerMove={move} onPointerDown={move} onPointerLeave={() => setAt(null)} onKeyDown={key} onFocus={() => setAt(current => current ?? points - 1)} onBlur={() => setAt(null)}>
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            {[0, 50, 100].map(line => <line key={line} x1="0" x2="100" y1={line} y2={line} className="line-grid" />)}
            {lines.map((line, i) => <path key={line.name} d={path(line.values)} stroke={LINES[i]} />)}
            {at !== null && <line x1={x(at)} x2={x(at)} y1="0" y2="100" className="line-cross" />}
          </svg>
          {at !== null && <div className={`line-tip${at > points / 2 ? " is-left" : ""}`} style={{ left: `${x(at)}%` }} role="status"><span className="muted">{time(data.start + at * data.step, spanSeconds)}</span>{lines.map((line, i) => <span key={line.name}><i style={{ background: LINES[i] }} aria-hidden="true" /><strong>{words(line.values[at], unit)}</strong>{lines.length > 1 && ` ${line.name}`}</span>)}</div>}
        </div>
        <span className="line-x" aria-hidden="true"><span>{time(data.start, spanSeconds)}</span><span>{time(data.start + (points - 1) * data.step, spanSeconds)}</span></span>
      </div>
      <details><summary>As a table</summary><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>Line</th><th>Now</th><th>Lowest</th><th>Highest</th><th>Average</th></tr></thead><tbody>{lines.map(line => { const known = line.values.filter((value): value is number => value !== null); return <tr key={line.name}><td>{line.name}</td><td>{words(last(line.values), unit)}</td><td>{words(known.length ? Math.min(...known) : null, unit)}</td><td>{words(known.length ? Math.max(...known) : null, unit)}</td><td>{words(known.length ? known.reduce((a, b) => a + b, 0) / known.length : null, unit)}</td></tr>; })}</tbody></table></div></details>
    </>}
  </figure>;
}

/** A small line in a table row; the number beside it says the value. */
function Spark({ values }: { values: (number | null)[] }) {
  const top = Math.max(...values.map(value => value || 0), 0) || 1;
  let d = "", pen = false;
  values.forEach((value, i) => { if (value === null) { pen = false; return; } d += `${pen ? "L" : "M"}${((i / Math.max(1, values.length - 1)) * 100).toFixed(1)} ${(30 - (value / top) * 28).toFixed(1)}`; pen = true; });
  return <svg className="spark" viewBox="0 0 100 31" preserveAspectRatio="none" aria-hidden="true"><path d={d} /></svg>;
}

const line = (data: PageData, chart: string, name: string): Line => ({ name, values: data.charts[chart]?.[0]?.values || Array(data.points).fill(null) });

function Server({ data }: { data: PageData }) {
  const share = (used: string, all: string) => { const a = now(data, used), b = now(data, all); return a === null || !b ? null : (a / b) * 100; };
  const cpu = now(data, "cpu"), memory = share("memory_used", "memory_total"), disk = share("disk_used", "disk_total"), swap = now(data, "swap"), load = now(data, "load5"), cores = now(data, "cores");
  const of = (used: string, all: string) => `${words(now(data, used), "bytes")} of ${words(now(data, all), "bytes")}`;
  return <>
    <div className="agency-facts">
      <Stat name="CPU in use" value={words(cpu, "percent")} state={level(cpu, 75, 90)} note={cores ? `${cores} cores` : ""} />
      <Stat name="Memory in use" value={words(memory, "percent")} state={level(memory, 75, 90)} note={of("memory_used", "memory_total")} />
      <Stat name="Disk in use" value={words(disk, "percent")} state={level(disk, 75, 90)} note={of("disk_used", "disk_total")} />
      <Stat name="Swap in use" value={words(swap, "percent")} state={level(swap, 75, 90)} />
      <Stat name="Load, 5 minutes" value={words(load, "plain")} state={cores ? level(load, cores, cores * 2) : ""} note={cores ? `for ${cores} cores` : ""} />
      <Stat name="Running for" value={lasted(now(data, "uptime"))} />
    </div>
    <div className="line-charts">
      <LineChart title="CPU" unit="percent" data={data} lines={[line(data, "cpu", "All cores")]} />
      <LineChart title="Memory" unit="bytes" data={data} lines={[line(data, "memory_used", "Used"), line(data, "memory_total", "Total")]} />
      <LineChart title="Disk space" unit="bytes" data={data} lines={[line(data, "disk_used", "Used"), line(data, "disk_total", "Size")]} />
      <LineChart title="Disk reads and writes" unit="rate" data={data} lines={[line(data, "disk_read", "Read"), line(data, "disk_write", "Written")]} />
      <LineChart title="Network" unit="rate" data={data} lines={[line(data, "net_in", "In"), line(data, "net_out", "Out")]} />
      <LineChart title="Load" unit="plain" data={data} lines={[line(data, "load1", "1 minute"), line(data, "load5", "5 minutes"), line(data, "load15", "15 minutes")]} />
    </div>
  </>;
}

function Containers({ data }: { data: PageData }) {
  const [sort, setSort] = useState<"cpu" | "memory" | "name">("memory");
  const [query, setQuery] = useState("");
  const of = (chart: string) => byLabel(data, chart, "name");
  const cpuNow = of("cpu"), memory = of("memory"), netIn = of("net_in"), netOut = of("net_out"), read = of("disk_read"), write = of("disk_write"), restarts = of("restarts");
  const cpu = new Map((data.charts.cpu || []).map(item => [item.labels.name, item.values]));
  const tail = (name: string) => memory.get(name) ?? null;
  // Running: it had memory in the last two points. One that stopped earlier is not listed.
  const running = (data.charts.memory || []).filter(item => item.values.slice(-2).some(value => value !== null)).map(item => item.labels.name).filter(name => name.toLowerCase().includes(query.trim().toLowerCase()))
    .sort((a, b) => sort === "name" ? a.localeCompare(b) : sort === "cpu" ? (cpuNow.get(b) || 0) - (cpuNow.get(a) || 0) : (tail(b) || 0) - (tail(a) || 0));
  const sum = (map: Map<string, number | null>) => running.reduce((all, name) => all + (map.get(name) || 0), 0);
  const again = running.reduce((all, name) => all + (restarts.get(name) || 0), 0);
  return <>
    <div className="agency-facts">
      <Stat name="Containers running" value={String(running.length)} />
      <Stat name="CPU of all" value={words(sum(cpuNow), "percent")} note="100% is one core" />
      <Stat name="Memory of all" value={words(sum(memory), "bytes")} />
      <Stat name="Restarts in a day" value={words(again, "count")} state={level(again, 10, 50)} note="Deploys count too" />
    </div>
    <div className="access-history-tools"><label>Search<input type="search" value={query} onChange={event => setQuery(event.target.value)} /></label><label>Sort by<select value={sort} onChange={event => setSort(event.target.value as typeof sort)}><option value="memory">Memory</option><option value="cpu">CPU</option><option value="name">Name</option></select></label></div>
    {running.length === 0 ? <p className="muted">Nothing matches.</p> : <div className="admin-table-wrap card"><table className="admin-table monitor-table mt-containers"><thead><tr><th>Container</th><th>CPU</th><th>Over time</th><th>Memory</th><th>Network in, out</th><th>Disk read, written</th><th>Restarts</th></tr></thead><tbody>
      {running.map(name => <tr key={name}><td className="monitor-name">{name}</td><td>{words(cpuNow.get(name), "percent")}</td><td><Spark values={cpu.get(name) || []} /></td><td>{words(memory.get(name), "bytes")}</td><td>{words(netIn.get(name), "rate")}<small className="admin-member-email">{words(netOut.get(name), "rate")}</small></td><td>{words(read.get(name), "rate")}<small className="admin-member-email">{words(write.get(name), "rate")}</small></td><td className={(restarts.get(name) || 0) > 2 ? "reviews-bad" : ""}>{words(restarts.get(name) ?? 0, "count")}</td></tr>)}
    </tbody></table></div>}
  </>;
}

function Services({ data }: { data: PageData }) {
  const upNow = byLabel(data, "up_now", "instance"), code = byLabel(data, "code", "instance"), days = byLabel(data, "certificate_days", "instance");
  const seconds = new Map((data.charts.seconds || []).map(item => [item.labels.instance, item.values]));
  const rows = (data.charts.up || []).map(item => ({ instance: item.labels.instance || "", job: item.labels.job || "", values: item.values })).filter(row => row.instance && upNow.has(row.instance)).sort((a, b) => (upNow.get(a.instance) || 0) - (upNow.get(b.instance) || 0) || serviceName(a.instance).localeCompare(serviceName(b.instance)));
  const down = rows.filter(row => (upNow.get(row.instance) || 0) < 1);
  const soonest = [...days.values()].filter((value): value is number => value !== null).sort((a, b) => a - b)[0] ?? null;
  const span = data.points * data.step;
  return <>
    <div className="agency-facts">
      <Stat name="Answering" value={data.failed.includes("up_now") ? "—" : `${rows.length - down.length} of ${rows.length}`} state={down.length ? "bad" : ""} note="Checked every 15 seconds" />
      <Stat name="Certificate ends in" value={soonest === null ? "—" : `${Math.floor(soonest)} days`} state={soonest === null ? "" : soonest < 7 ? "bad" : soonest < 21 ? "warn" : ""} />
      <Stat name="Collectors reachable" value={(data.charts.collectors || []).length ? `${(data.charts.collectors || []).filter(item => last(item.values) === 1).length} of ${(data.charts.collectors || []).length}` : "—"} state={(data.charts.collectors || []).some(item => last(item.values) === 0) ? "bad" : ""} />
    </div>
    <div className="admin-table-wrap card"><table className="admin-table monitor-table mt-services"><thead><tr><th>Service</th><th>Now</th><th>Answered</th><th>Over time</th><th>Slowest check</th><th>Last check</th></tr></thead><tbody>
      {rows.map(row => { const up = (upNow.get(row.instance) || 0) >= 1, took = seconds.get(row.instance) || [], share = answered(row.values), worst = Math.max(...took.map(value => value || 0)); return <tr key={row.instance}>
        <td>{serviceName(row.instance)}</td><td><span className={`health-dot ${up ? "health-green" : "health-red"}`}>{up ? "Up" : "Down"}</span>{code.get(row.instance) ? <small className="admin-member-email">answers {code.get(row.instance)}</small> : null}</td>
        <td className={share !== null && share < 99 ? "reviews-bad" : ""}>{share === null ? "—" : `${share === 100 ? 100 : Math.min(99.9, share).toFixed(1)}%`}</td>
        <td><span className="up-strip" role="img" aria-label={`${row.values.filter(value => value === 0).length} of ${row.values.filter(value => value !== null).length} checks over time found it down`}>{row.values.map((value, i) => <i key={i} className={value === null ? "" : value >= 1 ? "is-up" : "is-down"} title={`${time(data.start + i * data.step, span)}: ${value === null ? "not known" : value >= 1 ? "up" : "down"}`} />)}</span></td>
        <td>{took.length ? words(worst, "seconds") : "—"}</td><td>{words(last(took), "seconds")}</td></tr>; })}
    </tbody></table></div>
  </>;
}

function TrafficPage({ data }: { data: PageData }) {
  const series: Series[] = data.charts.requests || [], rows = trafficOf(series);
  const sum = (key: "requests" | "refused" | "tooMany" | "errors") => rows.reduce((all, row) => all + row[key], 0);
  const failed = data.failed.includes("requests"), n = (value: number) => failed ? "—" : words(value, "count");
  const slow = [...(data.charts.slow || [])].sort((a, b) => (last(b.values) || 0) - (last(a.values) || 0));
  return <>
    <div className="agency-facts">
      <Stat name="Requests" value={n(sum("requests"))} />
      <Stat name="Refused (401, 403)" value={n(sum("refused"))} />
      <Stat name="Too many (429)" value={n(sum("tooMany"))} state={sum("tooMany") > 0 ? "warn" : ""} />
      <Stat name="Server errors (5xx)" value={n(sum("errors"))} state={sum("errors") > 0 ? "bad" : ""} />
    </div>
    <div className="line-charts">
      <LineChart title="Requests" unit="count" data={data} lines={[{ name: "All", values: answersOf(series, "", data.points) }]} />
      <LineChart title="Refused and failed answers" unit="count" data={data} lines={[{ name: "Server errors (5xx)", values: answersOf(series, "5", data.points) }, { name: "Refused (4xx)", values: answersOf(series, "4", data.points) }]} />
    </div>
    <h3>By service</h3>
    {rows.length === 0 ? <p className="muted">{failed ? "The logs could not be read." : "No requests in this time."}</p> : <div className="admin-table-wrap card"><table className="admin-table monitor-table mt-traffic"><thead><tr><th>Service</th><th>Requests</th><th>Over time</th><th>Refused</th><th>Too many</th><th>Errors</th></tr></thead><tbody>{rows.map(row => <tr key={row.service}><td>{row.service}</td><td>{words(row.requests, "count")}</td><td><Spark values={row.values} /></td><td>{words(row.refused, "count")}</td><td>{words(row.tooMany, "count")}</td><td className={row.errors ? "reviews-bad" : ""}>{words(row.errors, "count")}</td></tr>)}</tbody></table></div>}
    <h3>Slowest addresses, on average</h3>
    {slow.length === 0 ? <p className="muted">{data.failed.includes("slow") ? "These could not be read. A shorter time may work." : "None."}</p> : <div className="admin-table-wrap card"><table className="admin-table"><thead><tr><th>Service</th><th>Address</th><th>Average</th></tr></thead><tbody>{slow.map((item, i) => <tr key={i}><td>{item.labels.service}</td><td className="monitor-name">{item.labels.method} {item.labels.path}</td><td>{words(last(item.values), "seconds")}</td></tr>)}</tbody></table></div>}
  </>;
}

function Logs({ request, range }: { request: Api; range: string }) {
  const [lines, setLines] = useState<{ at: number; container: string; text: string }[] | null>(null);
  const [more, setMore] = useState(false);
  const [kind, setKind] = useState("problems");
  const [find, setFind] = useState("");
  const [asked, setAsked] = useState("");
  const [error, setError] = useState("");
  const [again, setAgain] = useState(0);
  useEffect(() => {
    let live = true;
    setError("");
    request("GET", `/v1/admin/monitoring/logs?${new URLSearchParams({ range, kind, ...(asked ? { find: asked } : {}) })}`).then(result => { if (live) { setLines(result.lines || []); setMore(Boolean(result.more)); } }, reason => { if (live) { setLines([]); setError(reason instanceof Error ? reason.message : "The logs could not be read."); } });
    return () => { live = false; };
  }, [range, kind, asked, again]);
  const search = (event: FormEvent) => { event.preventDefault(); setAsked(find.trim()); setAgain(n => n + 1); };
  return <section className="card monitor-logs" aria-label="Logs">
    <form className="access-history-tools" onSubmit={search}><label>Lines<select value={kind} onChange={event => setKind(event.target.value)}><option value="problems">Warnings, errors and refusals</option><option value="all">Every line</option></select></label><label>With these words<input type="search" maxLength={200} value={find} onChange={event => setFind(event.target.value)} /></label><button className="button raised">Look</button></form>
    <p className="muted">Kept 14 days. Lines can name people, so each search for words is kept in the access history.</p>
    {error && <p className="notice bad" role="alert">{error}</p>}
    {!lines ? <p className="muted" role="status">Loading…</p> : lines.length === 0 ? <p className="muted">{error ? "" : "Nothing in this time."}</p> : <><ol className="log-lines">{lines.map((item, i) => <li key={i} className={/\[ERROR\]/.test(item.text) ? "is-error" : /\[(WARN|REJECTED)\]/.test(item.text) ? "is-warn" : ""}><time>{new Date(item.at).toLocaleString([], { dateStyle: "short", timeStyle: "medium" })}</time> <strong>{item.container}</strong><code>{item.text}</code></li>)}</ol>{more && <p className="muted">These are the newest {lines.length}. Choose a shorter time or look for words to see others.</p>}</>}
  </section>;
}

function Alerts({ request }: { request: Api }) {
  const [data, setData] = useState<{ alerts: { at: number; name: string; text: string; urgent: boolean; firing: boolean }[]; since: number; on_call: string } | null>(null);
  const [error, setError] = useState("");
  useEffect(() => { let live = true; request("GET", "/v1/admin/monitoring/alerts").then(result => live && setData(result), reason => live && setError(reason instanceof Error ? reason.message : "The alerts could not be read.")); return () => { live = false; }; }, []);
  if (error) return <p role="alert" className="card admin-feedback">{error}</p>;
  if (!data) return <p className="muted" role="status">Loading…</p>;
  return <section className="card monitor-logs" aria-label="Alerts">
    {data.on_call ? <p><strong>On call this week:</strong> {data.on_call}</p> : <p className="notice bad">No phone gets these alerts yet. They are only listed here until each person's ntfy address is set.</p>}
    {data.alerts.length === 0 ? <p className="muted">No alert was sent since {new Date(data.since * 1000).toLocaleString()}, when the alert program last started. Anything before then is not kept here.</p> : <><div className="admin-table-wrap"><table className="admin-table"><thead><tr><th>When</th><th>Alert</th><th>State</th><th>Who was told</th></tr></thead><tbody>{data.alerts.map((item, i) => <tr key={i}><td>{new Date(item.at * 1000).toLocaleString()}</td><td>{item.text || item.name}</td><td><span className={`health-dot ${item.firing ? "health-red" : "health-green"}`}>{item.firing ? "Started" : "Fixed"}</span></td><td>{item.urgent ? "On call, at once" : "Everyone"}</td></tr>)}</tbody></table></div><p className="muted">Since {new Date(data.since * 1000).toLocaleString()}, when the alert program last started.</p></>}
    <p className="muted">Grafana still decides when an alert starts and ends.</p>
  </section>;
}
