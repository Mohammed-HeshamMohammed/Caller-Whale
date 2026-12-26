// Draws every phrase in phrases.json once into ../src/atlas.webp, as a signed distance field (sharp at any zoom, and the
// distance outside a letter gives the glow), and writes where each one sits to ../src/atlas.json.
//
//   npm install && npm run bake      (needs Playwright with Chromium)
//
// It stops if a phrase would be drawn with a font other than the one chosen for its script, so no empty boxes get baked in.
import { createServer } from "node:http";
import { readFile, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { extname, join, normalize } from "node:path";
import { fileURLToPath } from "node:url";

const { chromium } = createRequire(import.meta.url)("playwright");
const here = fileURLToPath(new URL(".", import.meta.url));
const phrases = JSON.parse(await readFile(join(here, "phrases.json"), "utf8"));

// script -> [package, css file, family, size relative to Latin]
const FONTS = {
  latin: ["lora", "600-italic", "Lora", 1],
  greek: ["noto-serif", "600-italic", "Noto Serif", 0.95],
  arabic: ["noto-naskh-arabic", "600", "Noto Naskh Arabic", 1.1],
  urdu: ["noto-nastaliq-urdu", "600", "Noto Nastaliq Urdu", 0.8],
  hebrew: ["noto-serif-hebrew", "600", "Noto Serif Hebrew", 1],
  devanagari: ["noto-serif-devanagari", "600", "Noto Serif Devanagari", 0.95],
  bengali: ["noto-serif-bengali", "600", "Noto Serif Bengali", 1],
  gurmukhi: ["noto-serif-gurmukhi", "600", "Noto Serif Gurmukhi", 0.95],
  gujarati: ["noto-serif-gujarati", "600", "Noto Serif Gujarati", 0.95],
  oriya: ["noto-serif-oriya", "600", "Noto Serif Oriya", 0.95],
  tamil: ["noto-serif-tamil", "600", "Noto Serif Tamil", 0.85],
  telugu: ["noto-serif-telugu", "600", "Noto Serif Telugu", 0.9],
  kannada: ["noto-serif-kannada", "600", "Noto Serif Kannada", 0.9],
  malayalam: ["noto-serif-malayalam", "600", "Noto Serif Malayalam", 0.85],
  sinhala: ["noto-serif-sinhala", "600", "Noto Serif Sinhala", 0.9],
  tibetan: ["noto-serif-tibetan", "600", "Noto Serif Tibetan", 0.95],
  myanmar: ["noto-serif-myanmar", "600", "Noto Serif Myanmar", 0.85],
  thai: ["noto-serif-thai", "600", "Noto Serif Thai", 1],
  lao: ["noto-serif-lao", "600", "Noto Serif Lao", 1],
  khmer: ["noto-serif-khmer", "600", "Noto Serif Khmer", 0.9],
  georgian: ["noto-serif-georgian", "600", "Noto Serif Georgian", 0.95],
  armenian: ["noto-serif-armenian", "600", "Noto Serif Armenian", 0.95],
  ethiopic: ["noto-serif-ethiopic", "600", "Noto Serif Ethiopic", 0.95],
  jp: ["noto-serif-jp", "600", "Noto Serif JP", 0.95],
  kr: ["noto-serif-kr", "600", "Noto Serif KR", 0.95],
  sc: ["noto-serif-sc", "600", "Noto Serif SC", 0.95],
  tc: ["noto-serif-tc", "600", "Noto Serif TC", 0.95],
  cherokee: ["noto-sans-cherokee", "600", "Noto Sans Cherokee", 0.95],
  canadian: ["noto-sans-canadian-aboriginal", "600", "Noto Sans Canadian Aboriginal", 0.95],
};
const RTL = new Set(["arabic", "urdu", "hebrew"]);
const OPT = { width: 2048, cell: 88, ink: 60, spread: 12, over: 4, size: 58 };

const links = Object.values(FONTS).map(([p, css]) => `<link rel="stylesheet" href="/node_modules/@fontsource/${p}/${css}.css">`);
const spans = phrases.map(([, text, s]) =>
  `<p dir="${RTL.has(s) ? "rtl" : "ltr"}" style="font:${FONTS[s][1].includes("italic") ? "italic " : ""}600 40px '${FONTS[s][2]}'">${text}</p>`);
const page_ = `<!doctype html><meta charset="utf-8">${links.join("")}${spans.join("")}`;
const TYPES = { ".css": "text/css", ".woff2": "font/woff2", ".woff": "font/woff" };
const server = createServer(async (req, res) => {
  if (req.url === "/") return res.setHeader("content-type", "text/html").end(page_);
  try {
    const path = normalize(decodeURIComponent(req.url.split("?")[0])).replace(/^(\.\.[/\\])+/, "");
    res.setHeader("content-type", TYPES[extname(path)] ?? "application/octet-stream");
    res.end(await readFile(join(here, path)));
  } catch { res.writeHead(404).end(); }
}).listen(0, "127.0.0.1");
await new Promise(ok => server.once("listening", ok));

const browser = await chromium.launch();
try {
  const page = await browser.newPage();
  await page.goto(`http://127.0.0.1:${server.address().port}/`);
  await page.evaluate(() => document.fonts.ready);

  // Which fonts did the browser really use?
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("DOM.enable");
  await cdp.send("CSS.enable");
  const { root } = await cdp.send("DOM.getDocument");
  const { nodeIds } = await cdp.send("DOM.querySelectorAll", { nodeId: root.nodeId, selector: "p" });
  const wrong = [];
  for (const [i, nodeId] of nodeIds.entries()) {
    const { fonts } = await cdp.send("CSS.getPlatformFontsForNode", { nodeId });
    const want = FONTS[phrases[i][2]][2];
    if (fonts.some(f => !f.familyName.startsWith(want))) wrong.push(`${phrases[i][0]}: ${fonts.map(f => `${f.familyName} x${f.glyphCount}`).join(", ")}`);
  }
  if (wrong.length) throw new Error(`Drawn with another font:\n  ${wrong.join("\n  ")}`);

  const out = await page.evaluate(({ phrases, FONTS, rtl, OPT }) => {
    const { width, cell, ink, spread, over, size } = OPT;
    // Exact squared distance to the nearest zero of f, along one line (Felzenszwalb and Huttenlocher).
    const line = (f, n, d, v, z) => {
      let k = 0; v[0] = 0; z[0] = -1e20; z[1] = 1e20;
      for (let q = 1; q < n; q++) {
        let s;
        do { const r = v[k]; s = (f[q] - f[r] + q * q - r * r) / (2 * (q - r)); } while (s <= z[k] && --k > -1);
        k++; v[k] = q; z[k] = s; z[k + 1] = 1e20;
      }
      for (let q = 0, j = 0; q < n; q++) { while (z[j + 1] < q) j++; const r = v[j]; d[q] = f[r] + (q - r) ** 2; }
    };
    const edt = (g, w, h) => {
      const n = Math.max(w, h), f = new Float64Array(n), d = new Float64Array(n), v = new Int32Array(n), z = new Float64Array(n + 1);
      for (let x = 0; x < w; x++) { for (let y = 0; y < h; y++) f[y] = g[y * w + x]; line(f, h, d, v, z); for (let y = 0; y < h; y++) g[y * w + x] = d[y]; }
      for (let y = 0; y < h; y++) { for (let x = 0; x < w; x++) f[x] = g[y * w + x]; line(f, w, d, v, z); for (let x = 0; x < w; x++) g[y * w + x] = d[x]; }
      return g;
    };
    const draw = document.createElement("canvas"), c = draw.getContext("2d", { willReadFrequently: true });
    const glyphs = phrases.map(([lang, text, script]) => {
      const [, css, family, rel] = FONTS[script];
      const set = px => { c.font = `${css.includes("italic") ? "italic " : ""}600 ${px}px "${family}"`; c.direction = rtl.includes(script) ? "rtl" : "ltr"; c.textAlign = "left"; };
      let px = size * rel * over;
      set(px);
      let m = c.measureText(text);
      const high = m.actualBoundingBoxAscent + m.actualBoundingBoxDescent;
      if (high > ink * over) { px *= (ink * over) / high; set(px); m = c.measureText(text); }
      const wide = Math.ceil((m.actualBoundingBoxLeft + m.actualBoundingBoxRight) / over) + spread * 2;
      const W = wide * over, H = cell * over;
      draw.width = W; draw.height = H; set(px); c.fillStyle = "#fff";
      const up = m.actualBoundingBoxAscent, down = m.actualBoundingBoxDescent;
      c.fillText(text, spread * over + m.actualBoundingBoxLeft, H / 2 + (up - down) / 2);
      const a = c.getImageData(0, 0, W, H).data, inside = new Float64Array(W * H), outside = new Float64Array(W * H);
      for (let i = 0; i < W * H; i++) { const on = a[i * 4 + 3] > 127; inside[i] = on ? 1e20 : 0; outside[i] = on ? 0 : 1e20; }
      edt(inside, W, H); edt(outside, W, H);
      const px8 = new Uint8ClampedArray(wide * cell);
      for (let y = 0; y < cell; y++) for (let x = 0; x < wide; x++) {
        let s = 0;
        for (let j = 0; j < over; j++) for (let k = 0; k < over; k++) { const i = (y * over + j) * W + x * over + k; s += Math.sqrt(inside[i]) - Math.sqrt(outside[i]); }
        px8[y * wide + x] = 255 * (0.5 + s / (over * over) / over / (2 * spread));
      }
      return { lang, wide, px8 };
    });
    // Rows, widest first, so little is wasted.
    const order = glyphs.map((_, i) => i).sort((a, b) => glyphs[b].wide - glyphs[a].wide), rows = [];
    for (const i of order) {
      let r = rows.find(r => r.x + glyphs[i].wide <= width);
      if (!r) rows.push(r = { x: 0, y: rows.length * cell });
      Object.assign(glyphs[i], { x: r.x, y: r.y }); r.x += glyphs[i].wide;
    }
    const height = rows.length * cell, sheet = document.createElement("canvas");
    sheet.width = width; sheet.height = height;
    const s = sheet.getContext("2d"), img = s.createImageData(width, height);
    for (let i = 3; i < img.data.length; i += 4) img.data[i] = 255;
    for (const g of glyphs) for (let y = 0; y < cell; y++) for (let x = 0; x < g.wide; x++) {
      const o = ((g.y + y) * width + g.x + x) * 4;
      img.data[o] = img.data[o + 1] = img.data[o + 2] = g.px8[y * g.wide + x];
    }
    s.putImageData(img, 0, 0);
    return { height, url: sheet.toDataURL("image/webp", 0.92), at: glyphs.map(g => [g.lang, g.x, g.y, g.wide]) };
  }, { phrases, FONTS, rtl: [...RTL], OPT });

  await writeFile(join(here, "../src/atlas.webp"), Buffer.from(out.url.split(",")[1], "base64"));
  await writeFile(join(here, "../src/atlas.json"), JSON.stringify({ width: OPT.width, height: out.height, cell: OPT.cell, spread: OPT.spread, phrases: out.at }) + "\n");
  console.log(`${phrases.length} phrases, ${OPT.width}x${out.height}`);
} finally {
  await browser.close();
  server.close();
}
