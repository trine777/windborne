DROP INDEX ix_intents_bsc_address;
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_provider_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_provider_check
  CHECK (provider IN ('wechat_vmq','usdt_btcpay'));
