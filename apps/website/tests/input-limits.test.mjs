import assert from "node:assert/strict";
import test from "node:test";
import { inputsWithoutALimit } from "../../crm/tests/input-limits.mjs";

test("everything a person can type has a limit", () => {
  assert.deepEqual(inputsWithoutALimit(new URL("../src/", import.meta.url)), []);
});
