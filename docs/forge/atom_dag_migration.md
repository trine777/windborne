# 迁移设计:产线 fire 从「散文单发」切到「符号原子 DAG 执行」

> 文档类别：Forge 专项迁移设计。当前实现状态需结合代码和
> `docs/audits/architecture_consistency/` 判断。
>
> 设计正本 · 2026-06-14。承接 [quality_root_cause.md](quality_root_cause.md)(根因 + D1/D2/D3 锁定决策)。
> 目标:把产线锻造质量从 35 拉回 46,落地路径分阶段、低风险、影子先行、不动控制面/计费。
> 质量提升已历史验证(§7.12 warehouse 46 vs windborne 35 + 本会话 strict-atomic bench 平局→胜),本文不再验证"是否值得",只解"如何安全落地"。

## 1. 低风险缝:执行面可换,控制面不动

windborne 已是「控制面(Go)/执行面分离」架构,二者接口**只有两样**:
- 控制面 → 执行面:work-queue 载荷 `{forge_id, account_id, intent_brief, materials_ref?, idempotency_key}`(**不含 forge_spec**)。
- 执行面 → 控制面:`phase 事件` + `计费回调(reserve@reserve / commit@engrave / release@fail_release, ref_no=forge_id, 至多扣一次)`。

**关键**:控制面持有真相(ForgeJob 生命周期 + 钱包 + Skill 持久化),**不关心 fire 内部是单发还是原子 DAG**——只要执行面回吐同样的 phase 事件 + 计费回调。

> ⇒ **可以在执行面内把 fire 的执行模型从单发换成原子 DAG,完全不碰控制面 / 计费 / ForgeJob / 钱包不变量。** 这是整个迁移的安全基石:换的是"算法",不是"账"。

不变量全程保持(都在控制面 + 计费触点,不随执行模型变):`at_most_one_charge`、`reserve_commit_release`、`single_session_single_forge`、`token_cost_gate`(L2 跨重锻累加)、`ttl_link_kills_dead_forging`、`first_forge_free`。

## 2. SaaS 的硬问题:wind 怎么为「无穷意图」拿到 typed 原子族

钉坊(本地)质量来自**人工策展的 warehouse**(organ_nail + action_nails,版本化 + quality_profile + dogfood)。windborne 是 SaaS,面对**无穷意图**,不能预先策展所有族。这是 SaaS 化丢质量的真正难点(与 [intent_safety.md](../eng_spec/intent_safety.md) 同源:无穷意图未被收敛成可执行符号契约)。

wind 的新职责 = 产 `forge_spec{organ_nail_id, version}`,两条供给策略并行:
- **匹配优先(冷启动主力)**:wind 把意图匹配到 warehouse 里已有的 organ_nail 族(语义检索 + 能力签名匹配),命中即 `run()`。覆盖率随 warehouse 增长而升。
- **合成兜底(meta-forge,TBD)**:无匹配族时,由一颗「锻造族的族」为该意图**合成一个新 organ_nail**(typed 原子 + composition + signature),再交 atom 引擎执行。合成产物入 warehouse 沉淀(下次可复用),失败观察走 K-monotonic。这是最难、确信最低的一环,**先标 TBD,不臆造可行性**(对齐 FORGE_RUNTIME §9 两大 TBD:理论蒸馏形态 + DeepSeek 能否撑理论推理)。
- **降级**:两者都不可靠时,**优雅回落到现产线单发**(不阻断用户、不丢计费),仅记 material/capability gap(复用 §7.14 缺矿闭环)。

## 3. 分阶段落地

### P0 · 影子模式(零生产影响,先拿数据)
- 把 windborne 自己的 `forge_runtime` 补齐 stage 2/3(LangGraph 五域 StateGraph + atom_engine 接线 + context_loader Tier0 常驻),但**只读跑、不回调计费、不落 skills、不回吐 phase**。
- 对**真实历史/在途炉次**并跑:产线单发 nail vs 执行面原子 DAG nail。用本会话那套**双臂盲评 + quality_profile 可计算核**对照打分。
- **门**:影子的原子 DAG 在双臂盲评上**稳定 ≥ 产线单发 + 无 hard_rules 失败**,才进 P1。拿不到数据不推进。

### P1 · 表示符号化 + 种子 warehouse(D1)
- 产物从 `SKILL.md` 散文 → 符号 `nail`(typed 原子 + `signature.input/output` schema + composition `call_chain`/`input_mapping`);prose 降为派生旁注。
- 像钉坊那样**人工种**一批高频域的 organ_nail 族(覆盖头部意图),每族配 `quality_profile.yaml` + `dogfood_fixtures`。冷启动覆盖率优先,不追全。

### P2 · 引擎进生产(flag,仅匹配族)
- 对**匹配到 warehouse 族**的意图,执行面 fire 走 `run(organ_nail)` 原子 DAG;**未匹配的回落单发**(优雅降级)。
- 用 `FORGE_ATOM_DAG` 开关 + 按族灰度。计费/控制面/phase 事件**逐字不变**(执行面回吐契约不动)。
- 监控:匹配率、原子 DAG vs 单发的盲评分差、每炉 LLM 调用数/成本。

### P3 · 质量可计算核(D2)
- `quality_profile.hard_rules`(`severity: block`)成为**出厂闸**;earth 的 LLM 判形**降级为补充视角,不再是闸**。
- 每族 `dogfood_fixtures` 跑双臂效果测试,`ship_if: nail ≥ baseline AND no hard fail` 可计算判定。
- earth 仍跑(抓 hard_rules 覆盖不到的语义问题),但其 verdict 不单独决定 ship/reject。

### P4 · 覆盖率 + 合成(收口)
- 持续扩 warehouse(匹配覆盖率 ↑);上 meta-forge 合成新族(若 §2 TBD 验证可行)。
- 覆盖率到高位后,单发回落路径**弃用**,产线全量走原子 DAG。

## 4. 成本(诚实)

原子 DAG = 每族 N 次 LLM 调用,比单发(1 次、95% Tier0 cache、~$0.023)更贵更慢。缓解:
- Tier0 理论 SOP 常驻 system,**前缀缓存命中率已 ~95%**(每原子共享同一 system 前缀,增量主要在 user)。
- 仅**匹配族**走原子 DAG,成本随覆盖率渐进,而非一刀切全量。
- 质量更贵 = 可对应**定价档**(高质锻造单独计价);与现有 reserve/commit 计费骨架兼容(单次预留可调额)。

## 5. 风险 / TBD(不臆造)

- **meta-forge 合成新族**(§2):确信最低,先 TBD。冷启动靠人工种 warehouse + 匹配,合成是演进项。
- **DeepSeek 能否撑认知原子论推理**(FORGE_RUNTIME §9 TBD):理论作 system 常驻,逐原子执行是否真比单发出质量,影子模式 P0 用数据证伪/证实。
- **理论蒸馏形态**(TBD-A):Tier0 121,673 字符常驻,蒸馏与否影响成本/质量,P0 一并量。
- **JSON schema 稳定性**(FM-01/FM-06):DeepSeek 输出 ``` 内嵌破 JSON,需 `parse_json_lenient` + 每原子 schema 校验兜底(atom_engine 已有)。

## 6. 一句话路线

**先在执行面把 windborne 自己设计的原子 DAG 引擎(forge_runtime stage 2/3)补齐、影子跑出数据 → 种 warehouse + 符号化 nail → flag 灰度仅匹配族 → 质量闸换成可计算 quality_profile → 扩覆盖率收口。** 全程不动控制面/计费/钱包不变量;换的是算法,不是账。
