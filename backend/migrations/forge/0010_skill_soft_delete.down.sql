-- forge-0010 down: 撤销技能软删除标记。
DROP INDEX IF EXISTS ix_skills_account_live;
ALTER TABLE skills DROP COLUMN IF EXISTS deleted_at;
