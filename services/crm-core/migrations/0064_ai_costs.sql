-- CRM-48: what the AI really costs each agency. Every answer the assistant gives for an agency (the in-app assistant here, call
-- summaries in the dialer) adds its uses, tokens and OpenRouter's charge, in millionths of a US dollar, to that agency's month. The
-- staff dashboard reads it across agencies through the sign-in service. No lead data and nothing asked or answered, only counts: listed
-- in crossAgencyTables, with no row security.
CREATE TABLE ai_costs (
  org_id uuid NOT NULL,
  month date NOT NULL,
  uses bigint NOT NULL DEFAULT 0,
  prompt_tokens bigint NOT NULL DEFAULT 0,
  completion_tokens bigint NOT NULL DEFAULT 0,
  cost_micros bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (org_id, month)
);
CREATE INDEX ai_costs_month ON ai_costs (month);
