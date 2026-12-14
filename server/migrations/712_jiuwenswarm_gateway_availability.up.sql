ALTER TABLE agent_runtime
    ADD COLUMN gateway_unavailable boolean NOT NULL DEFAULT false,
    ADD COLUMN gateway_observed_at timestamptz;
