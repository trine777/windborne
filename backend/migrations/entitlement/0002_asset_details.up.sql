-- 技能资产化：资产详情表单（owner 私有条目元数据）。
-- 键 = (account_id, asset_ref)，asset_ref == forge.artifact_ref == 对象存储 key。
-- 与 entitlements 表正交：entitlements 决定“能不能下载/在不在库”，
-- asset_details 决定“资产详情表单展示什么”。详见
-- docs/eng_spec/skills_rename_assetize_spec.md §B。
CREATE TABLE asset_details (
  account_id      uuid NOT NULL,
  asset_ref       text NOT NULL,
  title           text NOT NULL,
  summary         text NOT NULL DEFAULT '',
  category        text NOT NULL DEFAULT 'skill'
                  CHECK (category IN ('skill','dataset','prompt','doc','other')),
  tags            text[] NOT NULL DEFAULT '{}',
  positioning     text NOT NULL DEFAULT '',
  source_skill_id uuid,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (account_id, asset_ref)
);
