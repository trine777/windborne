-- forge-0009: 分解数量阶梯计费 + 选择闸 (设计正本 forge_order_loop_spec §13.4)
--   nail = 独立交付的 SKILL 包数量。fire 之前新增 decompose 节点提出 N 个独立包,
--   N 决定计费档位 (1-5=1次/500, 6-10=2次/1000, 11-15=3次/1500, 上限 15)。
--   N>5 弹选择闸 (复用 clarifying 预充值等待态), 用户确认档位/裁剪子集后才追加预留+计费。
--   一档 = 1..3 个 500 预留单元: 主预留 (forge_jobs.reservation_id, free 只抵这 1 个) +
--   0..2 个额外 paid 预留 (forge_jobs.extra_reservations jsonb, 各自独立 reservation_id/TTL)。

-- A. decompose 节点入 forge_steps 节点闭集 (同 forge-0007 lint / forge-0008 clarify 教训:
--    节点未入 CHECK 则真实 decompose 回调 400 -> worker 报错 -> redelivery)。节点集 13 -> 14。
ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','clarify','confirm','decompose','reserve','fire','lint',
                  'earth','engrave','water','void','escalate','fail_release'));

-- B. 分解计划 (decompose 节点产出 + 选择闸决策) 落 forge_jobs.decomposition jsonb:
--    {packages:[{title,responsibilities}], proposed_count, status:pending|decided,
--     selected_indices:[int], billed_count, billed_units, decided_at}。
--    NULL = 该炉未跑分解 (旧炉次/分解关闭)。resume 时 worker 读 decided 计划直接进火,
--    不重派 (确定性: N 不在 resume 漂移)。
ALTER TABLE forge_jobs ADD COLUMN decomposition jsonb;

-- C. 额外 paid 预留单元 (档位 2/3 的第 2/3 个 500) 落 forge_jobs.extra_reservations jsonb:
--    [{reservation_id, kind, seq, state:reserved|committed|released}]。
--    ref_no = <forge_id>:unit<seq> 保证账户侧 (account_id, ref_no) 幂等去重;
--    每个额外预留有独立 TTL 兜底。commit/release/release_job 对每个单元分别幂等处理。
--    主预留 (reservation_id, free|paid) 不进本列, 既有崩溃恢复路径 (watchdog/ttl/abandon) 不变。
ALTER TABLE forge_jobs ADD COLUMN extra_reservations jsonb;

-- D. 选择闸载体: 全部落在 forge_jobs.decomposition jsonb (status=pending 即开闸,
--    status=clarifying 复用既有预充值等待态)。闸打开时 N 个包清单 + 各档 credits 直接
--    由 forge_jobs.decomposition 投影给前端 (GET /v1/forge/{id}.pending_decomposition),
--    用户决策走专用 POST /v1/forge/{id}/decomposition (continue / 子集 indices),
--    不复用 forge_clarify_turns。选择闸无 clarify turn 行, 其超时扫描直接扫
--    forge_jobs.decomposition->>'status'='pending' (pg_repository.PendingDecompositionJobs)。
