import assert from "node:assert/strict";
import test from "node:test";
import { isPasswordError, passwordProblem } from "../src/password-rules.ts";

test("a password passes only with every kind of character, as the service asks", () => {
  assert.equal(passwordProblem("Whale2026!"), "");
  assert.equal(passwordProblem("Whale2026"), "Password needs a special character, such as !, @ or #.");
  assert.equal(passwordProblem("whale"), "Password needs 8–4096 characters, an uppercase letter (A–Z), a number (0–9), a special character, such as !, @ or #.");
  assert.equal(passwordProblem("WHALE2026!"), "Password needs a lowercase letter (a–z).");
});

test("the service's password errors are recognised", () => {
  assert.ok(isPasswordError("Password needs a special character, such as !, @ or #."));
  assert.ok(!isPasswordError("Enter a valid email address."));
});
