import { GROW } from "./rose.js";

const f = n => n.toFixed(4);

/** The shapes: every point of the plant as a function of where it is on its petal, leaf or stem, and of the time. */
const shapes = /* glsl */ `
  precision highp float;
  precision highp sampler2D;
  uniform sampler2D uPetals;
  uniform float uT, uTime, uSway;
  uniform vec3 uStem[4];
  uniform mat3 uHeadTurn;

  float ease(float x) { x = clamp(x, 0., 1.); return x * x * x * (x * (x * 6. - 15.) + 10.); }
  float grown() { return max(.02, .5 - .5 * cos(3.14159265 * clamp((uT - ${f(GROW[0])}) / ${f(GROW[1] - GROW[0])}, 0., 1.))); }
  vec3 stemAt(float t) {
    float s = 1. - t;
    return s * s * s * uStem[0] + 3. * s * s * t * uStem[1] + 3. * s * t * t * uStem[2] + t * t * t * uStem[3];
  }
  vec3 stemAlong(float t) {
    float s = 1. - t;
    return normalize(s * s * (uStem[1] - uStem[0]) + 2. * s * t * (uStem[2] - uStem[1]) + t * t * (uStem[3] - uStem[2]));
  }
  float headSize() { return mix(.16, 1., ease((uT - 1.) / 7.)); }
  /** The plant moves a little in the air, more the higher up. */
  vec3 sway(vec3 p) {
    float h = p.y * p.y * .04 * uSway;
    return p + vec3(sin(uTime * .55) * .05 + sin(uTime * 1.1 + p.y) * .012, 0., cos(uTime * .43) * .04) * h;
  }

  struct Petal {
    float angle, r0, y0, kind, L, W, k, seed;
    vec4 bend;            // angle at the base, first bend, second bend, wrap
    float ruffle, curl, spiral, open, size, stem;
    vec3 at;
  };
  Petal petalNo(int i) {
    vec4 a = texelFetch(uPetals, ivec2(0, i), 0), b = texelFetch(uPetals, ivec2(1, i), 0);
    vec4 closed = texelFetch(uPetals, ivec2(2, i), 0), opened = texelFetch(uPetals, ivec2(3, i), 0);
    vec4 t = texelFetch(uPetals, ivec2(4, i), 0), e = texelFetch(uPetals, ivec2(5, i), 0), g = texelFetch(uPetals, ivec2(6, i), 0);
    Petal p;
    p.angle = a.x; p.r0 = a.y; p.y0 = a.z; p.kind = a.w;
    p.L = b.x; p.W = b.y; p.k = b.z; p.seed = b.w;
    p.open = ease((uT - t.x) / t.y);
    p.bend = mix(closed, opened, p.open);
    p.stem = t.w; p.at = e.xyz;
    p.ruffle = g.x; p.curl = g.y * p.open; p.spiral = g.z;
    p.size = p.kind == 1. ? ease((uT - t.z + .3) / 2.4) : step(t.z - .2, uT);
    return p;
  }
  float outline(float kind, float u) {
    u = clamp(u, 0., 1.);
    if (kind == 0.) return (.16 + .84 * pow(u, .7)) * sqrt(max(0., 1. - pow(u, 6.))) / .77;
    return pow(max(0., sin(3.14159265 * pow(u, .72))), .9);
  }
  /** Along a circular arc: from angle phi, turning by c over length len, after distance t. */
  vec2 arc(float phi, float c, float len, float t) {
    float k = (abs(c) < .002 ? .002 : c) / len;
    return vec2(cos(phi) - cos(phi + k * t), sin(phi + k * t) - sin(phi)) / k;
  }
  /** A point on a petal: a along its middle, s across, both in lengths. */
  vec3 onPetal(Petal p, float a, float s) {
    float m = .6 * p.L, phi = p.bend.x + p.bend.y * min(a, m) / m;
    vec2 mid = arc(p.bend.x, p.bend.y, m, min(a, m));
    if (a > m) { mid += arc(phi, p.bend.z, p.L - m, a - m); phi += p.bend.z * (a - m) / (p.L - m); }
    // v: how far out to the side, measured against the full width, so the narrowing tip does not fold over
    float u = clamp(a / p.L, 0., 1.), v = clamp(s / (.95 * p.W), -1.2, 1.2);
    float rho = p.r0 + mid.x;
    float bow = max(.03, p.kind == 0. ? p.bend.w / max(rho, .17) : p.bend.w);
    float turn = clamp(s * bow, -3., 3.);
    vec3 er = vec3(cos(p.angle), 0., sin(p.angle)), up = vec3(0., 1., 0.), side = vec3(-er.z, 0., er.x);
    vec3 inward = -er * cos(phi) + up * sin(phi);
    float lift = (1. - cos(turn)) / bow - p.spiral * s
      - p.curl * p.W * smoothstep(.4, 1., u) * abs(v * v * v)
      + p.ruffle * sin(u * 9. + v * 3.5 + p.seed) * v * v * u;
    vec3 q = er * rho + up * (p.y0 + mid.y) + side * sin(turn) / bow + inward * lift;
    if (p.kind == 1.) return sway(stemAt(p.stem) + p.size * (p.at + q));
    return sway(stemAt(grown()) + headSize() * (uHeadTurn * q));
  }
  float stemWidth(float t) { return .062 + .03 * pow(1. - t, 2.) + .03 * smoothstep(.93, 1., t); }
  vec3 onStem(float t, float angle, float r) {
    vec3 T = stemAlong(t), N = normalize(cross(T, vec3(0., 0., 1.))), B = cross(T, N);
    return sway(stemAt(t) + (N * cos(angle) + B * sin(angle)) * r);
  }
`;

const light = /* glsl */ `
  /** Key light from above the viewer's right shoulder, a softer one from the left. */
  float lit(vec3 N) {
    return .13 + .95 * pow(max(0., dot(N, normalize(vec3(.45, .75, .6)))), 1.6) + .2 * max(0., dot(N, normalize(vec3(-.8, .15, .5))));
  }
`;

export const words = {
  vertex: /* glsl */ `
    ${shapes}
    in vec4 aPlace, aMore, aBox;
    in vec3 aFrom;
    out vec2 vUv, vBack, vPx;
    out vec3 vN, vV;
    out vec4 vWhat;  // surface or kind, u, k, seed
    out float vFresh, vShow, vRing;
    uniform vec2 uAtlas;
    void main() {
      float born = aMore.z, e = .012, t = clamp((uT - born) / 1.7, 0., 1.), near = 1. - pow(1. - t, 3.);
      float x = position.x, y = position.y, small = aMore.y < 1.5 ? mix(.45, 1., near) : 1., h = aPlace.w * small, len = aMore.x * small;
      vec3 P, A, S;
      vWhat = vec4(0., 0., 0., aMore.w);
      vRing = 0.;
      if (aMore.y < .5) {
        Petal p = petalNo(int(aPlace.x));
        float a = aPlace.y + x * len, s = aPlace.z * p.W * outline(p.kind, min(a / p.L, .97)) + y * h;
        P = onPetal(p, a, s);
        A = onPetal(p, a + e, s) - P;
        S = onPetal(p, a, s + e) - P;
        vWhat.x = p.kind; vWhat.y = a / p.L; vWhat.z = p.k;
      } else if (aMore.y < 1.5) {
        float at = aPlace.y + x * len / 5.12, r = stemWidth(at), turn = aPlace.z + aPlace.y * 9. + x * .5 + y * h / r;
        at = min(at, 1.);
        P = onStem(at, turn, r);
        A = onStem(at + e, turn, r) - P;
        S = onStem(at, turn + e, r) - P;
        vWhat.x = 3.; vWhat.y = at;
      } else {
        float r = aPlace.z + y * h, turn = aPlace.y + (x * len) / aPlace.z;
        P = vec3(cos(turn) * r, 0., sin(turn) * r);
        A = vec3(-sin(turn), 0., cos(turn)); S = vec3(cos(turn), 0., sin(turn));
        vWhat.x = 4.; vWhat.y = r;
        // a ring of light runs outwards over the ground when the flower opens
        float wave = r - (uT - 8.) * 1.5;
        vRing = exp(-wave * wave * 2.5) * step(8., uT);
        near = 1.;
      }
      vec3 N = normalize(cross(A, S) + 1e-9), V = normalize(cameraPosition - P);
      if (dot(N, V) < 0.) N = -N;
      float turn = (1. - near) * 2.6;
      vec3 from = aFrom * (1. - near);
      from.xz = mat2(cos(turn), sin(turn), -sin(turn), cos(turn)) * from.xz;
      P += N * .009 + from;
      P.y = max(P.y, .01);
      vN = N; vV = V;
      vUv = aBox.xy + vec2(x, y + .5) * aBox.zw;
      vBack = aBox.xy + vec2(1. - x, y + .5) * aBox.zw;
      vPx = vUv * uAtlas;
      vShow = aMore.y < 1.5 ? smoothstep(0., .5, t) * mix(.35, 1., near * near) : smoothstep(0., .6, t);
      vFresh = exp(-max(0., uT - born - 1.) * 1.2);
      gl_Position = projectionMatrix * viewMatrix * vec4(P, 1.);
      // Drawn where they are, but tested a hair nearer, so the coarser petal under them never swallows a letter.
      vec4 nearer = projectionMatrix * viewMatrix * vec4(P + V * .028, 1.);
      gl_Position.z = nearer.z / nearer.w * gl_Position.w;
    }`,
  fragment: /* glsl */ `
    precision highp float;
    uniform sampler2D uMap;
    uniform float uSpread;
    in vec2 vUv, vBack, vPx;
    in vec3 vN, vV;
    in vec4 vWhat;
    in float vFresh, vShow, vRing;
    out vec4 color;
    ${light}
    void main() {
      if (vShow < .003) discard;
      // Read from behind, a phrase would be mirrored: turn it round.
      float d = texture(uMap, gl_FrontFacing ? vUv : vBack).r;
      vec2 gx = dFdx(vPx), gy = dFdy(vPx);
      float perPixel = sqrt(max(dot(gx, gx), dot(gy, gy)) * .5 + .5 * min(dot(gx, gx), dot(gy, gy)));
      float range = max(1.6, 2. * uSpread / perPixel);
      float ink = clamp((d - .5 + .05 * smoothstep(1., 4., perPixel)) * range + .5, 0., 1.);
      float halo = pow(smoothstep(.04, .5, d), 2.6);

      vec3 N = normalize(vN), base, fresh;
      float edge = pow(1. - abs(dot(N, normalize(vV))), 2.), u = vWhat.y, shade = lit(N);
      if (vWhat.x < .5) {
        base = mix(vec3(.20, .0, .006), vec3(.72, .004, .016), smoothstep(.05, .7, u));
        base = mix(base, vec3(.95, .045, .03), smoothstep(.72, 1., u) * .8);
        base *= mix(.62, 1.08, vWhat.z) * (.82 + .36 * vWhat.w);
        fresh = vec3(.95, .035, .03);
        base = base * shade * 1.6 + vec3(.7, .02, .02) * edge * .2;
      } else if (vWhat.x < 3.5) {
        base = mix(vec3(.015, .13, .035), vec3(.10, .40, .12), vWhat.x < 2.5 ? u : .35) * (.75 + .5 * vWhat.w);
        fresh = vec3(.10, .62, .20);
        base = base * shade * 1.2 + vec3(.1, .45, .18) * edge * .15;
      } else {
        base = vec3(.42, .02, .03) * exp(-u * .42) * (.35 + .5 * vWhat.w) + vec3(1., .1, .08) * vRing * .7;
        fresh = vec3(.8, .06, .06) * .5;
      }
      vec3 c = mix(base, fresh, vFresh * .8);
      color = vec4(c * ink + c * halo * (.07 + .22 * vFresh + .25 * vRing), ink) * vShow;
    }`,
};

const solidFragment = /* glsl */ `
  precision highp float;
  in vec3 vN, vV;
  in vec4 vWhat;   // kind, u, v, k
  in float vShow;
  out vec4 color;
  ${light}
  void main() {
    if (vShow < .002) discard;
    vec3 N = normalize(vN), V = normalize(vV);
    if (dot(N, V) < 0.) N = -N;
    float u = vWhat.y, v = abs(vWhat.z), edge = pow(1. - dot(N, V), 3.), shade = lit(N);
    vec3 c;
    if (vWhat.x < .5) {
      c = mix(vec3(.010, 0., .0008), vec3(.085, .0004, .003), smoothstep(.1, .95, u)) * mix(.55, 1., vWhat.w) * shade;
      float rim = smoothstep(.93, 1., max(v * smoothstep(.1, .5, u), (u - .9) * 10. * .99));
      c += vec3(.4, .008, .01) * edge * .22 + vec3(.6, .02, .02) * rim * .3 * shade;
    } else {
      if (vWhat.x == 1. && v > 1.02 - .13 * fract(u * 13.)) discard;
      c = mix(vec3(.002, .018, .006), vec3(.008, .05, .018), u) * shade + vec3(.05, .2, .08) * edge * .25;
      if (vWhat.x < 2.5) c += vec3(.05, .22, .08) * smoothstep(.05, .0, v) * .5;
    }
    color = vec4(c * vShow, 1.);
  }`;

/** The dark body of each petal and leaf. It hides what is behind it, so the flower reads as solid and the words stay legible. */
export const bodies = {
  vertex: /* glsl */ `
    ${shapes}
    out vec3 vN, vV;
    out vec4 vWhat;
    out float vShow;
    void main() {
      Petal p = petalNo(gl_InstanceID);
      float u = 1. - pow(1. - position.x, 2.), v = position.y, e = .01;
      float a = u * p.L, s = v * p.W * outline(p.kind, u);
      vec3 P = onPetal(p, a, s), A = onPetal(p, a + e, s) - P, S = onPetal(p, a, s + e) - P;
      vN = normalize(cross(A, S) + 1e-9); vV = cameraPosition - P;
      vWhat = vec4(p.kind, u, v, p.k);
      float born = texelFetch(uPetals, ivec2(4, gl_InstanceID), 0).z;
      vShow = smoothstep(born - .2, born + 1.6, uT);
      gl_Position = vShow <= 0. ? vec4(2., 2., 2., 1.) : projectionMatrix * viewMatrix * vec4(P, 1.);
    }`,
  fragment: solidFragment,
};

/** Stem, thorns, leaf stalks and the green knob under the flower. aPart: how the vertex moves (0 stem, 1 with the stem, 2 with the flower). */
export const stem = {
  vertex: /* glsl */ `
    ${shapes}
    in vec3 aOff;
    in vec3 aPart;   // part, place on the stem, second it appears
    out vec3 vN, vV;
    out vec4 vWhat;
    out float vShow;
    void main() {
      vec3 P;
      vN = normal;
      if (aPart.x < .5) {
        float tip = grown(), t = min(aPart.y, tip);
        P = onStem(t, aOff.x, stemWidth(t) * .97 * sqrt(clamp((tip - aPart.y) / .05, 0., 1.)));
        vN = normalize(P - sway(stemAt(t)) + 1e-9);
      } else if (aPart.x < 1.5) {
        P = sway(stemAt(aPart.y) + aOff * ease((uT - aPart.z) / 2.2));
      } else {
        P = sway(stemAt(grown()) + headSize() * (uHeadTurn * aOff));
        vN = uHeadTurn * normal;
      }
      vV = cameraPosition - P;
      vWhat = vec4(3., .5, .5, 0.);
      vShow = smoothstep(0., 1.5, uT);
      gl_Position = projectionMatrix * viewMatrix * vec4(P, 1.);
    }`,
  fragment: solidFragment,
};

/** Slow embers in the air. */
export const embers = {
  vertex: /* glsl */ `
    precision highp float;
    in float aSeed;
    uniform float uTime, uT, uPixels;
    out float vA;
    void main() {
      vec3 p = position;
      p.y = mod(p.y + uTime * (.04 + .1 * aSeed), 9.);
      p.x += sin(uTime * .2 + aSeed * 50.) * .4;
      p.z += cos(uTime * .17 + aSeed * 31.) * .4;
      vec4 m = viewMatrix * vec4(p, 1.);
      vA = (.3 + .7 * pow(.5 + .5 * sin(uTime * (.6 + aSeed) + aSeed * 90.), 3.)) * smoothstep(0., 3., uT) * smoothstep(0., .8, p.y) * smoothstep(9., 7., p.y);
      gl_PointSize = min(9., (.012 + .022 * aSeed) * uPixels / max(1., -m.z));
      gl_Position = projectionMatrix * m;
    }`,
  fragment: /* glsl */ `
    precision highp float;
    in float vA;
    out vec4 color;
    void main() {
      float d = length(gl_PointCoord - .5);
      color = vec4(vec3(1., .22, .12) * smoothstep(.5, 0., d) * vA * .55, 0.);
    }`,
};

/** Behind everything: almost black, with a dull red glow around the flower. */
export const backdrop = {
  vertex: /* glsl */ `out vec2 vP; void main() { vP = position.xy; gl_Position = vec4(position.xy, 1., 1.); }`,
  fragment: /* glsl */ `
    precision highp float;
    in vec2 vP;
    out vec4 color;
    uniform float uT, uAspect;
    void main() {
      float d = length(vP * vec2(max(.7, uAspect * .75), 1.) - vec2(0., .18));
      vec3 c = vec3(.0022, .0009, .0014) + vec3(.012, .0006, .0016) * exp(-d * d * 1.7) * smoothstep(1., 11., uT);
      color = vec4(c, 1.);
    }`,
};

/** Last of all, a trace of noise, so the dark red fades smoothly instead of in visible steps. */
export const grain = {
  uniforms: { tDiffuse: { value: null } },
  vertexShader: /* glsl */ `varying vec2 vUv; void main() { vUv = uv; gl_Position = vec4(position.xy, 0., 1.); }`,
  fragmentShader: /* glsl */ `
    uniform sampler2D tDiffuse;
    varying vec2 vUv;
    float noise(vec2 p) { vec3 q = fract(p.xyx * .1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
    void main() {
      gl_FragColor = texture2D(tDiffuse, vUv) + (noise(gl_FragCoord.xy) + noise(gl_FragCoord.yx + 71.) - 1.) / 255.;
    }`,
};
