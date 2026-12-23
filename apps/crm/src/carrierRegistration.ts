// Registering the agency for texts with the phone carriers (Settings → Carrier registration): what each state is called, and the
// form. The rules are the server's (services/telnyx/carrier.go).

import type { Carrier, CarrierBusiness, CarrierWords } from "./remote/dialer.ts";

export const INDIVIDUAL = "SOLE_PROPRIETOR";
export const COMPANY_KINDS: [string, string][] = [
  ["PRIVATE_PROFIT", "Private company (LLC or corporation)"],
  ["NON_PROFIT", "Non-profit"],
];

export type RegistrationView = { badge: string; tone: string; text: string; form: boolean; waiting: boolean };

/** What the owner is told, whether the form is shown, and whether the carriers are being waited for. */
export function registrationView({ state, registration, moving }: Carrier): RegistrationView {
  const individual = registration.brand_entity === INDIVIDUAL;
  const meanwhile = moving ? " Meanwhile your texts keep going out from your individual registration." : "";
  switch (state) {
    case "code_needed":
      return { badge: "Enter the code", tone: "peach", text: "The carriers confirm that the mobile number is yours.", form: false, waiting: true };
    case "brand_pending":
      return { badge: "Being checked", tone: "peach", text: "The carriers are checking your details." + meanwhile, form: false, waiting: true };
    case "campaign_pending":
      return { badge: "Being checked", tone: "peach", text: "Your details are confirmed. The carriers are now checking how you text people, which can take a few days." + meanwhile, form: false, waiting: true };
    case "brand_failed":
      return {
        badge: "Turned down", tone: "danger", form: true, waiting: false,
        text: (registration.brand_failure || (individual ? "The carriers did not say why. Check your details and submit them again." : "The carriers could not match the business to its EIN. Enter the legal name and the EIN exactly as on the IRS letter, and submit again.")) + meanwhile,
      };
    case "campaign_failed":
      return { badge: "Turned down", tone: "danger", form: true, waiting: false, text: (registration.campaign_failure || "The carriers turned down how you text people. Make it more exact and submit it again.") + meanwhile };
    case "approved":
      return { badge: "Registered", tone: "good", text: individual ? "You can text people, from one number: the carriers allow an individual no more than that." : "You can text people from all of the agency's numbers.", form: false, waiting: false };
    default:
      return { badge: "Not registered", tone: "", text: "Phone carriers in the United States deliver texts only from registered senders. Calls do not need this.", form: true, waiting: false };
  }
}

/** `campaign`: null for what the owner has not written, so what the server would say is shown and used. */
export type RegistrationForm = { individual: boolean; business: CarrierBusiness; campaign: { [name in keyof CarrierWords]: string | null } };

const EMPTY: CarrierBusiness = {
  entity_type: "", legal_name: "", display_name: "", ein: "", first_name: "", last_name: "", email: "", phone: "", street: "", city: "", state: "", postal_code: "", website: "",
};

/** The form with what was given before. `toCompany`: an individual who is registering a company now. */
export function registrationForm({ registration }: Carrier, toCompany = false): RegistrationForm {
  const business = { ...EMPTY, ...registration.business };
  const written = registration.campaign;
  return {
    individual: !toCompany && (!business.entity_type || business.entity_type === INDIVIDUAL),
    business: { ...business, entity_type: COMPANY_KINDS.some(([kind]) => kind === business.entity_type) ? business.entity_type : "PRIVATE_PROFIT" },
    campaign: {
      description: written.description || null, message_flow: written.message_flow || null, sample1: written.sample1 || null, sample2: written.sample2 || null, sample3: written.sample3 || null,
      privacy_link: written.privacy_link || null, terms_link: written.terms_link || null,
    },
  };
}

/** The carriers accepted the details and turned down only the description of the texts: the details are not asked for again. */
export function onlyWords({ state, registration }: Carrier, form: RegistrationForm): boolean {
  return state === "campaign_failed" && form.individual === (registration.brand_entity === INDIVIDUAL);
}

/** Sending this form makes the carriers text a code: an individual's details, not only their texts. */
export function textsCode(carrier: Carrier, form: RegistrationForm): boolean {
  return form.individual && !onlyWords(carrier, form);
}

/** An approved individual may register a company. While a company's numbers are still moving to it, there is nothing to offer. */
export function mayAddCompany({ state, registration }: Carrier): boolean {
  return state === "approved" && registration.brand_entity === INDIVIDUAL;
}

/** What the owner sent was taken: neither turned down at once nor a code that could not be texted. */
export function wasTaken({ state, code }: Carrier): boolean {
  return state !== "brand_failed" && state !== "campaign_failed" && !code?.failure;
}

/** The form as the server takes it: only the fields of the kind chosen. */
export function registrationBody(carrier: Carrier, form: RegistrationForm): { business?: CarrierBusiness; campaign: CarrierWords } {
  const { individual, business } = form;
  const campaign = Object.fromEntries(Object.entries(form.campaign).map(([name, value]) => [name, value ?? ""])) as CarrierWords;
  if (onlyWords(carrier, form)) return { campaign };
  return {
    business: individual ? { ...business, entity_type: INDIVIDUAL, legal_name: "", ein: "" } : { ...business, first_name: "", last_name: "" },
    campaign,
  };
}
