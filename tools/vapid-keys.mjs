// Makes a browser push (VAPID) key pair for the notification service: node tools/vapid-keys.mjs
// Paste the two lines into the notifications application's environment in Coolify. Make it once: a new pair drops every browser
// subscription, and people have to allow notifications again.
import { generateKeyPairSync } from "node:crypto";

const { privateKey } = generateKeyPairSync("ec", { namedCurve: "prime256v1" });
const jwk = privateKey.export({ format: "jwk" });
const bytes = (s) => Buffer.from(s, "base64url");
const point = Buffer.concat([Buffer.from([4]), bytes(jwk.x), bytes(jwk.y)]);
console.log(`VAPID_PUBLIC_KEY=${point.toString("base64url")}`);
console.log(`VAPID_PRIVATE_KEY=${jwk.d}`);
