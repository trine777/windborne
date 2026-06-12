ALTER TABLE payment_intents
  DROP COLUMN reviewed_at,
  DROP COLUMN raw_event_hash,
  DROP COLUMN webhook_attempts;
