import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { serviceBridge } from "./scripts/service-bridge.mjs";

// Settings from env/desktop.env (env/README.md); a variable already set wins. Vite hands the VITE_ ones to the app.
try {
  process.loadEnvFile(new URL("../../env/desktop.env", import.meta.url));
} catch {
  /* No file: the app's own defaults (a local server, the auth service). */
}

/** The built page shows its grey frame at once on a slow connection: the app's styles are linked after it, since a style sheet in the head
 *  keeps everything back until it has come (the app's code still waits for them). The sign-in check's code is asked for with the app's own,
 *  not after it has run. */
const quickOpening = {
  name: "quick-opening",
  apply: "build",
  transformIndexHtml: {
    order: "post",
    handler(html, { bundle }) {
      const styles = [];
      const page = html.replace(/ *<link rel="stylesheet"[^>]*>\n?/g, link => (styles.push(link.trim()), ""));
      const gate = Object.values(bundle).find(file => file.name === "RemoteGate" && file.type === "chunk")?.fileName;
      if (!styles.length || !gate) throw new Error("quick-opening: the built page has no style sheet link, or no RemoteGate file.");
      return page
        .replace("</head>", `  <link rel="modulepreload" crossorigin href="/${gate}">\n  </head>`)
        .replace("</body>", `  ${styles.join("\n    ")}\n  </body>`);
    },
  },
};

export default defineConfig({
  build: {
    outDir: "dist/client",
    // The libraries change far less often than the app: in a file of their own, a new version of the app does not fetch them again.
    rolldownOptions: { output: { codeSplitting: { groups: [{ name: "vendor", test: /node_modules[\\/](react|react-dom|scheduler|dexie)[\\/]/ }] } } },
  },
  optimizeDeps: {
    // The desktop window loads these on demand (window controls, Skip Tracing, Google sign-in). Bundled up front so a
    // first click never meets a re-bundle and a stale module address.
    include: [
      "react",
      "react-dom/client",
      "@phosphor-icons/react",
      "recharts",
      "dexie",
      "papaparse",
      "@tauri-apps/api/core",
      "@tauri-apps/api/event",
      "@tauri-apps/api/window",
      "@tauri-apps/api/webviewWindow",
    ],
  },
  server: {
    host: "0.0.0.0",
    allowedHosts: ["terminal.local"],
    warmup: {
      clientFiles: ["./src/main.jsx"],
    },
  },
  plugins: [react(), serviceBridge(), quickOpening],
});
