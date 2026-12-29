// What a file really is, looked at before it is sent. The server looks again and has the last word (filecontent.go in services/crm-core,
// upload_api.py in services/importing-lists); this tells the person at once instead of after a long upload.

type Chosen = Blob & { name: string };

export const MAX_LEAD_FILE = 25 * 1024 * 1024;
const MAX_XLS = 200 * 1024 * 1024;
const OLE = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1", ZIP = "PK\x03\x04";

/** A lead's files by the ending of their name: the type sent, and how such a file begins. */
const LEAD_FILES: Record<string, { type: string; begins: (top: string) => boolean }> = (() => {
  const starts = (...marks: string[]) => (top: string) => marks.some(mark => top.startsWith(mark));
  const jpeg = { type: "image/jpeg", begins: starts("\xff\xd8\xff") }, heic = { type: "image/heic", begins: (top: string) => top.slice(4, 8) === "ftyp" };
  return {
    pdf: { type: "application/pdf", begins: starts("%PDF-") },
    png: { type: "image/png", begins: starts("\x89PNG\r\n\x1a\n") },
    jpg: jpeg, jpeg, jfif: jpeg, heic, heif: heic,
    webp: { type: "image/webp", begins: (top: string) => top.startsWith("RIFF") && top.slice(8, 12) === "WEBP" },
    gif: { type: "image/gif", begins: starts("GIF87a", "GIF89a") },
    doc: { type: "application/msword", begins: starts(OLE) },
    docx: { type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", begins: starts(ZIP) },
    xls: { type: "application/vnd.ms-excel", begins: starts(OLE) },
    xlsx: { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", begins: starts(ZIP) },
  };
})();

/** What the file picker offers for a lead's documents. */
export const LEAD_FILE_ENDINGS = Object.keys(LEAD_FILES).map(ending => "." + ending).join(",");

const ending = (name: string) => name.split(".").pop()?.toLowerCase() || "";
const letters = (bytes: ArrayBuffer) => Array.from(new Uint8Array(bytes), byte => String.fromCharCode(byte)).join("");

/** The type a lead's file is sent as: by its name, since a browser goes by the name too, or leaves it empty. */
export const leadFileType = (name: string) => LEAD_FILES[ending(name)]?.type || "application/octet-stream";

/** Why a file cannot be added to a lead, or "" when it can be sent. */
export async function leadFileProblem(file: Chosen): Promise<string> {
  const kind = LEAD_FILES[ending(file.name)];
  if (!kind) return `${file.name}: add a PDF, a Word or Excel document, or a photo.`;
  if (!file.size) return `${file.name} is empty.`;
  if (file.size > MAX_LEAD_FILE) return `${file.name} is over 25 MB.`;
  if (!kind.begins(letters(await file.slice(0, 16).arrayBuffer()))) return `${file.name} is not the kind of file its name says.`;
  return "";
}

/** What the picker offers for a profile picture. Never SVG: that is a page that can carry a script, not a photo. */
export const PICTURES = "image/png,image/jpeg,image/webp,image/gif";
const MAX_PICTURE = 20 * 1024 * 1024;

/** Why a file cannot be a profile picture, or "" when it can. The website has the same rule (avatar-image.ts in apps/website). */
export async function pictureProblem(file: Blob): Promise<string> {
  if (file.size > MAX_PICTURE) return "That picture is over 20 MB. Choose a smaller one.";
  const top = letters(await file.slice(0, 16).arrayBuffer());
  return ["png", "jpg", "webp", "gif"].some(kind => LEAD_FILES[kind].begins(top)) ? "" : "Choose a PNG, JPEG, WebP or GIF picture.";
}

// How files that are no text begin: archives, documents and programs.
const NOT_TEXT = [ZIP, OLE, "MZ", "\x7fELF", "\xcf\xfa\xed\xfe", "\xca\xfe\xba\xbe", "%PDF-", "Rar!", "7z\xbc\xaf", "\x1f\x8b"];
/** The picker's endings for a check's own files: the do-not-call registry and the number blocks. */
export const REGISTRY_ENDINGS = ".txt,.csv,.zip,.xml,.dat", BLOCK_ENDINGS = ".txt,.csv,.zip,.tsv,.dat";
const MAX_REGISTRY_FILES = 10, MAX_REGISTRY = 1024 ** 3; // as the skip tracing service keeps them

/** Why these files cannot go with a check, or "" when they can: text, or a zip of text. */
export async function registryProblem(files: Chosen[], endings: string): Promise<string> {
  if (files.length > MAX_REGISTRY_FILES) return `Choose up to ${MAX_REGISTRY_FILES} files.`;
  if (files.reduce((sum, file) => sum + file.size, 0) > MAX_REGISTRY) return "Those files are over 1 GB together. Bring fewer.";
  for (const file of files) {
    const kind = ending(file.name);
    if (!endings.split(",").includes("." + kind)) return `${file.name}: choose a ${endings.replaceAll(",", ", ")} file.`;
    if (!file.size) return `${file.name} is empty.`;
    const top = letters(await file.slice(0, 8192).arrayBuffer());
    if (kind === "zip" ? !top.startsWith(ZIP) : NOT_TEXT.some(mark => top.startsWith(mark))) return `${file.name} is not the kind of file its name says.`;
  }
  return "";
}

/** Why a file is not a list that can be read, or "" when it can be sent. */
export async function listProblem(file: Chosen): Promise<string> {
  const kind = ending(file.name);
  if (!["csv", "txt", "xlsx", "xls"].includes(kind)) return "Lists can be CSV, TXT, XLSX or XLS files.";
  if (!file.size) return "That file is empty.";
  if (kind === "xls" && file.size > MAX_XLS) return "An .xls file this big can't be read. Save it as .xlsx or CSV and send it again.";
  const top = letters(await file.slice(0, 8192).arrayBuffer());
  const excel = kind === "xlsx" ? top.startsWith(ZIP) : kind === "xls" ? top.startsWith(OLE) || (top[0] === "\t" && "\0\x02\x04\b".includes(top[1])) : null;
  if (excel === false) return `That file ends in .${kind} but is not an Excel file. Open it in Excel, save it as .xlsx or CSV and send it again.`;
  const text = /^(?:\xff\xfe|\xfe\xff)/.test(top) || !top.includes("\0");
  if (excel === null && (!text || NOT_TEXT.some(mark => top.startsWith(mark)))) {
    return "That file is not a text list, whatever its name says. Export the list as CSV or Excel and send it again.";
  }
  return "";
}
