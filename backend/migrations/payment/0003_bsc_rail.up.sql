-- payment-0003 · multi-chain USDT: admit the self-hosted BSC rail
-- (provider 'usdt_bsc' — BEP-20 USDT static address pool + watcher;
-- payment_integration_spec §2A). The deposit address / chain / watcher
-- scan floor live in pay_info jsonb (no new columns); the in-flight
-- address allocation query reads pay_info->>'address'.
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_provider_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_provider_check
  CHECK (provider IN ('wechat_vmq','usdt_btcpay','usdt_bsc'));

-- Allocation scan face: in-flight BSC intents by deposit address.
CREATE INDEX ix_intents_bsc_address ON payment_intents ((pay_info->>'address'))
  WHERE provider = 'usdt_bsc' AND state IN ('created','processing');
