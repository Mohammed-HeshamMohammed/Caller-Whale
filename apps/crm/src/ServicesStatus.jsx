import { shownAt } from "./data.ts";
import { useEffect, useState } from "react";
import { ArrowUpRight } from "@phosphor-icons/react";
import { api, SITE } from "./remote/api.ts";
import { sizeWords } from "./workspace-settings.ts";
import { Badge, Card } from "./ui.jsx";
import { SkeletonLines } from "./Skeleton.jsx";

const STATES = { up: ["Working", "good"], degraded: ["Slow or partly working", "peach"], down: ["Not working", "danger"] };
const EVERY = 60_000;

/** Settings → Services & storage: whether each part of Caller Whale works right now, and how much of the plan's file storage is used. */
export function ServicesStatus() {
  const [parts, setParts] = useState(null);
  const [statusError, setStatusError] = useState("");
  const [storage, setStorage] = useState(null);
  const [storageError, setStorageError] = useState("");
  useEffect(() => {
    let live = true;
    const look = () =>
      api.serviceStatus().then(
        answer => live && (setParts(answer.parts || []), setStatusError("")),
        () => live && setStatusError("The status could not be read just now. It is asked again every minute."),
      );
    look();
    const timer = setInterval(look, EVERY);
    api.storage().then(answer => live && setStorage(answer), reason => live && setStorageError(reason?.message || "The storage could not be read."));
    return () => {
      live = false;
      clearInterval(timer);
    };
  }, []);
  const share = storage?.limit_bytes ? Math.min(100, Math.round((storage.used_bytes / storage.limit_bytes) * 100)) : 0;
  return (
    <div className="two-columns">
      <Card
        title="Services"
        subtitle="Whether each part of Caller Whale works right now."
        action={
          <a className="button" href={`${SITE}/status`} target="_blank" rel="noopener noreferrer">
            Status page <ArrowUpRight size={15} />
          </a>
        }
      >
        {statusError && <p className="notice bad" role="alert">{statusError}</p>}
        {!parts && !statusError && <p className="muted">Asking…</p>}
        {(parts || []).map(part => {
          const [words, tone] = STATES[part.state] || STATES.degraded;
          return (
            <div className="list-row" key={part.id}>
              <div>
                <strong>{part.name}</strong>
                {part.since && part.state !== "up" && <small>Since {shownAt(part.since * 1000, { dateStyle: "medium", timeStyle: "short" }, "en-US")}</small>}
              </div>
              <Badge tone={tone}>{words}</Badge>
            </div>
          );
        })}
      </Card>
      <Card title="File storage" subtitle="The documents kept with your leads.">
        {storageError && <p className="notice bad" role="alert">{storageError}</p>}
        {!storage && !storageError && <SkeletonLines />}
        {storage && (
          <div className="settings-form">
            <p className="storage-used">
              <strong>{sizeWords(storage.used_bytes)}</strong> {storage.limit_bytes == null ? "used" : `of ${sizeWords(storage.limit_bytes)} used`}
            </p>
            {storage.limit_bytes != null && (
              <div className="report-meter">
                <meter min="0" max="100" high="90" value={share} aria-label="File storage used" />
                <span>{share}%</span>
              </div>
            )}
            <p className="muted">{share >= 90 ? "Almost full. Delete files you no longer need, or move to a bigger plan." : "Deleting a file gives its space back."}</p>
          </div>
        )}
      </Card>
    </div>
  );
}
