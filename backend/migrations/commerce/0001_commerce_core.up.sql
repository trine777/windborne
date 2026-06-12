CREATE TABLE products (
  id           uuid PRIMARY KEY,
  kind         text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),
  price        numeric(38,8) NOT NULL CHECK (price >= 0),
  currency     text NOT NULL CHECK (currency IN ('CNY','USDT')),
  grant_spec   jsonb NOT NULL,
  asset_ref    text,
  purchasable  boolean NOT NULL DEFAULT true,
  created_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_nail_pack_has_asset CHECK (kind <> 'nail_pack' OR asset_ref IS NOT NULL)
);

CREATE TABLE orders (
  order_no     text PRIMARY KEY,
  account_id   uuid NOT NULL,
  product_id   uuid NOT NULL,
  kind         text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),
  status       text NOT NULL DEFAULT 'placed' CHECK (status IN ('placed','paid','fulfilled','expired')),
  amount       numeric(38,8) NOT NULL,
  currency     text NOT NULL,
  snapshot     jsonb NOT NULL,
  pay_info     jsonb,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_orders_account_created ON orders (account_id, created_at DESC);

CREATE TABLE idempotency_keys (
  key           text PRIMARY KEY,
  endpoint      text NOT NULL,
  account_id    uuid NOT NULL,
  request_hash  text NOT NULL,
  response      jsonb,
  created_at    timestamptz NOT NULL DEFAULT now(),
  expires_at    timestamptz NOT NULL
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);

CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;

CREATE TABLE dead_events (
  id           uuid PRIMARY KEY,
  stream       text,
  subject      text,
  event_id     uuid,
  event_type   text,
  payload      jsonb,
  error        text,
  deliveries   int,
  dead_at      timestamptz DEFAULT now(),
  replayed_at  timestamptz
);
