# 锻造质量根因 + 锁定决策:符号化 nail · 可计算质量

> 文档类别：Forge 专项决策记录。当前实现状态需结合代码和
> `docs/audits/architecture_consistency/` 判断。
>
> 设计正本 · 2026-06-14 站主拍板。承接 [intent_safety.md](../eng_spec/intent_safety.md)(意图安全/INV-FIRE)与 §7.12 三臂盲评、本会话双臂盲评(strict-atomic)。
> 本文回答一个问题:**windborne 就是钉坊(NailForge)的 SaaS 版,为什么生产质量从 46 掉到 35。** 并把救回方向立成硬约束。

## 0. 一句话根因

**windborne SaaS 化时,把钉坊的「符号 + 原子 + 引擎 + 质量契约」整条基底,换成了「散文 + 单发 + earth 判形」。** 质量 46→35 就是这个基底被抽掉的代价。不是模型差距,是架构差距。

## 1. 证据(三条独立指向同一处)

- **§7.12 三臂盲评**:windborne 首锻 nail = 35,盲打基线 = 45,warehouse(钉坊原子族)= 46。windborne 对盲打 **−10 负增益**。定责在 prompt 契约层、非接线层(E2E + $0.023/锻已另证)。
- **本会话双臂盲评(strict-atomic)**:同一颗访谈钉,松散执行 = 平局带"凭空修辞";**逼它逐原子落盘 + 真 grep 核验 → 翻转为 2:1 胜基线、发明被 Step 9 真拦掉**。证明病灶在执行模型,不在模型能力/prompt。盘上实证 9 个步骤产物 + s9_verify(grep 23/23、0 幻觉)。
- **windborne 自己的设计文档**:`docs/services/nailforge/forge_runtime/`(FORGE_RUNTIME.md + agent_{风火土水空}.md)。NailForge 的 `forge_runtime` 就是这份设计的实现。**设计里 fire = 逐原子跑 DAG(每 action_nail 一次 LLM 调用 + input_mapping 串接 + 每原子 output schema 校验);产线 fire = `llmPhase("fire")` 一次出整个 nail(pipeline.go:379)。产线 ≠ 设计。**

## 2. 根因是同一枚硬币的两半

| | windborne 产线(35) | 钉坊 / windborne 设计(46) |
|---|---|---|
| **表示** | `SKILL.md` = **散文** | `nail` = **符号逻辑计算链**(`transform_type` 構/判 · `state_transition` 判→构 · `content_facet` D·q·i→D·t·m · Ω/Π · typed `signature.input/output`) |
| **执行** | fire = **单发**(一次 LLM 出整包) | fire = **逐原子执行 DAG**(`run(organ_nail)` 按 call_chain 顺序+parallel,每原子一次 LLM、JSON 输出落盘喂下一原子) |
| **质量** | 散文 acceptance + **earth 判形**(一个 LLM 读散文) | `quality_profile.yaml` `hard_rules`(可执行布尔 + `severity: block`)**确定性核验** + verdicts 结构化裁决 + dogfood 效果 |
| **学习** | 一个 `fail_reason` 枚举,跨炉零学习 | `Ω2 K-monotonic`(失败观察写回 knowledge_log) |

**两半不可分**:符号计算链**就是能被原子引擎执行的东西**;散文**只能被单发**——散文没有 typed I/O、没有状态迁移、没有 schema,无法逐原子执行。表示退成散文 ⇒ 执行只能退成单发。

### 2.1 为什么"语言表示"必然降质(机制)

- **自然语言欠定**:一句 prose 步骤可被执行 100 种;一个符号原子 `構(extract, L·s·m→K·g·m)` + typed I/O 只有一种。prose 把计算外包给读者解读 → 方差大。
- **prose 让模型回落基线**(§7.12 负增益的真机制):散文步骤无约束力,LLM 按"它本来就会的方式"执行 = 退回基线;钉子非但不加精度,还用啰嗦把输出压到基线之下。**符号原子强制一个模型默认不会做的特定计算 → 才有超基线增量。**
- prose 不能 type-check、不能组合、不能逐原子执行;符号链可以。

### 2.2 符号在哪一层 = 精度还是噪声(澄清,纠正常见误读)

- **符号在 nail(计算层)= 精度,必须有。** 这是逻辑计算链本身。
- **符号漏进交付物(人看的输出)= 噪声,必须挡。** §7.12 的 −1/4 篇幅、执行期"9步/23锚点"独白,都是符号/过程漏进交付物。
- 受众分层 ≠ 去符号,而是**符号上游留、下游挡**。warehouse 46 分的钉满身符号,质量高正因计算用符号表达。

## 3. SaaS 化具体丢了什么(钉坊→windborne 的退化链)

钉坊质量活在**人工策展的 typed 原子族仓库(warehouse:organ_nail + action_nails,版本化、quality_profile 化、dogfood 化)**;forge_runtime **执行**这些预建族。windborne SaaS 要对**无穷用户意图**实时锻造,无法预先策展所有意图的原子族 → 退化为「wind 写散文 spec → fire 单发散文 nail」,**仓库和引擎两半都丢了**。这与 [intent_safety.md](../eng_spec/intent_safety.md) 同源:无穷意图(水)未被收敛成可执行的符号契约(河道),就直冲 fire。

## 4. 锁定决策(站主 2026-06-14)

- **D1 · 产物是符号化 `nail`,不是散文 `SKILL`。** 锻造产物的真相来源 = 符号逻辑计算链(typed 原子 + signature I/O schema + composition call_chain),概念与文件名都用 **`nail`**,不沿用 `SKILL.md`。**散文只能作人读旁注(可由符号 nail 派生生成),绝不作真相来源、绝不作执行依据。**
- **D2 · 质量验证按"可计算"执行。** 质量 = `quality_profile` 的可执行断言(`hard_rules`,`severity: block`)对 typed 原子输出**确定性核验** + dogfood 双臂效果测试(对照无钉基线,可计算判定 ship/reject)。**earth 的 LLM 判形从"质量唯一裁决"降级为"补充视角",不再是闸。**
- **D3 · 表示对了执行才可能对。** nail 既是符号表示、也是可执行单元:符号计算链 = 原子引擎逐原子执行的对象。二者同一物,不得再回退为"散文 + 单发"。

## 5. 救回顺序(把 35 拉回 46)

1. **nail 符号化**:产物从 `SKILL.md` 散文 → `nail`(typed 原子计算链);prose 降为派生旁注。
2. **原子带签名**:每原子 `signature.input/output` schema(typed function)。
3. **atom 引擎**:fire 从 `llmPhase 一次` → `run(organ_nail)` 逐原子执行(call_chain + input_mapping + 每原子 schema 校验 + 原子间落盘)——接 windborne 自己设计的 `forge_runtime`。
4. **quality_profile 执行核**:质量层从 earth 判形 → 可计算 `hard_rules` block 闸。
5. **dogfood 效果夹具**:每族带双臂盲评夹具,出厂前按 D2 可计算判定。

前 3 步关掉 35→46 的主要差距(表示+执行);后 2 步把质量从"主观审形"变成"可计算审效"。

> **代价诚实**:逐原子 DAG = N 次 LLM 调用,比单发(1 次、95% cache、~$0.023)更贵更慢。产线当初为成本/简单截了短,代价就是 46→35。救回 = 用钱换质量,且这条路 windborne 自己早已设计完整、钉坊已实现并证明(PoC + 46)。

## 6. 关联

- [intent_safety.md](../eng_spec/intent_safety.md) —— 输入侧:无穷意图如何收敛成符号契约(本文是输出侧:产物如何是符号计算链 + 质量如何可计算)。
- 实现参照:`forge_runtime`(windborne 自己的执行面设计)+ NailForge `atom_engine`/`nail_loader`/`_quality_profiles`/`verdicts`(已实现的 46 分参照系)。
