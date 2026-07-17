# DDD 历史语义区

本目录记录 v1-v4 领域设计演进、旧图、旧 handoff 和 repository 端口快照。

状态：**历史参考，不是当前 codegen 或数据库重建入口。**

- `design_doc_delta_v4.md` 只负责解释旧 DDD 束如何被 v0.2 收口。
- `repositories/*.yaml`、旧 handoff 和旧图保留设计期语义，不要求与当前 Go 接口逐字同步。
- 当前 API、事件、迁移和服务实现分别以 `docs/eng_spec/`、`backend/migrations/`、
  `backend/internal/` 为准。
- 如果历史 DDD 与现行规范冲突，按 [文档治理规则](../README.md) 处理。
