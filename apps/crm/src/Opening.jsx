// The app's frame in grey, from the first moment until the workspace is there. It is written once, in index.html, which shows it before any
// code has come; this is the same one again for the wait that follows (the session's check, and the workspace's first load).
const frame = typeof document === "undefined" ? "" : document.getElementById("root")?.querySelector(".opening")?.outerHTML || "";

export const Opening = () => <div style={{ display: "contents" }} dangerouslySetInnerHTML={{ __html: frame }} />;
