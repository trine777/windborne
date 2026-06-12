CREATE TABLE entitlements (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,
  kind          text NOT NULL DEFAULT 'asset' CHECK (kind IN ('asset')),
  ref           text NOT NULL,
  validity_from timestamptz,
  validity_to   timestamptz,
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active')),
  granted_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_entitlement_grant UNIQUE (account_id, kind, ref)
);
CREATE INDEX ix_entitlements_lib ON entitlements (account_id, kind) WHERE kind = 'asset';
-- keyset paging support for /me/library (cursor = granted_at,id)
CREATE INDEX ix_entitlements_account_granted ON entitlements (account_id, granted_at DESC);

CREATE TABLE asset_access_log (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  asset_ref   text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_asset_access_account_issued ON asset_access_log (account_id, issued_at DESC);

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
