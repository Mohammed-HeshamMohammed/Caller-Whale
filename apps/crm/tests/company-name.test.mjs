import assert from "node:assert/strict";
import test from "node:test";
import { companyName } from "../src/model.ts";

test("scripts name the agency, never a sample company or a workspace's starting name", () => {
  assert.equal(companyName({ settings: { workspace: "Oak & Palm Partners" } }), "Oak & Palm Partners", "the sample workspace is that company");
  assert.equal(companyName({ remote: {}, settings: { workspace: "Palm Homes" } }), "Palm Homes");
  assert.equal(companyName({ remote: {}, settings: { workspace: "Sam's workspace" } }), "");
  assert.equal(companyName({ remote: {}, settings: {} }), "");
});
