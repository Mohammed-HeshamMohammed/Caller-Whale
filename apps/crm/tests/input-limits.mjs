import { readFileSync, readdirSync } from "node:fs";

/** The inputs a person can type into under a folder that have no limit of their own, as "file:line". */
export function inputsWithoutALimit(folder) {
  const missing = [];
  for (const name of readdirSync(folder, { recursive: true }).filter(name => /\.[jt]sx$/.test(name))) {
    const source = readFileSync(new URL(name.replaceAll("\\", "/"), folder), "utf8");
    for (const { index } of source.matchAll(/<(?:input|textarea)\b/g)) {
      let end = index, depth = 0, quote = "";
      for (; end < source.length; end++) {
        const c = source[end];
        if (quote) { if (c === quote) quote = ""; }
        else if ("\"'`".includes(c)) quote = c;
        else if (c === "{") depth++;
        else if (c === "}") depth--;
        else if (c === ">" && !depth) break;
      }
      const tag = source.slice(index, end);
      if (!/maxLength|\bmax=|readOnly|\.slice\(0, |type=(?:"(?:checkbox|radio|file|date|datetime-local|time|hidden|color|range|button|submit)"|\{[^}]*"checkbox")/.test(tag)) missing.push(`${name.replaceAll("\\", "/")}:${source.slice(0, index).split("\n").length}`);
    }
  }
  return missing;
}
