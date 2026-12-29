import assert from "node:assert/strict";
import test from "node:test";
import { PHONE_PATTERN } from "@callerwhale/phone-numbers";
import { inputsWithoutALimit } from "../../website/tests/input-limits.mjs"; // there: the website runs its tests while its image is built, without this folder

test("everything a person can type has a limit", () => {
  assert.deepEqual(inputsWithoutALimit(new URL("../src/", import.meta.url)), []);
});

test("a phone field takes numbers however people write them, and nothing else", () => {
  const phone = new RegExp(`^(?:${PHONE_PATTERN})$`, "v"); // as the browser reads a pattern
  for (const good of ["", "+1 (813) 555-0100", "813.555.0100 ext. 12", "8135550100x4", "٠١٠٠ ١٢٣ ٤٥٦٧", "+44 20 7946 0958"]) assert.ok(phone.test(good), good);
  for (const bad of ["=HYPERLINK(1)", "<script>", "call me", "javascript:1", "813@555", "123", "555-01"]) assert.ok(!phone.test(bad), bad);
});
