DROP INDEX ix_orders_status_created;
ALTER TABLE orders
  DROP COLUMN intent_id,
  DROP COLUMN fulfilled_at,
  DROP COLUMN paid_at;
