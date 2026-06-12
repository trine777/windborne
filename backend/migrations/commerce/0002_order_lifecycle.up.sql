-- commerce-0002 · order lifecycle anchors + payment linkage.
-- paid_at / fulfilled_at: data source for /internal/orders/by-asset paid_at
-- and the fulfill_lag_seconds metric (observability_spec §1.3).
-- intent_id: written back from payment POST /internal/intents 201 so the
-- operator face /internal/ops/orders can show the linked intent (api_spec §9.1).
ALTER TABLE orders
  ADD COLUMN paid_at      timestamptz,
  ADD COLUMN fulfilled_at timestamptz,
  ADD COLUMN intent_id    uuid;
CREATE INDEX ix_orders_status_created ON orders (status, created_at)
  WHERE status = 'placed';  -- order expire sweep scan face
