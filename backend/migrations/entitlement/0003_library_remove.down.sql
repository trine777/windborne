-- entitlement-0003 down: 撤销资产库软移除标记。
DROP INDEX IF EXISTS ix_entitlements_lib_live;
ALTER TABLE entitlements DROP COLUMN IF EXISTS removed_at;
