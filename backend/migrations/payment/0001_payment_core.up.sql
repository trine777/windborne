-- payment_db greenfield DDL = migration_plan.md §3 (payment-0002 增量已并入).
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE payment_intents (
  id             uuid PRIMARY KEY,
  order_no       text NOT NULL,
  provider       text NOT NULL CHECK (provider IN ('wechat_vmq','usdt_btcpay')),
  provider_ref   text,
  provider_order_id text,
  provision_attempts integer NOT NULL DEFAULT 0,
  pay_info       jsonb,
  expected_amount numeric(38,8) NOT NULL,
  paid_amount    numeric(38,8),
  mismatch_kind  text CHECK (mismatch_kind IN ('underpay','overpay','wrong_slot','late_after_expire')),
  state          text NOT NULL DEFAULT 'created'
                 CHECK (state IN ('created','processing','settled','expired','mismatched','failed_provision')),
  expires_at     timestamptz NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_intent_order UNIQUE (order_no)
);
CREATE INDEX ix_intents_provider_ref ON payment_intents (provider, provider_ref);
CREATE INDEX ix_intents_sweep ON payment_intents (state, expires_at)
  WHERE state IN ('created','processing');
CREATE INDEX ix_intents_poll ON payment_intents (provider, state)
  WHERE state IN ('created','processing') AND provider_ref IS NOT NULL;
CREATE INDEX ix_intents_late_watch ON payment_intents (provider, state, expires_at)
  WHERE state = 'expired';

CREATE TABLE amount_locks (
  id            uuid PRIMARY KEY,
  intent_id     uuid NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,
  currency      text NOT NULL CHECK (currency IN ('CNY','USDT')),
  locked_amount numeric(38,8) NOT NULL,
  state         text NOT NULL DEFAULT 'held' CHECK (state IN ('held','released')),
  released_at   timestamptz,
  expires_at    timestamptz NOT NULL,
  CONSTRAINT uq_amount_lock_pending
    EXCLUDE USING gist (currency WITH =, locked_amount WITH =) WHERE (state = 'held')
);
CREATE INDEX ix_amount_locks_grace ON amount_locks (currency, locked_amount, released_at)
  WHERE state = 'released';

CREATE TABLE payouts (
  payout_no     text PRIMARY KEY,
  account_id    uuid NOT NULL,
  to_address    text NOT NULL,
  chain         text NOT NULL DEFAULT 'TRON' CHECK (chain IN ('TRON','EVM')),
  amount        numeric(38,8) NOT NULL CHECK (amount > 0),
  state         text NOT NULL DEFAULT 'requested'
                CHECK (state IN ('requested','signing','broadcast','confirmed','failed','frozen')),
  tx_hash       text,
  confirmations integer NOT NULL DEFAULT 0,
  reason        text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_payouts_state ON payouts (state) WHERE state IN ('signing','broadcast');

CREATE TABLE hot_wallet_ledger (
  id          uuid PRIMARY KEY,
  ref_no      text NOT NULL,
  kind        text NOT NULL CHECK (kind IN ('deposit','payout')),
  delta       numeric(38,8) NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_hotwallet_ref UNIQUE (ref_no),
  CONSTRAINT ck_hotwallet_kind_sign
    CHECK ((kind = 'payout' AND delta < 0) OR (kind = 'deposit' AND delta > 0))
);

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
