import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import { csvText } from "../src/csv.ts";
import { LEAD_FILE_ENDINGS, MAX_LEAD_FILE, leadFileProblem, leadFileType, listProblem, pictureProblem, registryProblem, REGISTRY_ENDINGS } from "../src/fileCheck.ts";

const file = (name, ...content) => Object.assign(new Blob(content), { name });
const bytes = (...list) => new Uint8Array(list);
const zip = bytes(0x50, 0x4b, 3, 4, 20, 0), ole = bytes(0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1), program = bytes(0x4d, 0x5a, 0x90, 0);

test("a cell that a spreadsheet would run is kept as text, and numbers stay as they are", () => {
  assert.equal(csvText([["=HYPERLINK(\"x\")", "+cmd|' /C calc'!A0", "-2+3+cmd", "@SUM(1)", "  =1+1", "\t=1", "\r=1"]]),
    `"'=HYPERLINK(""x"")","'+cmd|' /C calc'!A0","'-2+3+cmd","'@SUM(1)","'  =1+1","'\t=1","'\r=1"`);
  assert.equal(csvText([["Pat O'Neil", "+1 (813) 555-0100", -5, 0, null, undefined, "a,b", "x\ny"], ["أحمد"]]),
    `"Pat O'Neil","+1 (813) 555-0100","-5","0","","","a,b","x\ny"\r\n"أحمد"`);
});

test("every spreadsheet file the app makes goes through the one safe way", () => {
  const src = new URL("../src/", import.meta.url);
  const makers = readdirSync(src, { recursive: true }).filter(name => /\.(jsx?|tsx?)$/.test(name) && /type: "text\/csv/.test(readFileSync(new URL(name.replaceAll("\\", "/"), src), "utf8")));
  assert.deepEqual(makers, ["ui.jsx"]);
});

test("a lead's file is a document or a photo that is what its name says", async () => {
  for (const good of [file("Contract.PDF", "%PDF-1.7"), file("photo.jpeg", bytes(0xff, 0xd8, 0xff, 0xe0)), file("IMG.heic", bytes(0, 0, 0, 24), "ftypheic"), file("offer.docx", zip), file("old.xls", ole)]) {
    assert.equal(await leadFileProblem(good), "", good.name);
  }
  for (const bad of [file("run.exe", program), file("page.html", "<script>"), file("photo.svg", "<svg>"), file("invoice.pdf", program), file("macro.xlsm", zip), file("noending", "%PDF-"),
    file("empty.pdf"), file("notes.txt", "hello"), file("photo.png", "<script>"), Object.defineProperty(file("big.pdf", "%PDF-"), "size", { value: MAX_LEAD_FILE + 1 })]) {
    assert.notEqual(await leadFileProblem(bad), "", bad.name);
  }
  assert.equal(leadFileType("IMG.HEIC"), "image/heic");
  assert.equal(leadFileType("a.exe"), "application/octet-stream");
  assert.ok(LEAD_FILE_ENDINGS.includes(".docx") && !LEAD_FILE_ENDINGS.includes(".csv"));
});

test("a list is a list, whatever its name says", async () => {
  for (const good of [file("a.csv", "name,phone\n"), file("a.csv", "\ufeffاسم,هاتف"), file("a.txt", bytes(0xff, 0xfe, 0x61, 0)), file("a.XLSX", zip), file("a.xls", ole), file("a.xls", bytes(9, 8, 16, 0))]) {
    assert.equal(await listProblem(good), "", good.name);
  }
  for (const bad of [file("a.csv", program), file("a.csv", zip), file("a.txt", "%PDF-1"), file("a.csv", bytes(0x61, 0, 1)), file("a.xlsx", program), file("a.xlsx", "<html>"), file("a.xls", "<table>"),
    file("a.exe", "name,phone"), file("a.csv"), Object.defineProperty(file("a.xls", ole), "size", { value: 300 * 1024 * 1024 })]) {
    assert.notEqual(await listProblem(bad), "", bad.name);
  }
});

test("a profile picture is a photo, never a page that can carry a script", async () => {
  for (const good of [file("a.png", bytes(0x89, 0x50, 0x4e, 0x47, 13, 10, 26, 10)), file("a.jpg", bytes(0xff, 0xd8, 0xff, 0xe0)), file("a.webp", "RIFF", bytes(1, 2, 3, 4), "WEBP"), file("a.gif", "GIF89a")]) {
    assert.equal(await pictureProblem(good), "", good.name);
  }
  for (const bad of [file("a.svg", "<svg onload=alert(1)>"), file("a.png", "<script>"), file("a.png", program), file("a.png"), Object.defineProperty(file("a.gif", "GIF89a"), "size", { value: 21 * 1024 * 1024 })]) {
    assert.notEqual(await pictureProblem(bad), "", bad.name);
  }
});

test("a check's own files are text, or a zip of it", async () => {
  assert.equal(await registryProblem([], REGISTRY_ENDINGS), "");
  assert.equal(await registryProblem([file("813.txt", "813,5550100\n"), file("all.ZIP", zip), file("813.xml", "<?xml")], REGISTRY_ENDINGS), "");
  for (const bad of [[file("813.txt", program)], [file("813.zip", "813,5550100")], [file("run.exe", program)], [file("813.csv")], Array(11).fill(file("813.txt", "1"))]) {
    assert.notEqual(await registryProblem(bad, REGISTRY_ENDINGS), "", bad[0].name);
  }
});

test("the same files are offered here as the skip tracing service takes", () => {
  const server = readFileSync(new URL("../../../services/skip-tracing/server.py", import.meta.url), "utf8");
  assert.ok(server.includes(`"dnc_registry": (${REGISTRY_ENDINGS.split(",").map(end => `"${end}"`).join(", ")})`));
});
