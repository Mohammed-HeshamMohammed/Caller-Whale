import { defineConfig } from "vite";

// Vercel says which address the site is published at, so a shared link can show its picture (link previews need a full address).
const host = process.env.VERCEL_PROJECT_PRODUCTION_URL;

export default defineConfig({
  base: "./",
  build: { chunkSizeWarningLimit: 700 },
  plugins: [{ name: "site-url", transformIndexHtml: html => html.replaceAll("%SITE_URL%", host ? `https://${host}` : "") }],
});
