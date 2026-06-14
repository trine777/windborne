# Windborne 计费与计算逻辑 (原子级 · v1 · 已锁)

> 业务**计算逻辑**:金额怎么算、credits 怎么换、折扣/汇率/扣费/交付的每一步分支。
> 业务模式见 [BUSINESS_LOGIC.md](BUSINESS_LOGIC.md);状态机/接口见 [ddd/](ddd/) / [eng_spec/](eng_spec/)。

---

## 0. 已锁定参数

| 参数 | 值 | 说明 |
|---|---|---|
| 锻造单价 | **¥5/次** | base;首锻免费 |
| DeepSeek 单次执行成本 | **¥0.5/次** | **保守假设**·毛利核算基线;真实成本以 `forge_steps.detail` 累计为准(见 §8 #8 注) |
| **首锻免费** | 每账号 1 次 | 成功才消耗,失败复原 |
| **充值金额** | **用户自填**(最低 **¥5**=500c=1锻 · 最高 **¥50000** · 最多 2 位小数) | ✅站主裁决 2026-06-13:固定三档(¥100/¥600/¥1000)→ 自填金额,保留阶梯优惠。权威校验+计算单源 = `backend/internal/shared/pricing`;前端只读 `/v1/recharge/preview`,不自算折扣(防篡改) |
| **充值折扣**(按单次充值额 N) | `5≤N<600` 原价 · `600≤N<1000` **8折** · `N≥1000` **6.5折** | 边界含下限(恰好 600=8折,恰好 1000=6.5折)。锚定原三点经济性不变;表为 `pricing.Ladder`,改档只动这一处。可选更深档(如 ¥2000+ 6折)留口未启用 |
| **USDT 汇率** | **固定 1 USDT = 6 元** | 常量配置,无预言机;接受汇率漂移风险。**多链同率**(2026-06-13):TRON(BTCPay 轨)与 BSC(自建轨,BEP-20)均按 1:6,δ 尾数共用同一 amount_locks 池,见 payment_integration_spec §2A |
| **USDT 金额取整**(✅站主裁决 2026-06-13) | **USDT 应付 = `floor(人民币金额 / 6)` U(整数)** | 整数 U 对加密支付友好;向下取整=略让利。`¥5000/6=833.33→833 U` ✓。**仅整数基数**,并发唯一性 δ 尾数(1..999µU)叠加在整数上(833.000δ),amount_locks/δ 纪律不变(§4)。小额 floor=0 时夹到 **1 U 下限**(仅 ¥5–¥5.99 命中)。**积分仍按人民币×折扣算,不受 USDT 取整影响**。微信轨仍按人民币原额。权威单源 = `pricing.USDTPayableU` |
| ¥5000 文件包 / 课程 | **不退款** | 退款走邮件人工,不入系统 |
| 课程 | **第三方平台** | 不在本系统(entitlement 无 course 型) |
| credit 内部单位 | **fen(¥0.01)** | 避免精度损失;展示按元;1 次锻造 = 500 fen-credit = ¥5 |

## 1. credit 计费模型(公式)

- **credit 定义**:1 credit = ¥0.01(内部以 fen 记账,展示折算成元)。
- **充值换算**:充 ¥N → 折扣档 `d`(1.0 / 0.8 / 0.65)→ `credits = floor(N×100 / d)` fen-credit。
  - 即"打折=同样钱拿更多 credit"。N 为用户自填金额(¥5–¥50000),折扣按金额自动取档。
- **USDT 应付**:`usdt = floor(N / 6)` U(整数,向下取整;最低 1 U);下单时再叠加 δ 尾数做唯一匹配。**credits 不受 USDT 取整影响**(按人民币 N 算)。
- **锻造扣费**:一次标准锻造扣 **500 fen-credit(¥5)**;首锻扣 **0**。
- **锻造成本**:当前 DeepSeek 单次执行成本按 **¥0.5/次** 计入毛利核算。
- **等效每次单价 / 充值能锻次数**:

> 下表为锚点示例(自填金额按同一曲线连续取档);USDT 应付列为 `floor(N/6)` U 整数(下单再叠 δ)。

| 充值额 N | 折扣 d | 到账 credit(fen) | 等效单价 | 可锻次数 | USDT 应付 floor(N/6) |
|---|---|---|---|---|---|
| ¥5(下限) | 1.0 | 500 | ¥5.00 | 1 | 1 (floor=0→夹 1U) |
| ¥100 | 1.0 | 10,000 | ¥5.00 | 20 | 16 |
| **¥600** | **0.8** | 75,000 | **¥4.00** | **150** | 100 |
| **¥1000** | **0.65** | 153,846 | **¥3.25** | **307** | 166 |
| (¥5000 文件包) | — | — | 一次性 | — | **833** |

## 2. 充值 → credits(原子流程)

```mermaid
flowchart TD
  A["用户发起充值 amount_rmb=N"] --> B{"选支付轨"}
  B -->|"微信 V免签"| W1["createOrder 传业务原价 N · V免签服务端自动±0.01错位 · 登记 expected=reallyPrice 并展示给用户"]
  B -->|"USDT BTCPay"| U1["base_usdt = floor(N/6) U 整数 (夹 1U 下限)"]
  U1 --> U2["从 amount_locks 取唯一尾数 δ (未占用)"]
  U2 --> U3["应收 expected = base_usdt + δ · 写 amount_lock(account,invoice,ttl)"]
  W1 --> P["PaymentIntent 待支付"]
  U3 --> P
  P --> C{"到账?"}
  C -->|"微信 notify 验签通过 且 reallyPrice=expected"| OK["支付确认 settled"]
  C -->|"USDT BTCPay InvoiceSettled(speedPolicy 确认达标) 且 paidAmount=expected"| OK
  C -->|"TTL 超时"| EXP["expired → 取消单 · 释放 δ"]
  C -->|"金额不符 多付/少付"| QQ["mismatch quarantine → 邮件人工 · 不自动退补"]
  OK --> D{"折扣档 by N"}
  D -->|"N < 600"| d0["d = 1.0"]
  D -->|"600 ≤ N < 1000"| d1["d = 0.8"]
  D -->|"N ≥ 1000"| d2["d = 0.65"]
  d0 --> E["credits = floor(N×100 / d) fen-credit"]
  d1 --> E
  d2 --> E
  E --> F["credit_ledger +credits · ref_no=支付单号 · UNIQUE(account_id,ref_no) 幂等"]
  F --> G["释放 amount_lock δ"]
  G --> END["完成 · 余额可用"]
```

> ✅已裁决(P1/X10,指针 [payment_integration_spec](eng_spec/payment_integration_spec.md) §0.1/§1):微信轨**商户不预分配尾数**——createOrder 传业务原价 N,并发同价 ±0.01 错位由 V免签服务端 tmp_price 表自动完成,响应 `reallyPrice` 即**用户实付金额(可能≠N)**,登记为 `expected_amount`;settle 条件 = `reallyPrice == expected_amount`(decimal 比对),旧「金额=N」表述作废。**折扣档与 credits 换算仍按业务额 N 取档**(±0.01 错位不影响档位)。USDT 轨尾数 δ 仍由我方分配(§4)。
>
> **2026-06-13 更新·微信轨双适配器**:站主已持微信支付商户资质,微信轨新增**官方微信支付 APIv3 Native 适配器**并列为**首选**(V免签降为兜底,WECHATPAY_* 凭证配齐即自动切换,wire 名 `wechat_vmq` 与上图流程不变)。官方轨差异:① 下单 = `POST /v3/pay/transactions/native` 传业务原价 N(分),返回 `code_url` 渲染二维码,**金额内嵌、精确无 ±0.01 尾差**,`expected = N`;② settle = 官方 notify(`TRANSACTION.SUCCESS` 验签+解密)或查单兜底,`amount.total == expected` 恒成立(微信保证全额),quarantine 实际仅剩理论路径;③ 信用卡支持(小微商户限额:信用卡单日 ¥1000/单月 ¥10000,商品 ¥5000 文件包**信用卡买不了**,需储蓄卡/零钱);④ 退款走官方 `POST /v3/refund/domestic/refunds`(适配器骨架已实现,v0.2 仍人工触发,无自动退款)。费率:小微商户 0.38%~0.6%(V免签为 0% 但合规风险高)。

## 3. 锻造扣费(原子流程 · 首免 + 预留/提交/释放)

```mermaid
flowchart TD
  A["提交锻造 job_id"] --> T{"单次 token 预算闸 (DeepSeek)"}
  T -->|"预估超单次上限"| REJ["拒绝 · 提示降规模/换模型 (成本闸,防 R1 失控)"]
  T -->|"OK"| Q{"free_forge_quota > 0 ?"}
  Q -->|"是 (首锻免费)"| FR["reserve_free(job_id) 预留免费额度"]
  Q -->|"否"| RS["wallet.reserve 500 fen-credit · ref_no=job_id"]
  RS --> RB{"可用余额 ≥ 500 ?"}
  RB -->|"否"| INS["ErrInsufficient → 提示充值"]
  RB -->|"是 (已预留)"| RUN["执行 DeepSeek 锻造流水线"]
  FR --> RUN
  RUN --> COST["记录真实 token 成本 (供毛利核算 #8)"]
  COST --> S{"锻造成功?"}
  S -->|"成功 · 免费路径"| CF["commit_free → free_forge_quota -= 1"]
  S -->|"成功 · 付费路径"| CC["wallet.commit 扣 500 · 写 ledger ref_no=job_id"]
  S -->|"失败/异常"| RL["release · 不扣 · 免费额度/credits 复原"]
  CF --> DONE["落 forge_db.skills · owner=account_id"]
  CC --> DONE
  RL --> ENDF["失败 · 不计费"]
  DONE --> ENDS["交付 · 完成"]
```

### 3.1 分解数量阶梯计费 + 选择闸(forge_order_loop_spec §13.4 · migration forge-0009)

> 站主拍板:**nail = 可独立交付的「SKILL 包」数量**(不是包内部的原子步)。fire 之前 `decompose` 节点让 LLM 把意图拆成 N 个独立 SKILL 包,**计费按 N 走阶梯**。`FORGE_DECOMP_ENABLED=false` 退回上面 §3 的旧单 500 流程。

| 独立包数 N | 锻造次数 | credits | fen-credit |
|---|---|---|---|
| 1–5 | 1 | 500 | ¥5 |
| 6–10 | 2 | 1000 | ¥10 |
| 11–15 | 3 | 1500 | ¥15 |
| >15 | — | **拒绝** | 必须裁到 ≤15(`DECOMP_OVER_LIMIT`),或缩小意图 |

- **次数 = 500 预留单元数**:`units = ceil(N / FORGE_DECOMP_PACKAGES_PER_UNIT)`(默认 5),封顶 `FORGE_DECOMP_MAX_UNITS`(默认 3)。一个 job 因此持有 **1..3 个独立的 500 预留单元**——主预留(§3 既有路径)+ `extra_reservations` 里的额外付费单元(`ref_no=<forge_id>:unit<seq>`),Commit/Release 对每个 500 单元分别处理,幂等。**未新增 wallet 原语**。
- **免费额度只抵 1 次**:首锻免费(`reserve_free`)只覆盖**主预留这 1 个 500 单元**;档位 ≥2 时其余单元一律走付费预留。若超出且余额不足 → `ErrInsufficient`,选择闸保持打开,引导用户裁到 ≤5 包用满这 1 次免费额度,或充值。
- **选择闸**:N>每档包数(默认 5)时,计费 commit 前弹交互(复用 clarify 回合),展示全部 N 个独立包,用户二选一——`[按当前档继续]`(对全部 N 计费)或 `[勾选保留子集降档]`(保留 ≤15 个包,按裁后档位计费)。决策落库 → 放置额外预留 → job 回 `queued` 重投续锻。**计费 commit 仍在 engrave**(预留此刻持有、彼时提交)。超时(`CLARIFY_DEADLINE`)未操作 → `rejected(decompose_timeout)`,全部预留释放零扣费。

## 4. ¥→USDT 报价 + 对账(原子流程)

```mermaid
flowchart TD
  A["需 USDT 收款 · price_rmb"] --> B["base = floor(price_rmb / 6) U 整数 (夹 1U 下限) · 渲染 6dp 供 δ 叠加"]
  B --> C["取唯一尾数 δ ∈ 0.000001..0.000999 (amount_locks 未占用 · released 槽 24h 宽限内不复用)"]
  C --> D["expected = base + δ · 锁 amount_lock(currency=USDT, ttl)"]
  D --> E["BTCPay 开票 currency=USD · amount=expected · expirationMinutes=30 → 展示 checkoutLink(独占 T 地址 + expected USDT)"]
  E --> F["双路等待: webhook(BTCPay-Sig 原始字节验签) + provider_poll_reconciler 30s 轮询 GET invoice"]
  F --> G{"invoice 状态 · 按 invoiceId 反查 intent · 双路汇聚同一幂等点"}
  G -->|"InvoiceSettled(speedPolicy 确认达标) 且 回查 paidAmount == expected"| H["settled · 释放 δ"]
  G -->|"underpay / overpay / 过期后到账 PaidLate"| I["quarantine(kind) → 邮件人工 · 不自动退"]
  G -->|"TTL 30min 过期无足额入账"| J["expired → 取消单 · 释放 δ(进 24h 宽限)"]
```

> ✅已裁决(X8/X9,指针 [payment_integration_spec](eng_spec/payment_integration_spec.md) §2/§5):旧「poll TronGrid 监听入账」叙事**废弃**——payment 不直连 TronGrid 监听入账(payout 轨除外);USDT 入账统一走 BTCPay invoice **webhook + 30s poller 双路汇聚**;确认数判定信 BTCPay speedPolicy(Settled 即达标),payment 不自查链;webhook payload 不含金额,实付一律回查 invoice `paidAmount`。
> **为什么要尾数 δ**:固定汇率下同价订单 USDT 金额相同(如两笔 ¥600 都是 100.000000),无法用金额对账。给每单加唯一微尾数 → "金额即键"成立。**整数取整(2026-06-13)后基数变整数 U,更多不同 ¥ 金额会落到同一整数基数(如 ¥4998/¥4999/¥5000 都→833 U)→ 碰撞更多,但 δ 机制本就为同基数并发设计,每基数 999 个槽足够;基数仍为整数,δ 仅占 µU 小数位(833.000δ),消歧与 amount_locks 池纪律完全不变。** credits 按各自人民币额取档,基数相同不影响到账积分。✅语义更新(P1/P2):在线匹配键已改为 **invoiceId 精确反查**(provider_ref),金额降级为 settle 前校验 + 人工对账/迟到支付的取证键——故 δ 仍由我方分配,且 released 槽 24h 宽限期内不复用(payment_integration_spec §4.1)。
> ✅多链增补(2026-06-13,payment_integration_spec §2A):**USDT-BSC 自建轨**(`usdt_bsc`)与 TRON 轨并行——同 1:6 汇率、同 δ 纪律、同一 USDT amount_locks 池(两轨金额全局互斥);BSC 轨无 BTCPay,入账 = 静态地址池(独占分配)+ watcher 轮询 BEP-20 USDT Transfer 事件(**18 decimals**,15 块确认),settle 汇聚点与 PaymentSettled 链路零改动。前端 BSC 收银台支持 MetaMask/币安钱包 EIP-1193 一键直付(自动切链 0x38 + 合约 transfer 精确金额)。
> **δ 池耗尽**(同 base 并发过多):暂拒该 base 新单或扩尾数位,记 log,不静默(spec: `ErrAmountSlotExhausted` → 503 busy)。

## 5. ¥5000 文件包购买 + 交付(原子流程)

```mermaid
flowchart TD
  A["点 购买 nail 文件包 ¥5000"] --> B["创建订单 order_no · 金额=5000 · 商品=nail_pack"]
  B --> C{"支付轨"}
  C -->|"微信"| W["收款 ¥5000"]
  C -->|"USDT"| U["expected = floor(5000/6)+δ = 833 + δ (整数基数 833 U + 微尾数)"]
  W --> P["待结算"]
  U --> P
  P --> S{"settled?"}
  S -->|"成功"| G["授予 entitlement kind=asset · ref=nail_pack · account_id"]
  S -->|"TTL 超时"| X["expired → 取消单"]
  S -->|"金额不符"| Q["quarantine → 邮件人工"]
  G --> PK["打包: 认知原子论 md 文档集(数份 .md) · 排除 theory_formal/ 与 warehouse/ (私有护城河+私有生产资产)"]
  PK --> DL["签名 URL 下载 (校验 asset 权益 · TTL)"]
  DL --> END["买家载入自己 agent · 永久可重下 · 无退款(走邮件)"]
```

> **IP 边界硬规则**:包内 = **认知原子论 md 文档集**(数份 .md;成套=一包多份 md);`warehouse/` nail 文件(私有生产资产)与 `theory_formal/` **均绝不入包**(来源 NailForge/CLAUDE.md)。✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集
>
> **商品定位**（✅站主澄清 2026-06-12）：包 = **独立工坊理论**，**一次性买断的内容商品，不是软件服务**。打包脚本 = `scripts/build_nail_pack.sh`（NailForge/theory → tar.gz：36 份 md + manifest.json，双保险过滤 theory_formal/warehouse；产物 `deploy/artifacts/` 不入 git）；asset_ref = `nail_packs/workshop-theory-pack-v1.tar.gz`（带扩展名——下载物可直接解开，seed.go 同步）。

## 6. 退款 / 金额不符 = 系统外(原子流程)

```mermaid
flowchart TD
  A["退款诉求 (锻造已成 / ¥5000 / 课程)"] --> B["系统无退款流程"]
  B --> C["页面+邮件提示: 联系 退款邮箱 人工酌情处理"]
  D["USDT 多付/少付"] --> E["mismatch quarantine"]
  E --> F["不自动退 · 不自动补 · 邮件人工核对"]
  G["锻造失败"] --> H["release 预留 → 本就不扣 (非退款)"]
```

> 注:"锻造失败不扣"是 release(预留未提交),**不是退款**;真退款(已成功的消费/买断)一律邮件人工,不入系统。

## 7. 边界 / 异常清单(已决)

| 场景 | 处置 |
|---|---|
| 充值额 < ¥5 / > ¥50000 / >2 位小数 | 后端 ValidationError 400(人话错误);前端输入框同口径预校验 |
| 充值额恰好 600 / 1000 | 含下限 → 8折 / 6.5折 |
| 自填额 USDT floor=0(¥5–¥5.99) | 夹到 1 U 下限(保证可开票);积分仍按人民币额算 |
| 前端传 amount 给 nail_pack 等非 credits_pack | 拒绝(ValidationError);固定价不可改(防篡改) |
| credits 除不尽(¥1000/0.65) | 内部 fen 记账 → floor,损失 < ¥0.01,忽略 |
| 首锻失败 | release_free → 免费额度**不消耗**(下次仍免费) |
| 首锻 token 超闸 | 仍受单次 token 上限约束(防免费滥用) |
| 同价 USDT 并发 | δ 尾数区分;δ 池耗尽 → 暂拒/扩位 + log |
| 固定 1:6 与市价漂移 | 平台承担价差(套利风险);漂移显著时再议(运维监控项) |
| USDT 多付/少付 | quarantine + 邮件人工(无自动退补) |
| ¥5000 买家不满意 | 邮件人工酌情,系统不退 |

## 8. 完备度复盘(对照上轮审计)

| 缺口 | 状态 |
|---|---|
| #1 credit 模型 | ✅ 定:1c=¥0.01(fen),锻造=500c,首锻 0 |
| #2 充值折扣 | ✅ 定:600→0.8 / 1000→0.65,credits=floor(N×100/d) |
| #3 锻造变价 + token 闸 | ✅ flat ¥5 + **单次 token 上限**(不按模型变价,用闸控 R1 成本) |
| #4 ¥→USDT 报价 | ✅ 定:固定 1:6 + δ 尾数 |
| #5 金额匹配/对账 | ✅ expected=base+δ 精确匹配;确认判定信 BTCPay speedPolicy、在线匹配键=invoiceId 反查(✅已裁决,见 §4 注) |
| #6 退款 | ✅ 定:**系统外**(邮件);mismatch→quarantine |
| #7 递延收入 | 🟡 预收 credits=负债,消费才确认收入(核算注;**credit 是否过期 待定**) |
| #8 毛利核算 | ✅ ¥0.5/次为**保守假设**;真实成本以 `forge_steps.detail.tokens` 累计为准(cache 命中/未命中分列计 cost_usd,✅已裁决 [payment_integration_spec §3.3](eng_spec/payment_integration_spec.md))——deepseek-v4-flash 价卡下典型单锻成本预期**显著低于 ¥0.5**,实测后校正(锻造流程仍记录真实成本,见 §3) |
| #9 payout 手续费 | ⏸ P1 待定(TRON 能量 gross/net) |
| #10 税务 | ⏸ 系统外(手工记账) |
| #11 有效期 | ✅ 课程移出系统;asset 永久可重下 |
| #12 首锻免费 | ✅ 定 |

**剩余开口(非阻塞)**:credit 过期策略(#7 尾)、payout 手续费(#9·P1)、税务(系统外)、固定汇率漂移监控。

## 9. 范畴变化(需回写 ARCHITECTURE §0 / eng-spec)

- **课程移出系统**(第三方平台)→ entitlement BC **只剩 `asset` 型**,去掉 course/subscription。
- **退款移出系统** → 去掉 Refund 聚合/端点;mismatch → quarantine + 邮件。
- **FX 固定 1:6** → 无汇率服务,常量配置。
- **首发系统精简为**:`gateway / account+wallet(充值折扣+首免) / nailforge(DeepSeek+token闸) / commerce+payment(充值+¥5000 · USDT固定1:6+δ · 微信 · mismatch→quarantine · 无退款) / entitlement(仅 asset)`;Discovery 后置 P2、课程外置、退款外置、payout P1。
