import assert from "node:assert/strict";
import test from "node:test";
import { onlyWords, registrationBody, registrationForm, registrationView } from "../src/carrierRegistration.ts";
import { dialerClient } from "../src/remote/dialer.ts";

const carrier = (state, more = {}) => ({
  state, code: null, may_text: false, moving: false, can_submit: true, practice: false, words: {}, ...more,
  registration: { business: {}, campaign: {}, brand_entity: "", brand_failure: "", campaign_failure: "", ...more.registration },
});
const person = { entity_type: "SOLE_PROPRIETOR", first_name: "Sam", last_name: "Hill", display_name: "Sam Hill Homes", phone: "+15125550177", city: "Austin" };

test("someone new starts as an individual, and only an individual's fields are sent", () => {
  const form = registrationForm(carrier("not_submitted"));
  assert.equal(form.individual, true);
  Object.assign(form.business, { first_name: "Sam", ein: "12-3456789", legal_name: "Left over" });
  const { business, campaign } = registrationBody(carrier("not_submitted"), form);
  assert.equal(business.entity_type, "SOLE_PROPRIETOR");
  assert.deepEqual([business.first_name, business.ein, business.legal_name], ["Sam", "", ""]);
  assert.equal(campaign.description, "", "the server's own words are used for what was not written");
});

test("an individual who registers a company keeps the address and gives the company's name and EIN", () => {
  const approved = carrier("approved", { registration: { brand_entity: "SOLE_PROPRIETOR", business: person, campaign: { sample1: "Hi" } } });
  const form = registrationForm(approved, true);
  assert.deepEqual([form.individual, form.business.city, form.business.entity_type], [false, "Austin", "PRIVATE_PROFIT"]);
  const { business, campaign } = registrationBody(approved, form);
  assert.deepEqual([business.entity_type, business.first_name, campaign.sample1], ["PRIVATE_PROFIT", "", "Hi"]);
});

test("when only the texts were turned down, the business is not sent again", () => {
  const failed = carrier("campaign_failed", { registration: { brand_entity: "SOLE_PROPRIETOR", business: person, campaign_failure: "Too vague" } });
  const form = registrationForm(failed);
  assert.equal(onlyWords(failed, form), true);
  assert.equal(registrationBody(failed, form).business, undefined);
  assert.equal(registrationBody(failed, { ...form, individual: false }).business.entity_type, "PRIVATE_PROFIT");
  assert.equal(registrationView(failed).text, "Too vague");
});

test("each state says what happens next", () => {
  assert.equal(registrationView(carrier("not_submitted")).form, true);
  assert.equal(registrationView(carrier("code_needed")).waiting, false);
  assert.equal(registrationView(carrier("campaign_pending")).waiting, true);
  assert.match(registrationView(carrier("brand_pending", { moving: true })).text, /individual registration/);
  assert.match(registrationView(carrier("brand_failed", { registration: { brand_entity: "PRIVATE_PROFIT" } })).text, /EIN/);
  assert.match(registrationView(carrier("approved", { registration: { brand_entity: "SOLE_PROPRIETOR" } })).text, /one number/);
  assert.match(registrationView(carrier("approved", { registration: { brand_entity: "PRIVATE_PROFIT" } })).text, /all of the agency's numbers/);
});

test("the registration goes to the dialer", async () => {
  const sent = [];
  const client = dialerClient(async (method, path, body) => sent.push([method, path, body]), () => "https://dialer.example");
  await client.carrier();
  await client.confirmCarrierCode("123456");
  await client.resendCarrierCode();
  assert.deepEqual(sent, [["GET", "/api/v1/carrier", undefined], ["POST", "/api/v1/carrier/code", { code: "123456" }], ["POST", "/api/v1/carrier/code/resend", {}]]);
});
