// The rose as data: which petals and leaves there are, and which phrase sits where on them. The shapes themselves are computed
// on the graphics card (shaders.js), so the words bend with a petal while it opens.
import atlas from "./atlas.json";

export const LANGUAGES = atlas.phrases.length;
/** Seconds from the dark to the open flower. */
export const END = 18;
/** Where the stem runs: a cubic Bézier from the ground to the flower. */
export const STEM = [[0, 0, 0], [0.5, 1.7, -0.3], [-0.5, 3.3, 0.25], [0, 5, 0]];
export const STEM_LENGTH = 5.12;
export const GROW = [0.4, 6.2]; // the stem grows between these seconds (sine in and out)

const RAD = Math.PI / 180;
const GOLDEN = 137.508;
const KIND = { petal: 0, leaf: 1, sepal: 2 };
const SURFACE = { petal: 0, stem: 1, ground: 2 };
const TEXELS = 7;

function random(seed) {
  return () => {
    seed = (seed + 0x9e3779b9) | 0;
    let x = seed ^ (seed >>> 16);
    x = Math.imul(x, 0x21f0aaad);
    x ^= x >>> 15;
    x = Math.imul(x, 0x735a2d97);
    return ((x ^ (x >>> 15)) >>> 0) / 4294967296;
  };
}

const mix = (a, b, t) => a + (b - a) * t;

/** Half the width of a petal at u (0 at its base, 1 at its tip), for width 1. The same formula is in shaders.js. */
export function outline(kind, u) {
  u = Math.min(1, Math.max(0, u));
  if (kind === KIND.petal) return ((0.16 + 0.84 * u ** 0.7) * Math.sqrt(1 - u ** 6)) / 0.77;
  return Math.sin(Math.PI * u ** 0.72) ** 0.9;
}

/** When the growing stem reaches height t (0 to 1). */
const stemReaches = t => GROW[0] + ((GROW[1] - GROW[0]) * Math.acos(1 - 2 * t)) / Math.PI;

export function buildRose(seed = 14) {
  const rnd = random(seed);
  const petals = [];

  // ---- the flower: petals on a golden-angle spiral, k = 0 the innermost, 1 the outermost ----
  const count = 44;
  for (let i = 0; i < count; i++) {
    const k = i / (count - 1), j = () => rnd() - 0.5, out = Math.max(0, (k - 0.55) / 0.45);
    petals.push({
      kind: KIND.petal, k,
      angle: i * GOLDEN + j() * 14,
      r0: 0.03 + 0.13 * k, y0: 0.1 - 0.06 * k,
      L: mix(1.34, 1.74, k ** 0.8) * (0.95 + rnd() * 0.1),
      W: mix(0.36, 1.0, k ** 0.65) * (0.93 + rnd() * 0.14),
      // angle from the flower's axis at the base, bend over the first 60 %, bend over the rest, how far it wraps round the axis
      closed: [6 + 34 * k, -(8 + 34 * k), -(6 + 22 * k), 1],
      open: [mix(4, 76, k ** 1.45) + j() * 6, -mix(5, 36, Math.sin(Math.PI * k ** 1.2)) + 8 * out, mix(4, 78, k ** 0.8) + 26 * out + j() * 12, mix(1.05, 0.66, k)],
      ruffle: 0.015 + 0.05 * k, curl: 0.08 + 0.3 * k, spiral: 0.16 * (1 - k),
      opens: 7.2 + (1 - k) * 2.4, takes: 3.4, born: 2.4 + (1 - k) * 4.2, at: [0, 0, 0], stem: 1,
    });
  }
  for (let i = 0; i < 5; i++) {
    petals.push({
      kind: KIND.sepal, k: 0.5, angle: i * 72 + 20, r0: 0.1, y0: 0.0, L: 0.95 + rnd() * 0.2, W: 0.15,
      closed: [58, -62, -14, 1.2], open: [100 + rnd() * 14, 14, 46, 0.8],
      ruffle: 0.02, curl: 0, spiral: 0, opens: 6.6 + rnd() * 0.5, takes: 3, born: 2.2 + rnd() * 0.5, at: [0, 0, 0], stem: 1,
    });
  }

  // ---- rose leaves: one leaflet at the end of a stalk and a pair behind it ----
  const stalks = [];
  for (const [stem, angle, size, side] of [[0.25, 205, 1.25, 1], [0.43, 38, 1.15, -1], [0.62, 285, 0.9, 1]]) {
    const born = stemReaches(stem) + 0.25, a = angle * RAD;
    const reach = t => [Math.cos(a) * 0.95 * size * t, size * (0.62 * t - 0.12 * t * t), Math.sin(a) * 0.95 * size * t];
    stalks.push({ stem, born, reach });
    [[1, 0, 1.2, 0.42], [0.6, 62, 0.92, 0.33], [0.52, -62, 0.92, 0.33]].forEach(([t, turn, L, W], n) => {
      petals.push({
        kind: KIND.leaf, k: rnd(), angle: angle + turn * side, r0: 0, y0: 0, L: L * size, W: W * size,
        closed: [14, -8, -6, 5], open: [62 + rnd() * 10, 14, 26, 0.9 + rnd() * 0.4],
        ruffle: 0.03, curl: 0, spiral: 0, opens: born + 0.5 + n * 0.25, takes: 3, born: born + 0.2 + n * 0.2, at: reach(t), stem,
      });
    });
  }

  // ---- words ----
  const words = [];
  let bag = [];
  const next = widest => {
    if (bag.length < 30) {
      const more = atlas.phrases.map((_, i) => i);
      for (let i = more.length - 1; i > 0; i--) { const j = Math.floor(rnd() * (i + 1)); [more[i], more[j]] = [more[j], more[i]]; }
      bag.push(...more);
    }
    const i = bag.slice(0, 30).findIndex(p => atlas.phrases[p][3] / atlas.cell <= widest);
    return i < 0 ? null : bag.splice(i, 1)[0];
  };
  const add = (phrase, surface, id, along, across, h, born) => {
    const [, x, y, wide] = atlas.phrases[phrase];
    const turn = rnd() * Math.PI * 2, far = 1.8 + rnd() * 3.4;
    words.push({
      place: [id, along, across, h], more: [(wide / atlas.cell) * h, surface, born, rnd()],
      box: [x / atlas.width, 1 - (y + atlas.cell) / atlas.height, wide / atlas.width, atlas.cell / atlas.height],
      from: [Math.cos(turn) * far, (rnd() - 0.3) * 2.4, Math.sin(turn) * far],
    });
  };
  /** Fills a line from start to end with phrases; size(a) is the text height there. What is left at the end gets a short one, made to fit. */
  const PADDING = 0.17; // empty margin of a phrase's box, as a share of its height
  const shortest = atlas.phrases.map((p, i) => [p[3] / atlas.cell, i]).sort((a, b) => a[0] - b[0]).slice(0, 24);
  const fill = (start, end, size, put) => {
    let a = start + rnd() * 0.03;
    for (let guard = 0; a < end && guard < 400; guard++) {
      let h = size(a + size(a));
      if (h < 0.03) { a += 0.02; continue; }
      let p = next((end - a) / h);
      if (p === null) {
        const [aspect, i] = shortest[Math.floor(rnd() * shortest.length)];
        h = Math.min(h, (end - a) / aspect);
        if (h < 0.045) return;
        p = i;
      }
      put(p, a, h);
      a += (atlas.phrases[p][3] / atlas.cell - PADDING) * h;
    }
  };

  petals.forEach((p, id) => {
    const row = p.kind === KIND.petal ? 0.088 : 0.075;
    const rows = Math.max(3, Math.round((2 * p.W) / row));
    for (let r = 0; r < rows; r++) {
      const v = -1 + (2 * r + 1) / rows;
      // The outer rows stop sooner, where the rounded tip cuts them off.
      fill(p.L * 0.05, p.L * (p.kind === KIND.petal ? 1 - 0.05 * v * v : 0.93), a => ((2 * p.W * outline(p.kind, a / p.L)) / rows) * 1.42,
        (phrase, a, h) => add(phrase, SURFACE.petal, id, a, v, h, p.born + (a / p.L) * 0.8 + rnd() * 1.2));
    }
  });
  const lines = 7;
  for (let r = 0; r < lines; r++) {
    fill(0.02, STEM_LENGTH * 0.985, a => 0.115 - 0.006 * a, (phrase, a, h) =>
      add(phrase, SURFACE.stem, 0, a / STEM_LENGTH, (r / lines) * Math.PI * 2, h, stemReaches(a / STEM_LENGTH) - 0.5 + rnd() * 0.5));
  }
  for (let ring = 0, r = 0.55; r < 7.5; ring++, r *= 1.2) {
    const h = 0.12 + 0.045 * r, start = rnd() * 6.28;
    fill(0, Math.PI * 2 * r - h * 0.5, () => h, (phrase, a) => add(phrase, SURFACE.ground, 0, start + a / r, r, h, 0.1 + r * 0.28 + rnd() * 0.6));
  }

  // ---- packed for the graphics card ----
  const table = new Float32Array(petals.length * TEXELS * 4);
  petals.forEach((p, i) => {
    const deg = ([a, b, c, wrap]) => [a * RAD, b * RAD, c * RAD, wrap];
    table.set([
      p.angle * RAD, p.r0, p.y0, p.kind, p.L, p.W, p.k, rnd() * 6.28, ...deg(p.closed), ...deg(p.open),
      p.opens, p.takes, p.born, p.stem, ...p.at, 0, p.ruffle, p.curl, p.spiral, 0,
    ], i * TEXELS * 4);
  });
  const pack = (key, n) => { const a = new Float32Array(words.length * n); words.forEach((w, i) => a.set(w[key], i * n)); return a; };
  return {
    petals: petals.length, table, texels: TEXELS, stalks, count: words.length,
    place: pack("place", 4), more: pack("more", 4), box: pack("box", 4), from: pack("from", 3),
  };
}
