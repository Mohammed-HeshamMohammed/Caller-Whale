-- Going live with the API key alone (setup.go): what the simulator made must not be taken for the carrier's.

-- The credential SIP connection each browser login was made on; '' for those made before this, all on the simulator.
ALTER TABLE agent_credentials ADD COLUMN connection_id text NOT NULL DEFAULT '';

-- Whether the registration's brand came from the simulator. Every one until now did; a brand sent to the carriers says false.
ALTER TABLE carrier_registrations ADD COLUMN simulated boolean NOT NULL DEFAULT true;
