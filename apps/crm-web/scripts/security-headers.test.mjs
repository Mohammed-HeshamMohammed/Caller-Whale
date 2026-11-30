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
  const headers = securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", "https://phone.callerwhale.com");
  assert.match(headers, /connect-src[^;]*https:\/\/phone\.callerwhale\.com wss:\/\/rtc\.telnyx\.com/);
  assert.match(headers, /media-src 'self' blob: data: https:/);
  assert.throws(() => securityHeaders("https://auth.callerwhale.com", "https://gate.callerwhale.com", "http://phone.callerwhale.com"), /https/);
});
