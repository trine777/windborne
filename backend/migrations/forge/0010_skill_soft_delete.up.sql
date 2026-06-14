-- forge-0010: 技能软删除 (设计正本 library_skills_soft_delete §决策1)。
--   站主拍板「软删·可恢复」: 删除只打 DB 标记 + 从 /me/skills 列表隐藏,
--   保留对象存储 nail_pack.zip。误删可由站主清 deleted_at 恢复。
--   deleted_at NULL = 在库; 非 NULL = 已软删 (列表/详情/owner 下载一致过滤)。
ALTER TABLE skills ADD COLUMN deleted_at timestamptz;

-- 列表/详情/下载热路径都带 deleted_at IS NULL 谓词,建偏索引让活动技能扫描走索引。
CREATE INDEX ix_skills_account_live ON skills (account_id, created_at DESC, id DESC)
  WHERE deleted_at IS NULL;
