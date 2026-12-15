// Writes the response headers the CRM web app is served with, as an nginx snippet, when the image is built. The content
// security policy names the other addresses the app may talk to (the auth service and the gateway), so they come from the
// same build settings the app is built with, and the build stops when one is missing or is not a safe address.
//
//   node security-headers.mjs <output file>      reads VITE_CALLERWHALE_AUTH_URL and VITE_CALLERWHALE_API_URL, and when set
//                                                 VITE_CALLERWHALE_PHONE_URL, VITE_CALLERWHALE_DIALER_URL,
//                                                 VITE_CALLERWHALE_MESSAGING_URL, VITE_CALLERWHALE_LIVE_URL,
//                                                 VITE_CALLERWHALE_CAPTIONS_URL and VITE_CALLERWHALE_REAL_CALL_NUMBERS
import { writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

/** The origin (scheme and host) of a service address, or an error saying what is wrong with it. */
export function originOf(value, setting, socket = false) {
  let url;
  try { url = new URL(String(value || "")); } catch { throw new Error(`Set ${setting} to a service origin, like https://auth.example.com`); }
  const local = url.hostname === "localhost" || url.hostname === "127.0.0.1";
  const [secure, plain] = socket ? ["wss:", "ws:"] : ["https:", "http:"];
  if (url.protocol !== secure && !(local && url.protocol === plain)) throw new Error(`${setting} must be an ${secure.slice(0, -1)} address`);
  if ((url.pathname !== "/" && url.pathname !== "") || url.search || url.hash || url.username || url.password) {
    throw new Error(`${setting} must be only the address, with no path, query or login`);
  }
  return url.origin;
}

/** The headers, one `add_header` per line. Included again in every nginx location that sets a header of its own. */
export function securityHeaders(authUrl, apiUrl, { phoneUrl = "", dialerUrl = "", messagingUrl = "", liveUrl = "", captionsUrl = "", realCalls = false } = {}) {
  const auth = originOf(authUrl, "VITE_CALLERWHALE_AUTH_URL");
  const api = originOf(apiUrl, "VITE_CALLERWHALE_API_URL");
  const reach = [];
  // The phone service, and the carrier's browser phone (Telnyx WebRTC), only when calling is set up.
  if (phoneUrl) reach.push(originOf(phoneUrl, "VITE_CALLERWHALE_PHONE_URL"), "wss://rtc.telnyx.com", "https://rtc.telnyx.com");
  // The dialer service, when this build calls through it (VITE_CALLERWHALE_DIALER_URL).
  if (dialerUrl) reach.push(originOf(dialerUrl, "VITE_CALLERWHALE_DIALER_URL"));
  // Team chat (VITE_CALLERWHALE_MESSAGING_URL), and the live server's socket that tells the app a message came
  // (VITE_CALLERWHALE_LIVE_URL, a wss address; only its origin is named). Without the second, chat still works and is read again
  // when the person acts.
  if (messagingUrl) reach.push(originOf(messagingUrl, "VITE_CALLERWHALE_MESSAGING_URL"));
  if (liveUrl) reach.push(originOf(new URL(String(liveUrl)).origin, "VITE_CALLERWHALE_LIVE_URL", true));
  // Our speech engine (VITE_CALLERWHALE_CAPTIONS_URL, its wss address), which the page streams to when someone tries captions
  // without a call (Settings, Live captions). Without it, trying captions is blocked by this policy; calls' captions still work.
  if (captionsUrl) reach.push(originOf(new URL(String(captionsUrl)).origin, "VITE_CALLERWHALE_CAPTIONS_URL", true));
  // Option B's real calls talk to Telnyx's signalling server (VITE_CALLERWHALE_REAL_CALL_NUMBERS set).
  if (realCalls) reach.push("wss://rtc.telnyx.com");
  const others = [...new Set(reach)].map(origin => " " + origin).join("");
  const events = new URL(api);
  events.protocol = events.protocol === "https:" ? "wss:" : "ws:";
  const policy = [
    "default-src 'none'",
    // The human check, when the auth service turns it on, loads Google's script and frame. Cloudflare injects its analytics beacon at the edge.
    "script-src 'self' https://www.google.com/recaptcha/ https://www.gstatic.com/recaptcha/ https://static.cloudflareinsights.com",
    // The screens set styles on elements (style attributes); the human check adds one <style> that hides Google's badge.
    "style-src 'self' 'unsafe-inline'",
    // Map tiles, people's profile pictures and GIFs come from other hosts.
    "img-src 'self' data: blob: https:",
    "font-src 'self' data:",
    // Call recordings play from the carrier's storage.
    "media-src 'self' blob: data: https:",
    `connect-src 'self' ${auth} ${api} ${events.origin}${others} https://www.google.com/recaptcha/ https://api.giphy.com https://cloudflareinsights.com`,
    "frame-src https://www.google.com/recaptcha/ https://recaptcha.google.com/recaptcha/",
    "worker-src 'self' blob:",
    "form-action 'self'",
    "base-uri 'none'",
    "object-src 'none'",
    "frame-ancestors 'none'",
  ].join("; ");
  return [
    `add_header Content-Security-Policy "${policy}" always;`,
    'add_header Strict-Transport-Security "max-age=31536000" always;',
    'add_header X-Content-Type-Options "nosniff" always;',
    'add_header X-Frame-Options "DENY" always;',
    'add_header X-Robots-Tag "noindex, nofollow" always;',
    'add_header Referrer-Policy "strict-origin-when-cross-origin" always;',
    // Calls and live captions use the microphone; nothing else on the page may.
    'add_header Permissions-Policy "camera=(), microphone=(self), geolocation=(), payment=()" always;',
    "",
  ].join("\n");
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [file] = process.argv.slice(2);
  if (!file) throw new Error("Usage: node security-headers.mjs <output file>");
  writeFileSync(file, securityHeaders(process.env.VITE_CALLERWHALE_AUTH_URL, process.env.VITE_CALLERWHALE_API_URL, {
    phoneUrl: process.env.VITE_CALLERWHALE_PHONE_URL,
    dialerUrl: process.env.VITE_CALLERWHALE_DIALER_URL,
    messagingUrl: process.env.VITE_CALLERWHALE_MESSAGING_URL,
    liveUrl: process.env.VITE_CALLERWHALE_LIVE_URL,
    captionsUrl: process.env.VITE_CALLERWHALE_CAPTIONS_URL,
    realCalls: Boolean(process.env.VITE_CALLERWHALE_REAL_CALL_NUMBERS),
  }));
}
