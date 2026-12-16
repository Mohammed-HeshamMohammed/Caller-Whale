// A2UI 1.0 (https://a2ui.org/specification/v1.0-a2ui/) without the drawing: reading the assistant's messages into surfaces, the values
// they are bound to, and the action a pressed button sends back. Google's React package draws 0.9 and nothing newer, and this page
// needs its own components in its own style, so they are drawn here (A2ui.tsx). Messages come from a server and from what this tab
// remembered, so anything unknown is left out, never run. What can be drawn is written down in public/a2ui/v1/catalog.json.

export const VERSION = "1.0";
export const CATALOG = "https://callerwhale.com/a2ui/v1/catalog.json";
export const capabilities = { [VERSION]: { supportedCatalogIds: [CATALOG] } };

export const COMPONENTS = [
  "Text", "Column", "Row", "Grid", "Card", "Tabs", "Divider", "Button", "ChoicePicker", "TextField",
  "PlanCard", "PlanTable", "PriceList", "FeatureList", "HelpResults", "StatusList", "AccountCard", "DashboardMenu", "WorkspaceCard", "ActivityTable",
];
/** Deeper than any surface needs to be. It also ends a surface whose parts contain each other. */
export const MAX_DEPTH = 10;
const MAX_COMPONENTS = 80;

/** How much room the chat gives an answer: measured, so a phone, a small chat and a full-screen one each get what fits. */
export type Room = "small" | "medium" | "large";
const ROOMS: Room[] = ["small", "medium", "large"];
export const roomFor = (width: number): Room => (width >= 900 ? "large" : width >= 520 ? "medium" : "small");

type Values = Record<string, unknown>;
export type Component = Values & { id: string; component: string };
export interface Surface { id: string; components: Record<string, Component>; data: Values }
export interface Action { name: string; surfaceId: string; sourceComponentId: string; timestamp: string; context: Values; userMessage?: string }

const isObject = (value: unknown): value is Values => typeof value === "object" && value !== null && !Array.isArray(value);
const UNSAFE = new Set(["__proto__", "constructor", "prototype"]);
const steps = (path: string) => path.split("/").slice(1).map(step => step.replace(/~1/g, "/").replace(/~0/g, "~"));

/** The value at a JSON Pointer such as "/pay/0"; undefined when there is none. */
export function valueAt(data: unknown, path: string): unknown {
  if (path === "" || path === "/") return data;
  return steps(path).reduce<unknown>((at, step) => (typeof at === "object" && at !== null && Object.hasOwn(at, step) ? (at as Values)[step] : undefined), data);
}

/** The data with one value changed, leaving the old data as it was. A path that could reach an object's inner workings changes nothing. */
export function withValue(data: Values, path: string, value: unknown): Values {
  const way = steps(path);
  if (!way.length || way[0] === "") return isObject(value) ? value : data;
  if (way.some(step => UNSAFE.has(step))) return data;
  const set = (at: unknown, [step, ...rest]: string[]): unknown => {
    const copy: Values | unknown[] = Array.isArray(at) ? [...at] : isObject(at) ? { ...at } : {};
    (copy as Values)[step] = rest.length ? set((copy as Values)[step], rest) : value;
    return copy;
  };
  return set(data, way) as Values;
}

const listed = (from: unknown): Record<string, Component> =>
  Object.fromEntries((Array.isArray(from) ? from : [])
    .filter((c): c is Component => isObject(c) && typeof c.id === "string" && !UNSAFE.has(c.id) && COMPONENTS.includes(c.component as string) && (c["@catalogId"] ?? CATALOG) === CATALOG)
    .slice(0, MAX_COMPONENTS).map(c => [c.id, c]));

/** The surfaces one answer's messages leave on the screen, in the order they were made. */
export function surfacesFrom(messages: unknown): Surface[] {
  const surfaces = new Map<string, Surface>();
  for (const message of Array.isArray(messages) ? messages : []) {
    if (!isObject(message) || message.version !== VERSION) continue;
    const { createSurface: create, updateComponents: update, updateDataModel: model, deleteSurface: remove } = message;
    if (isObject(create) && typeof create.surfaceId === "string" && create.catalogId === CATALOG && !surfaces.has(create.surfaceId)) {
      surfaces.set(create.surfaceId, { id: create.surfaceId, components: listed(create.components), data: isObject(create.dataModel) ? create.dataModel : {} });
    } else if (isObject(update)) {
      const surface = surfaces.get(String(update.surfaceId));
      if (surface) surface.components = { ...surface.components, ...listed(update.components) };
    } else if (isObject(model)) {
      const surface = surfaces.get(String(model.surfaceId));
      if (surface) surface.data = withValue(surface.data, typeof model.path === "string" ? model.path : "/", model.value);
    } else if (isObject(remove)) surfaces.delete(String(remove.surfaceId));
  }
  return [...surfaces.values()].filter(surface => surface.components.root);
}

const filled = (value: unknown) => value !== undefined && value !== null && value !== "" && !(Array.isArray(value) && !value.length);

/** A property as the surface means it: a plain value, one bound to the data ({"@path": …}), or the result of a check ({"@call": …}). */
export function resolve(value: unknown, data: Values): unknown {
  if (!isObject(value)) return value;
  if (typeof value["@path"] === "string") return valueAt(data, value["@path"]);
  if (value["@call"] === "required") return filled(resolve(isObject(value.args) ? value.args.value : undefined, data));
  return undefined;
}

export function textOf(value: unknown, data: Values): string {
  const found = resolve(value, data);
  return typeof found === "string" || typeof found === "number" || typeof found === "boolean" ? String(found) : "";
}

/** The path an input writes to, or null when it is not bound to the data. */
export const boundTo = (value: unknown) => (isObject(value) && typeof value["@path"] === "string" ? value["@path"] : null);

/** What the first failing check says, or null when all pass. A check this page does not know fails. */
export function failing(component: Component, data: Values): string | null {
  for (const check of Array.isArray(component["@checks"]) ? component["@checks"] : []) {
    if (!isObject(check) || resolve(check.condition, data) !== true) return isObject(check) && typeof check.message === "string" ? check.message : "Fill in the rest first.";
  }
  return null;
}

/** False when a component is for a bigger chat than this one (showFrom), or only for smaller ones (showUntil). */
export function fits(component: Component, room: Room): boolean {
  const at = ROOMS.indexOf(room), from = ROOMS.indexOf(component.showFrom as Room), until = ROOMS.indexOf(component.showUntil as Room);
  return (from < 0 || at >= from) && (until < 0 || at <= until);
}

const resolveAll = (from: unknown, data: Values): Values => (isObject(from) ? Object.fromEntries(Object.entries(from).map(([key, value]) => [key, resolve(value, data)])) : {});

export type Pressed = { kind: "event"; action: Action } | { kind: "function"; name: string; args: Record<string, string> } | null;

/** What pressing a button does: an action for the assistant, or a function this page knows. Null for anything else. */
export function press(button: Component, surface: Surface, data: Values, now = new Date()): Pressed {
  if (failing(button, data) !== null || !isObject(button.action)) return null;
  const { event, functionCall } = button.action;
  if (isObject(event) && typeof event.name === "string") {
    const said = textOf(event.userMessage, data);
    return { kind: "event", action: { name: event.name, surfaceId: surface.id, sourceComponentId: button.id, timestamp: now.toISOString(), context: resolveAll(event.context, data), ...(said ? { userMessage: said } : {}) } };
  }
  if (isObject(functionCall) && typeof functionCall["@call"] === "string") {
    const args = isObject(functionCall.args) ? functionCall.args : {};
    return { kind: "function", name: functionCall["@call"], args: Object.fromEntries(Object.entries(args).map(([key, value]) => [key, textOf(value, data)])) };
  }
  return null;
}
