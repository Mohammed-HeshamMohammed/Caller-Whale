import assert from "node:assert/strict";
import test from "node:test";
import { planText } from "../src/plan-names.ts";

test("a plan is called what it is sold as, and a trial says so once", () => {
  const names = { solo: "Solo", trial: "Free trial" };
  assert.equal(planText(names, "solo", "trialing"), "Solo (trial)");
  assert.equal(planText(names, "solo", "active"), "Solo");
  assert.equal(planText(names, "trial", "trialing"), "Free trial");
  assert.equal(planText(names, "", ""), "");
  assert.equal(planText({}, "solo", "active"), "Solo"); // the names have not arrived
});
