-- payment-0002 · operator visibility columns (api_spec §9.1
-- /internal/ops/intents/:intent_id: webhook_attempts + raw_event_hash;
-- §9.2 mark-reviewed: reviewed_at). Raw webhook bodies are never stored,
-- only their sha256 hash (observability_spec §2.3 #5).
ALTER TABLE payment_intents
  ADD COLUMN webhook_attempts integer NOT NULL DEFAULT 0,
  ADD COLUMN raw_event_hash   text,
  ADD COLUMN reviewed_at      timestamptz;
