import "@fontsource/lora/latin-400-italic.css";
import "./style.css";
import {
  AddEquation, AdditiveBlending, BufferAttribute, BufferGeometry, ClampToEdgeWrapping, CustomBlending, DataTexture, DoubleSide, FloatType, GLSL3,
  HalfFloatType, InstancedBufferAttribute, InstancedBufferGeometry, LinearFilter, LinearMipmapLinearFilter, Matrix3, Matrix4, Mesh, NearestFilter,
  NeutralToneMapping, OneFactor, OneMinusSrcAlphaFactor, PerspectiveCamera, PlaneGeometry, Points, Quaternion, RawShaderMaterial, RGBAFormat, Scene,
  TextureLoader, Vector2, Vector3, WebGLRenderer, WebGLRenderTarget,
} from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { EffectComposer } from "three/addons/postprocessing/EffectComposer.js";
import { OutputPass } from "three/addons/postprocessing/OutputPass.js";
import { RenderPass } from "three/addons/postprocessing/RenderPass.js";
import { ShaderPass } from "three/addons/postprocessing/ShaderPass.js";
import { UnrealBloomPass } from "three/addons/postprocessing/UnrealBloomPass.js";
import atlas from "./atlas.json";
import atlasUrl from "./atlas.webp";
import { buildRose, END, STEM } from "./rose.js";
import * as shaders from "./shaders.js";

const $ = id => document.getElementById(id);
const canvas = $("scene");
const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;

/**
 * The camera's path, in seconds: where it looks (height and depth), from how far, from which side and how high (degrees), and how
 * much further back it goes on a narrow screen. The curve through these never stops, so the shots flow into each other.
 */
const SHOTS = [
  //  t    y    z    far   side   up  narrow
  [0.0, 0.5, 0.0, 3.4, -205, 9, 0.2],
  [3.2, 2.5, 0.0, 5.4, -160, 5, 0.4],
  [6.4, 5.2, 0.1, 5.6, -112, 9, 0.5],
  [9.4, 5.6, 0.2, 5.2, -58, 32, 0.6],
  [12.0, 5.75, 0.4, 2.7, -14, 47, 0.1],
  [14.0, 5.7, 0.4, 2.9, 12, 40, 0.1],
  [END, 3.35, 0.0, 12.2, 22, 17, 0.72],
];

function shotAt(t) {
  let i = 0;
  while (i < SHOTS.length - 2 && t > SHOTS[i + 1][0]) i++;
  const a = SHOTS[i], b = SHOTS[i + 1], span = b[0] - a[0], x = Math.min(1, Math.max(0, (t - a[0]) / span));
  // Slope at a point: that of its neighbours, none at the two ends.
  const slope = (n, k) => (n === 0 || n === SHOTS.length - 1 ? 0 : (SHOTS[n + 1][k] - SHOTS[n - 1][k]) / (SHOTS[n + 1][0] - SHOTS[n - 1][0]));
  return a.map((_, k) => {
    const p = a[k], q = b[k], m = slope(i, k) * span, n = slope(i + 1, k) * span;
    return p + x * (m + x * (3 * (q - p) - 2 * m - n + x * (2 * (p - q) + m + n)));
  });
}

const INPUTS = "in vec3 position, normal; uniform mat4 projectionMatrix, viewMatrix; uniform vec3 cameraPosition;";

/** The stem as a tube, with its thorns, the stalks of the leaves and the knob under the flower. How each part moves: shaders.js, `stem`. */
function stemGeometry(stalks) {
  const off = [], normal = [], part = [], index = [];
  /** A grid of points joined into a surface; at(i, j) gives [point, normal]. */
  const surface = (rows, cols, where, at) => {
    const first = part.length / 3;
    for (let i = 0; i <= rows; i++) for (let j = 0; j <= cols; j++) {
      const [p, n] = at(i / rows, (j / cols) * Math.PI * 2);
      off.push(...p); normal.push(...n); part.push(...(typeof where === "function" ? where(i / rows) : where));
      if (i < rows && j < cols) { const a = first + i * (cols + 1) + j, b = a + cols + 1; index.push(a, b, a + 1, b, b + 1, a + 1); }
    }
  };
  surface(90, 12, t => [0, t, 0], (_, angle) => [[angle, 0, 0], [0, 1, 0]]);
  for (let i = 0; i < 9; i++) {
    const t = 0.1 + i * 0.092, a = i * 2.4, dx = Math.cos(a), dz = Math.sin(a), long = 0.17 - 0.006 * i;
    surface(3, 7, [1, t, 0.9 + t * 5.5], (u, b) => {
      const out = 0.05 + long * u, up = Math.cos(b) * 0.055 * (1 - u) - 0.05 * u * u, side = Math.sin(b) * 0.024 * (1 - u);
      return [[dx * out - dz * side, up, dz * out + dx * side], [dx * 0.3 - dz * Math.sin(b), Math.cos(b), dz * 0.3 + dx * Math.sin(b)]];
    });
  }
  for (const { stem, born, reach } of stalks) {
    surface(10, 7, [1, stem, born], (u, b) => {
      const [x, y, z] = reach(u), r = 0.026 - 0.01 * u, l = Math.hypot(x, z) || 1, sx = -z / l, sz = x / l;
      const n = [sx * Math.cos(b), Math.sin(b), sz * Math.cos(b)];
      return [[x + n[0] * r, y + n[1] * r, z + n[2] * r], n];
    });
  }
  surface(8, 14, [2, 1, 0], (u, b) => {
    const e = (u - 0.5) * Math.PI, n = [Math.cos(e) * Math.cos(b), Math.sin(e), Math.cos(e) * Math.sin(b)];
    return [[n[0] * 0.16, n[1] * 0.17 + 0.03, n[2] * 0.16], n];
  });
  const geometry = new BufferGeometry();
  geometry.setIndex(index);
  for (const [name, data] of [["position", off], ["aOff", off], ["normal", normal], ["aPart", part]]) {
    geometry.setAttribute(name, new BufferAttribute(new Float32Array(data), 3));
  }
  return geometry;
}

function start() {
  let renderer;
  try {
    renderer = new WebGLRenderer({ canvas, antialias: false, powerPreference: "high-performance" });
  } catch {
    canvas.hidden = $("controls").hidden = true;
    $("unsupported").hidden = false;
    return;
  }
  renderer.toneMapping = NeutralToneMapping;
  const scene = new Scene();
  const camera = new PerspectiveCamera(35, 1, 0.05, 80);
  const composer = new EffectComposer(renderer, new WebGLRenderTarget(1, 1, { type: HalfFloatType, samples: 4 }));
  const bloom = new UnrealBloomPass(new Vector2(256, 256), 0.4, 0.55, 0.3);
  composer.addPass(new RenderPass(scene, camera));
  composer.addPass(bloom);
  composer.addPass(new OutputPass());
  composer.addPass(new ShaderPass(shaders.grain));

  const rose = buildRose();
  const table = new DataTexture(rose.table, rose.texels, rose.petals, RGBAFormat, FloatType);
  table.minFilter = table.magFilter = NearestFilter;
  table.needsUpdate = true;
  const map = new TextureLoader().load(atlasUrl, () => renderer.setAnimationLoop(draw));
  Object.assign(map, { minFilter: LinearMipmapLinearFilter, magFilter: LinearFilter, wrapS: ClampToEdgeWrapping, wrapT: ClampToEdgeWrapping });
  map.anisotropy = Math.min(8, renderer.capabilities.getMaxAnisotropy());

  // The flower leans a little towards the last shot.
  const turn = new Quaternion().setFromUnitVectors(new Vector3(0, 1, 0), new Vector3(0.2, 1, 0.55).normalize());
  const uniforms = {
    uT: { value: 0 }, uTime: { value: 0 }, uSway: { value: 0 }, uPixels: { value: 1 }, uAspect: { value: 1 },
    uPetals: { value: table }, uMap: { value: map }, uAtlas: { value: new Vector2(atlas.width, atlas.height) }, uSpread: { value: atlas.spread },
    uStem: { value: STEM.map(p => new Vector3(...p)) }, uHeadTurn: { value: new Matrix3().setFromMatrix4(new Matrix4().makeRotationFromQuaternion(turn)) },
  };
  const material = ({ vertex, fragment }, more = {}) =>
    new RawShaderMaterial({ glslVersion: GLSL3, uniforms, vertexShader: INPUTS + vertex, fragmentShader: fragment, side: DoubleSide, ...more });
  const show = (object, order) => { object.frustumCulled = false; object.renderOrder = order; scene.add(object); };

  show(new Mesh(new PlaneGeometry(2, 2), material(shaders.backdrop, { depthTest: false, depthWrite: false })), 0);

  const petal = new PlaneGeometry(1, 2, 28, 22).translate(0.5, 0, 0);
  const bodies = new InstancedBufferGeometry();
  bodies.index = petal.index;
  bodies.setAttribute("position", petal.attributes.position);
  bodies.instanceCount = rose.petals;
  show(new Mesh(bodies, material(shaders.bodies)), 1);
  show(new Mesh(stemGeometry(rose.stalks), material(shaders.stem)), 1);

  const strip = new PlaneGeometry(1, 1, 8, 1).translate(0.5, 0, 0);
  const words = new InstancedBufferGeometry();
  words.index = strip.index;
  words.setAttribute("position", strip.attributes.position);
  for (const [name, key, n] of [["aPlace", "place", 4], ["aMore", "more", 4], ["aBox", "box", 4], ["aFrom", "from", 3]]) {
    words.setAttribute(name, new InstancedBufferAttribute(rose[key], n));
  }
  words.instanceCount = rose.count;
  const ink = { transparent: true, depthWrite: false, blending: CustomBlending, blendEquation: AddEquation, blendSrc: OneFactor, blendDst: OneMinusSrcAlphaFactor };
  show(new Mesh(words, material(shaders.words, ink)), 2);

  const air = new BufferGeometry(), spots = 260;
  air.setAttribute("position", new BufferAttribute(Float32Array.from({ length: spots * 3 }, (_, i) => (i % 3 === 1 ? Math.random() * 9 : (Math.random() - 0.5) * 14)), 3));
  air.setAttribute("aSeed", new BufferAttribute(Float32Array.from({ length: spots }, Math.random), 1));
  show(new Points(air, material(shaders.embers, { ...ink, blending: AdditiveBlending })), 3);

  // ---- camera ----
  const controls = new OrbitControls(camera, canvas);
  Object.assign(controls, { enableDamping: true, dampingFactor: 0.05, enablePan: false, minDistance: 1.9, maxDistance: 24, maxPolarAngle: Math.PI / 2 - 0.03, autoRotateSpeed: 0.45, rotateSpeed: 0.7 });
  let clock = calm ? END : 0, paused = false, filming = true;
  const film = () => {
    const [, y, z, far, side, up, narrow] = shotAt(clock);
    const back = far * (1 + narrow * (1 / Math.min(1, camera.aspect * 1.05) - 1)), a = (side * Math.PI) / 180, e = (up * Math.PI) / 180;
    controls.target.set(0, y, z);
    camera.position.set(Math.sin(a) * Math.cos(e) * back, y + Math.sin(e) * back, z + Math.cos(a) * Math.cos(e) * back);
    camera.lookAt(controls.target);
  };
  // Taking hold of the rose at any moment hands the camera over; it goes on growing.
  controls.addEventListener("start", () => { filming = false; });

  const setPaused = value => {
    paused = value;
    document.body.classList.toggle("paused", paused);
    $("pause").setAttribute("aria-label", paused ? "Play" : "Pause");
  };
  const replay = () => { clock = 0; filming = true; setPaused(false); };
  $("pause").onclick = () => setPaused(!paused);
  $("replay").onclick = replay;
  addEventListener("keydown", e => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "r" || e.key === "R") replay();
    if (e.key === " " && e.target === document.body) { e.preventDefault(); setPaused(!paused); }
  });

  let sharp = Math.min(devicePixelRatio, 2);
  const resize = () => {
    const w = innerWidth, h = innerHeight;
    renderer.setPixelRatio(sharp);
    renderer.setSize(w, h, false);
    composer.setPixelRatio(sharp);
    composer.setSize(w, h);
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    uniforms.uAspect.value = w / h;
    uniforms.uPixels.value = (h * sharp) / (2 * Math.tan((camera.fov * Math.PI) / 360));
  };
  addEventListener("resize", resize);
  resize();

  let last = 0, slow = 0, frames = 0;
  const draw = now => {
    const passed = (now - last) / 1000, step = Math.min(passed, 0.05);
    last = now;
    if (!paused) {
      clock = Math.min(END, clock + step);
      uniforms.uTime.value += calm ? 0 : step;
    }
    uniforms.uT.value = clock;
    uniforms.uSway.value = Math.min(1, Math.max(0, (clock - 5) / 6));
    if (filming) film();
    if (filming && clock >= END) filming = false;
    controls.autoRotate = !filming && !calm && !paused && clock >= END;
    if (!filming) controls.update(step);
    document.body.classList.toggle("open", clock > END - 1.5);
    // Close by, letters are large and would drown in their own glow.
    bloom.strength = 0.05 + 0.5 * Math.min(1, camera.position.distanceTo(controls.target) / 11);
    composer.render();
    // On a device that can't keep up, draw fewer pixels.
    if (passed < 0.5) { slow += passed; frames++; }
    if (frames === 50) {
      if (slow / frames > 0.027 && sharp > 0.8) { sharp = Math.max(0.75, sharp * 0.78); resize(); }
      slow = frames = 0;
    }
  };
  if (import.meta.env.DEV) window.rose = { at(t) { renderer.setAnimationLoop(null); clock = t; paused = true; filming = true; film(); uniforms.uTime.value = t; draw(last); draw(last); }, count: rose.count, controls, camera, draw: () => draw(last) };
}

start();
