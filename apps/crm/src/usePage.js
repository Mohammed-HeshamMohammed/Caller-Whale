// What one page shows, asked of the server: the device holds only some of a big workspace's records, so a page that worked from those
// alone would miss the rest. The records in the answer join the ones held here (SyncEngine.loadPage), and the page then reads them from
// the state like any other, with this person's unsent changes on top. The answer itself says how many there are in all.
import { useEffect } from "react";
import { useCrm } from "./context.jsx";
import { pageKey } from "./remote/pages.ts";

/**
 * `name` is the request in api.pages, `params` what is asked for (null: nothing is). `answer` is null in the sample workspace, for clients,
 * and when the server cannot answer; the page then works from the records at hand. `partial`: there are more than the answer sent.
 * `waiting`: the first answer is still on its way, and this device does not hold everything. `from` is the state and dispatch for App,
 * which is outside the context it gives the pages.
 */
export function usePage(name, params, from) {
  const context = useCrm();
  const { state, dispatch } = from || context;
  const asks = Boolean(state.remote) && Boolean(params) && !["client", "admin"].includes(state.role);
  const key = asks ? pageKey(name, params) : "";
  const answer = (asks && state.pages?.[key]) || null;
  // Asked again when records changed; without an answer, after each sync.
  const moment = answer ? state.overviewChanges : "none-" + state.remoteCheckedAt;
  useEffect(() => {
    if (asks) dispatch({ type: "PAGE", name, params });
  // eslint-disable-next-line react-hooks/exhaustive-deps -- key already stands for name and params
  }, [asks, key, moment, dispatch]);
  const waiting = asks && state.online && state.pages?.[key] === undefined && state.leadsTotal > state.leads.length;
  return { answer, waiting, partial: Boolean(answer) && answer.total > answer.sent };
}
