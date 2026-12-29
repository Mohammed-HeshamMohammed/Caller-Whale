// Every page is drawn once for every role that may open it, with the sample records: a mistake that only shows when a page opens fails here.
import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import { after, test } from "node:test";
import { fileURLToPath } from "node:url";
import { createServer } from "vite";

// Drawn without a browser, React wants a server value for each store the pages listen to: here it is the store's own value. Set before
// anything imports React, whose names are read once.
const require = createRequire(import.meta.url);
const React = require("react");
const listen = React.useSyncExternalStore;
React.useSyncExternalStore = (subscribe, value, serverValue = value) => listen(subscribe, value, serverValue);
const { renderToString } = require("react-dom/server");

const vite = await createServer({
  root: fileURLToPath(new URL("..", import.meta.url)),
  cacheDir: path.join(tmpdir(), "callerwhale-page-tests"),
  server: { middlewareMode: true, ws: false, watch: null },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: "custom",
  logLevel: "error",
});
after(() => vite.close());

const load = file => vite.ssrLoadModule(`/src/${file}`);
const { CrmContext } = await load("context.jsx");
const { ROLES, seedState } = await load("data.ts");
const { navCounts } = await load("model.ts");

// The page of each address, as in App.jsx.
const PAGES = {
  dashboard: ["Dashboard.jsx", "Dashboard"],
  leads: ["Leads.jsx", "Leads"],
  calls: ["Work.jsx", "Calls"],
  deals: ["Work.jsx", "Deals"],
  handoffs: ["Work.jsx", "Handoffs"],
  tasks: ["Work.jsx", "Tasks"],
  calendar: ["Work.jsx", "Calendar"],
  inbox: ["Work.jsx", "Inbox"],
  mail: ["Work.jsx", "Mail"],
  lists: ["DataPages.jsx", "Lists"],
  skip: ["DataPages.jsx", "SkipTracing"],
  team: ["Team.jsx", "Team"],
  reports: ["Management.jsx", "Reports"],
  settings: ["Management.jsx", "Settings"],
};
const nothing = () => {};

for (const [page, [file, name]] of Object.entries(PAGES)) {
  test(`the ${page} page opens for every role`, async () => {
    const Page = (await load(file))[name];
    assert.ok(Page, `${file} has no ${name}`);
    for (const role of Object.keys(ROLES).filter(key => ROLES[key].pages.includes(page))) {
      const state = { ...seedState(), role };
      const context = { state, dispatch: nothing, counts: navCounts(state, ROLES[role]), navigate: nothing, notify: nothing, route: page, connection: null, importJobs: [], refreshImports: nothing, connect: nothing, signOut: nothing, switchWorkspace: nothing, sidebarCollapsed: false, setSidebarPreference: nothing };
      let html = "";
      assert.doesNotThrow(() => { html = renderToString(React.createElement(CrmContext.Provider, { value: context }, React.createElement(Page))); }, `${page} as ${role}`);
      assert.ok(html.length > 200, `${page} as ${role} is empty`);
    }
  });
}
