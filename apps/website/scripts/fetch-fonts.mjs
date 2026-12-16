// Downloads Satoshi, the theme's font, into public/fonts for a build (the Dockerfile runs it). Its licence lets a site host it but not
// a public repository hold it, so it is never committed. A build without it would show another font, so a failure stops the build.
import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

const folder = fileURLToPath(new URL("../public/fonts/", import.meta.url));
const files = { normal: "Satoshi-Variable.woff2", italic: "Satoshi-VariableItalic.woff2" };
if (Object.values(files).every(name => existsSync(folder + name))) process.exit(0);

const get = async url => {
  const response = await fetch(url, { signal: AbortSignal.timeout(30_000) });
  if (!response.ok) throw new Error(`${url} answered ${response.status}`);
  return response;
};
const css = await (await get("https://api.fontshare.com/v2/css?f[]=satoshi@1,2&display=swap")).text();
mkdirSync(folder, { recursive: true });
for (const [style, name] of Object.entries(files)) {
  const face = css.split("@font-face").find(part => new RegExp(`font-style:\\s*${style}`).test(part));
  const url = /\/\/cdn\.fontshare\.com\/[\w/]+\.woff2/.exec(face || "")?.[0];
  if (!url) throw new Error(`Fontshare's answer has no ${style} Satoshi.`);
  const font = Buffer.from(await (await get("https:" + url)).arrayBuffer());
  if (font.subarray(0, 4).toString("latin1") !== "wOF2") throw new Error(`${name} is not a font file.`);
  writeFileSync(folder + name, font);
  console.log(`${name}: ${font.length} bytes`);
}
