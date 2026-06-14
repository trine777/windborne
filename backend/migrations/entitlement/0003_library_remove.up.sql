-- entitlement-0003: 资产库软移除 (设计正本 library_skills_soft_delete §决策2)。
--   站主拍板「付费资产可移除·权益保留」: /library 条目 (含购买所得付费资产) 允许
--   从资产库移除 (软隐藏), 但底层 entitlements 行与 asset_details 保留 (已付费的所有权
--   不受影响), 日后可恢复显示。removed_at NULL = 在库; 非 NULL = 已移除。
--   仅 /me/library 列表带 removed_at IS NULL 谓词; entitlement 校验 (check/download)
--   不看 removed_at——所有权恒在,只是不在库里展示。
ALTER TABLE entitlements ADD COLUMN removed_at timestamptz;

-- /me/library 列表热路径 (account_id, kind='asset', removed_at IS NULL) 的偏索引。
CREATE INDEX ix_entitlements_lib_live ON entitlements (account_id, granted_at DESC)
  WHERE kind = 'asset' AND removed_at IS NULL;
