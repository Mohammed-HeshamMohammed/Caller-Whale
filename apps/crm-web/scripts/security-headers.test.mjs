import test from "node:test";
import assert from "node:assert/strict";
import { securityHeaders } from "./security-headers.mjs";

test("CRM CSP permits its gateway WebSocket without permitting inline scripts", () => {
  const headers = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com");
  assert.match(headers, /connect-src[^;]*https:\/\/gate\.callerwhale\.com wss:\/\/gate\.callerwhale\.com/);
  assert.match(headers, /script-src 'self'[^;]*;/);
  assert.doesNotMatch(headers, /script-src[^;]*'unsafe-inline'/);
  assert.doesNotMatch(headers, /rtc\.telnyx\.com/);
});

test("with calling set up, the phone service and the carrier's browser phone may be reached, and recordings played", () => {
  const headers = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { phoneUrl: "https://phone.callerwhale.com" });
  assert.match(headers, /connect-src[^;]*https:\/\/phone\.callerwhale\.com wss:\/\/rtc\.telnyx\.com/);
  assert.match(headers, /media-src 'self' blob: data: https:/);
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { phoneUrl: "http://phone.callerwhale.com" }), /https/);
});

test("CRM CSP lets the app call the dialer when one is configured, and only then", () => {
  const withDialer = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { dialerUrl: "https://dialer.callerwhale.com" });
  assert.match(withDialer, /connect-src[^;]* https:\/\/dialer\.callerwhale\.com/);
  const without = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com");
  assert.doesNotMatch(without, /dialer\.callerwhale\.com/);
});

test("CRM CSP refuses a dialer address with a path", () => {
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { dialerUrl: "https://dialer.callerwhale.com/api" }), /VITE_CALLERWHALE_DIALER_URL/);
});

test("CRM CSP allows Telnyx's signalling server only in a build with real calls", () => {
  const real = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { realCalls: true });
  assert.match(real, /connect-src[^;]* wss:\/\/rtc\.telnyx\.com/);
  assert.doesNotMatch(securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com"), /telnyx/);
});

test("CRM CSP lets the page reach the speech engine to try captions only when it is configured", () => {
  const headers = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { captionsUrl: "wss://captions.callerwhale.com/media" });
  assert.match(headers, /connect-src[^;]* wss:\/\/captions\.callerwhale\.com[ ;]/);
  assert.doesNotMatch(securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com"), /captions\.callerwhale/);
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { captionsUrl: "https://captions.callerwhale.com" }), /VITE_CALLERWHALE_CAPTIONS_URL/);
});

test("CRM CSP lets the app reach team chat and its live socket when they are configured, and only then", () => {
  const headers = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { messagingUrl: "https://chat.callerwhale.com", liveUrl: "wss://live.callerwhale.com/connection/websocket" });
  assert.match(headers, /connect-src[^;]* https:\/\/chat\.callerwhale\.com/);
  assert.match(headers, /connect-src[^;]* wss:\/\/live\.callerwhale\.com[ ;]/);
  const without = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com");
  assert.doesNotMatch(without, /chat\.callerwhale|live\.callerwhale/);
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { liveUrl: "https://live.callerwhale.com" }), /VITE_CALLERWHALE_LIVE_URL/);
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", { messagingUrl: "https://chat.callerwhale.com/api" }), /VITE_CALLERWHALE_MESSAGING_URL/);
});
