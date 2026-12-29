import { useEffect, useRef, useState } from "react";
import { ArrowRight, CheckCircle, ShieldCheck } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { BLOCK_ENDINGS, REGISTRY_ENDINGS, registryProblem } from "./fileCheck.ts";
import { LiquidProgress } from "./LiquidProgress.jsx";
import { Button, Empty, Field, LeadLink, Status, count, tidyCase } from "./ui.jsx";
import { countsLeads, hasResults, isRunning, progressOf, serverChecks, serviceMissing } from "./remote/server-check.ts";

const checks = serverChecks();
const EVERY = 1500;

/**
 * The person's check of one list on the server: started here, followed until it ends, found again when they come back. `ready` is
 * null while it is not known yet whether the server can check lists, then true or false.
 */
export function useServerCheck(on, listId) {
  const [ready, setReady] = useState(null);
  const [check, setCheck] = useState(null);
  const [rows, setRows] = useState({ list: [], shown: 0 });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const list = useRef(listId);
  list.current = listId;
  // Every answer is for one list: one that arrives after the person picked another is dropped.
  const take = (forList, answer) => {
    if (list.current === forList) setCheck(answer);
  };

  useEffect(() => {
    setCheck(null);
    setError("");
    if (!on || !listId) return undefined;
    let live = true;
    checks.latest(listId).then(
      found => {
        if (!live) return;
        setReady(true);
        // One that was cancelled is nothing to come back to.
        setCheck(found?.state === "cancelled" ? null : found);
      },
      reason => {
        if (!live) return;
        setReady(!serviceMissing(reason));
        if (!serviceMissing(reason)) setError(reason.message);
      },
    );
    return () => {
      live = false;
    };
  }, [on, listId]);

  const following = isRunning(check) || check?.state === "saving";
  useEffect(() => {
    if (!following) return undefined;
    let timer;
    let live = true;
    const ask = () =>
      checks.get(check.id).then(
        answer => live && setCheck(answer),
        reason => {
          if (!live) return;
          // The service no longer knows it: it was restarted. Anything else (a moment offline) is asked again.
          if (reason.status === 404) {
            setCheck(null);
            setError("The check was lost when the server restarted. Run it again.");
          } else timer = setTimeout(ask, EVERY * 2);
        },
      );
    timer = setTimeout(ask, EVERY);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [following, check]);

  const resultsOf = hasResults(check) ? check.id : "";
  useEffect(() => {
    setRows({ list: [], shown: 0 });
    if (!resultsOf) return undefined;
    let live = true;
    checks.rows(resultsOf).then(
      page => live && setRows({ list: page.rows, shown: page.shown }),
      reason => live && setError(reason.message),
    );
    return () => {
      live = false;
    };
  }, [resultsOf]);

  async function act(work) {
    if (busy) return;
    const forList = listId;
    setBusy(true);
    setError("");
    try {
      take(forList, await work());
    } catch (reason) {
      if (list.current === forList) setError(reason.message);
    } finally {
      setBusy(false);
    }
  }
  return {
    ready,
    check,
    rows,
    error,
    busy,
    running: isRunning(check),
    finished: hasResults(check),
    sending,
    start: ({ files, ...options }) =>
      act(async () => {
        setCheck(null); // the last check's results are not this one's
        setSending(Boolean(files.dnc.length || files.blocks.length));
        try {
          return await checks.start(listId, { ...options, files: await checks.upload(files) });
        } finally {
          setSending(false);
        }
      }),
    cancel: () => act(() => checks.cancel(check.id)),
    save: () => act(() => checks.save(check.id)),
    more: () =>
      checks.rows(resultsOf, rows.list.length).then(
        page => setRows(now => (now.list.length === rows.list.length ? { list: [...now.list, ...page.rows], shown: page.shown } : now)),
        reason => setError(reason.message),
      ),
  };
}

const Metric = ({ value, label }) => (
  <div>
    <strong>{count(value || 0)}</strong>
    <small>{label}</small>
  </div>
);

/** The Results step of a check on the server. */
export function ServerCheckResults({ server, leads, onRun, onContinue }) {
  const { navigate } = useCrm();
  const { check, rows, error } = server;
  if (server.sending)
    return (
      <div className="job-progress">
        <ShieldCheck size={40} weight="light" />
        <h3>Sending your files</h3>
        <LiquidProgress value={null} label="Sending your files" />
        <p>Keep this page open until they are sent.</p>
      </div>
    );
  if (server.running) {
    const progress = progressOf(check);
    return (
      <div className="job-progress">
        <ShieldCheck size={40} weight="light" />
        <h3>{progress.label}</h3>
        <LiquidProgress value={progress.max ? (progress.value / progress.max) * 100 : null} label={progress.label} />
        <p>{countsLeads(check) ? `${progress.value.toLocaleString()} of ${progress.max.toLocaleString()} leads${check.stage === "reading_leads" ? ". Keep this page open until they are read." : check.stage === "checking_parts" ? ". A long list takes a while: you can leave this page and come back." : ""}` : "On Caller Whale's server. You can leave this page and come back."}</p>
        <Button disabled={server.busy} onClick={server.cancel}>
          Cancel check
        </Button>
      </div>
    );
  }
  const failed = check?.state === "failed" ? check.error : check ? "" : error;
  if (failed)
    return (
      <Empty
        title="The check could not finish"
        action={
          <Button disabled={server.busy} onClick={onRun}>
            Try again
          </Button>
        }
      >
        {failed} Your leads are unchanged.
      </Empty>
    );
  if (!server.finished)
    return (
      <Empty
        title={check?.state === "cancelled" ? "Check cancelled" : "Your results will appear here"}
        action={
          <Button disabled={server.busy} onClick={onRun}>
            Run check
          </Button>
        }
      >
        Your leads are unchanged until you save a check.
      </Empty>
    );
  const { counts, owners } = check;
  return (
    <>
      <div className="review-metrics">
        <Metric value={check.rows} label="leads checked" />
        {check.no_phones ? (
          <Metric value={counts["No phone"]} label="leads to find phone numbers for" />
        ) : (
          <>
            <Metric value={counts["Ready to call"]} label="ready to call" />
            <Metric value={counts.Unverified} label="valid, not proven yet" />
          </>
        )}
        <Metric value={counts["Possible duplicate"]} label="possible repeats" />
        {check.no_phones ? (
          <>
            <Metric value={owners?.owners} label="owners" />
            <Metric value={owners?.vacant} label="vacant" />
          </>
        ) : (
          <>
            <Metric value={counts["Needs review"]} label="need a look" />
            <Metric value={(counts["Wrong number"] || 0) + (counts["Do not call"] || 0)} label="blocked or wrong" />
            {counts["No phone"] > 0 && <Metric value={counts["No phone"]} label="without a phone number" />}
          </>
        )}
      </div>
      {check.no_phones && (
        <p className="notice subtle">
          This list has no phone numbers, so there is nothing to call yet. Caller Whale looked for leads that repeat another and scored each
          owner. Add phone numbers and run the check again to see which are ready to call.
        </p>
      )}
      {!check.no_phones && (
        <p className="muted">
          {check.registry
            ? `Checked against your do-not-call registry file for area ${check.registry.area_codes.length === 1 ? "code" : "codes"} ${check.registry.area_codes.join(", ")}. Numbers in other area codes were not looked up.`
            : "No do-not-call registry file was added, so numbers were not looked up on the registry. Do-not-call marks already in the CRM still apply."}
          {check.blocks > 0 && ` Number blocks were checked for ${count(check.blocks)} area ${check.blocks === 1 ? "code" : "codes"}.`}
        </p>
      )}
      <div className="review-rows">
        {rows.list.map(row => {
          const lead = leads.get(row.id);
          return (
            <div key={row.id}>
              {lead ? (
                <LeadLink lead={lead} />
              ) : (
                <span className="lead-link">
                  <strong>{tidyCase(row.name)}</strong>
                </span>
              )}
              <Status value={row.verdict} />
              <small className="muted review-why">{row.why}</small>
              {lead && <Button onClick={() => navigate("work/leads/" + row.id)}>Review</Button>}
            </div>
          );
        })}
        {rows.list.length < rows.shown && (
          <div className="show-more">
            <span>
              Showing {count(rows.list.length)} of {count(rows.shown)}
            </span>
            <Button onClick={server.more}>Show {count(Math.min(100, rows.shown - rows.list.length))} more</Button>
          </div>
        )}
      </div>
      {check.rows > rows.shown && rows.shown > 0 && (
        <p className="muted">The first {count(rows.shown)} results are shown here. Save the check to see every verdict on its lead.</p>
      )}
      {check.state === "done" && <p className="muted">These results are not on your leads yet. They wait here for 7 days, only for you.</p>}
      <Button variant="primary" onClick={onContinue}>
        {check.state === "saved" ? "See what was saved" : "Continue to save"} <ArrowRight size={16} />
      </Button>
    </>
  );
}

/** The registry and number block files a person brings to a check on the server: used for that check, then deleted there. */
export function ServerCheckFiles({ files, onChange }) {
  const [problems, setProblems] = useState({});
  const choose = async (key, accept, input) => {
    const chosen = [...input.files];
    const problem = await registryProblem(chosen, accept);
    setProblems(previous => ({ ...previous, [key]: problem }));
    if (problem) input.value = "";
    onChange(previous => ({ ...previous, [key]: problem ? [] : chosen }));
  };
  const picker = (key, title, description, accept) => (
    <Field label={title} help={(files[key].length ? files[key].map(file => file.name).join(", ") + ". " : "") + description}>
      <input type="file" multiple accept={accept} onChange={event => void choose(key, accept, event.target)} />
      {problems[key] && <span className="notice" role="alert">{problems[key]}</span>}
    </Field>
  );
  return (
    <>
      {picker("dnc", "National Do Not Call Registry file (optional)", "Your agency's own download from telemarketing.donotcall.gov, no older than 31 days. Used for this check, then deleted.", REGISTRY_ENDINGS)}
      {picker("blocks", "NANPA number block file (optional)", "Central office code file from nanpa.com. Marks numbers nobody can have.", BLOCK_ENDINGS)}
    </>
  );
}

/** The last step of a check on the server: the verdicts go onto the leads. */
export function ServerCheckSave({ server, onDone }) {
  const { check, error, busy } = server;
  const saved = check.state === "saved";
  const problem = check.error || error;
  return (
    <>
      <CheckCircle size={38} weight="light" />
      <h3>{saved ? "Check saved." : "Put the verdicts on your leads."}</h3>
      <p className="body-copy" role="status">
        {saved
          ? `${count(check.saved.changed)} ${check.saved.changed === 1 ? "lead has" : "leads have"} a new verdict.` +
            (check.saved.kept ? ` ${count(check.saved.kept)} kept the one they had, because someone changed them since the check.` : "")
          : check.state === "saving"
            ? `Saving ${check.done.toLocaleString()} of ${check.total.toLocaleString()} verdicts. Keep this page open until it is done.`
            : "Saving gives each lead its verdict. A do-not-call is never lifted, and the rest of the lead stays as it is."}
      </p>
      {problem && !saved && (
        <p className="notice" role="alert">
          {problem}
        </p>
      )}
      <div className="row">
        {saved ? (
          <Button variant="primary" onClick={onDone}>
            Open the list
          </Button>
        ) : (
          <Button variant="primary" disabled={busy || check.state === "saving"} onClick={server.save}>
            {check.state === "saving" ? "Saving…" : "Save check"}
          </Button>
        )}
      </div>
    </>
  );
}
