# Windborne · 境外亚太 VPS 选型购买指南（可照着下单）· v1.0

> 建立: 2026-06-12 · 触发: 站主问句「如何选型购买」。
> 上游依据：`capacity_assessment.md` §4（规格结论：推荐 8C16G/160G NVMe，最低 4C8G + swap；境外亚太节点；CF Full Strict 前置；纯海外业务不备案）。
> 下游消费者：`runbooks/production_launch.md`（拿到 root SSH 后从 §1 开始）。
> **价格核实声明**：本文所有价格经 web 检索核实，查询日期 **2026-06-12**；云厂价格随时调整，下单前以厂商购买页实时报价为准。汇率按 ≈7.2 CNY/USD 估算（仅供预算感知）。

---

## §1 选型标准 checklist（从 capacity_assessment 提炼）

### 1.1 规格两档

| 档位 | 规格 | 适用 | 升级触发 |
|---|---|---|---|
| **T0 正式 ✅** | **8 vCPU / 16GB / ≥160GB NVMe**，独享 CPU 或高性能档优先 | 常驻 6–7G + release 闸期间 staging 第二组容器并行 + embedding(bge-m3 ≈3G) 全部有余量 | — |
| **起步省钱档** | 4 vCPU / 8GB / ≥100GB NVMe | 常驻 6–7G 贴顶：**必须配 4G swap**（production_launch §1.6），staging 用完即 down，postgres 限额降回 2g | **必须升级的信号**：宿主 mem 持续 >85% / swap 常态占用 / release 闸期间 OOM / CPU >70% 持续 15m（capacity_assessment §3 T1 表）——届时垂直升配到 8C16G，compose 不变 |

### 1.2 硬性要求（任一不满足即排除）

- [ ] **KVM 虚拟化**（docker 必需；排除 OpenVZ/LXC 超售杂牌）
- [ ] **Ubuntu 22.04 / 24.04 LTS 官方镜像**
- [ ] **IPv4 独享**（CF 回源 + SSH 直连）
- [ ] **亚太机房**：新加坡 / 东京 / 大阪 / 首尔（对中国大陆开发机 SSH 延迟 50–100ms 量级友好）
- [ ] **快照/备份功能**（runbook 重建 + 升级前快照是 RTO≤2h 的依托）
- [ ] **流量配额 ≥2TB/月**（业务面极小，但留 staging 拉镜像 / embedding 拉 2.3G 模型 / 备份外拷余量）
- [ ] **出向可达** api.deepseek.com 与 huggingface.co（capacity_assessment §4.1；主流境外厂商均满足，下单后第一时间验证）
- [ ] 磁盘必须 NVMe/SSD（pg 与 HNSW 建索引对 IO 敏感）

### 1.3 加分项

- [ ] **按小时计费 + 随时销毁重开**（选错机房/规格的纠错成本 ≈ 几美元）
- [ ] DDoS 基础防护（CF 橙云前置后该要求可降级——到达源站的只有 CF 回源流量）
- [ ] 私网/VPC（T2 多机预案预留，capacity_assessment §3）
- [ ] 支付方式对中国大陆友好（支付宝 > PayPal > 仅国际信用卡）

## §2 厂商横评（价格查询日期 2026-06-12）

### 2.1 横评表

| 厂商 | 对应套餐与价格 | 亚太机房 | 支付（大陆可行性） | 快照/备份 | 流量政策 | 口碑要点 |
|---|---|---|---|---|---|---|
| **Vultr** ✅首选 | T0：High Performance `vhp-8c-16gb`（AMD/Intel）**$96/月**（$0.132/h），350GB NVMe；省钱档：`vhp-4c-8gb-amd` **$48/月** 180GB NVMe，或 Cloud Compute `vc2-4c-8gb` **$40/月** 160GB SSD | 东京(nrt)、新加坡(sgp)、首尔(icn)、大阪(itm，部分套餐，控制台确认) | 信用卡 / PayPal / **支付宝** / 银联 / 加密货币(BitPay)——大陆最顺 | 快照 $0.05/GB/月；自动备份 +20% 实例价 | vhp 8C16G 含 8TB/月，4C8G 含 6TB/月，远超 2TB 线 | 老牌稳定，按小时计费销毁即停；预充值余额模式；新账号有实例数限额（充值后放开）；个别机房高峰国际链路波动，下单前 looking glass 实测 |
| **DigitalOcean** | Basic（共享）16GB/8vCPU **$96/月** 320GB SSD；4C8G **$48/月**；独享 CPU 档（Premium CPU-Optimized 8vCPU/16GB）**$168/月** 偏贵 | 仅**新加坡(SGP1)**（亚太另有悉尼/班加罗尔，无日韩） | 信用卡（含银联）/ PayPal / **支付宝** / Google Pay | 快照 $0.06/GB/月；备份周备 +20% / 日备 +30% | Basic 16GB 含 6TB/月 | 产品最成熟、文档好、2026 起按秒计费；缺东京/首尔是硬伤；独享档溢价高 |
| **Linode / Akamai** | Shared `Linode 16GB`（**6 vCPU**/16GB）$96/月 320GB；Dedicated 16GB（8C16G）**$144–158/月**（两来源报价不一，下单页为准）；Dedicated 8GB（4C8G）$72–79/月 | **东京、大阪、新加坡×2** ——亚太机房最全 | 信用卡 / PayPal；**无支付宝** | 备份附加费按套餐阶梯（16GB 档约 $10–20/月，未逐档核实）；注意新 G8 Dedicated 改为**流量按量计费（不含包量）**，选老款 G6/G7 含 4–6TB | G6/G7 含 4–8TB/月；超额 $0.005/GB 全行业最低 | 被 Akamai 收购后网络质量好；独享档贵于 Vultr 同规格 ~50%；G8 流量陷阱要避开 |
| **AWS Lightsail** | `Xlarge-16GB`（**仅 4 vCPU**/16GB/320GB）**$84/月**——无 8C16G 档（再上是 8C32G $164） | 东京、首尔、新加坡（另有大阪? 控制台确认）、悉尼、雅加达、吉隆坡 | 国际信用卡为主；**无支付宝**；与 AWS 全家桶共账号 | 快照按存储 ≈$0.05/GB/月（APAC 磁盘单价 $0.025/GB） | 含 6TB/月，但**超额 $0.12–0.14/GB（APAC）全场最贵**；悉尼/雅加达/吉隆坡包量减半 | 大厂可靠；规格档位与 8C16G 目标错位（4vCPU 覆盖不了「生产+staging+构建」三件事叠加）；账号/账单复杂度高于纯 VPS 厂 |
| **阿里云国际 / 腾讯云国际** | 海外节点轻量/CVM 促销极猛（腾讯海外轻量 2C2G 99元/年级别；4C8G 海外轻量促销约数百元/年）；**8C16G 海外按原价较贵**（阿里东京 ECS 2vCPU16G 内存型 ≈¥520/月，8C16G 通用型估 ¥800–1500/月区间，未逐型核实） | 新加坡、东京、首尔、大阪、香港等——最全 | **支付宝/微信原生**（中国站购海外节点同样免备案——备案仅约束大陆节点） | 有快照/备份，按量计费 | **轻量流量配额小（1–4TB）且带宽峰值限速 30M 级**；CVM 按带宽计费另算 | 支付最顺、延迟对大陆好；但①轻量 8C16G 档少、促销价首年后续费回原价；②**实名制+对加密货币相关业务 AUP 严格——本站带 BTCPay 收款，合规摩擦风险真实存在**（§4.3）；③大陆开发者普遍反馈海外节点国际线路一般 |
| **Hetzner**（说明后排除） | EU 档性价比之王（CPX42 8C16G 共享 ≈$25/月）；**有新加坡机房（2024 起）但**：只有 CPX/CCX 系列、价格比 EU 贵 40–67%（CPX62 实测 SIN $119 vs NBG $60）、流量仅 0.5–8TB 且超额 €7.40/TB（EU 的 7 倍）、2026-04-01 全线涨价 30–37% | 仅新加坡（EU：德国/芬兰；美国×2） | 信用卡 / PayPal；**无支付宝** | 快照/备份有，常规价 | EU 含 20TB；**新加坡 0.5–8TB + 天价超额** | EU 机型对大陆 RTT 200ms+，与「亚太 SSH 友好」硬性要求冲突；新加坡节点价格优势全无 → **排除出首发选型**，仅当未来预算极端敏感且接受欧美延迟时再议 |

### 2.2 推荐排序与理由

1. **Vultr（首选）** — 唯一同时满足：8C16G NVMe 独享性能档 $96 价格合理 + 东京/新加坡/首尔机房全 + 支付宝付款 + 按小时计费可随时销毁重试 + 快照便宜（$0.05/GB）。与本站画像完美匹配。
2. **DigitalOcean（备选）** — 若 Vultr 实测延迟/丢包不佳，切 DO 新加坡：同价 $96 拿 Basic 16GB（共享 CPU，对本站「单核都用不满」的负载画像够用），支付宝可用，产品成熟度最高。代价：机房只有新加坡一个选项。
3. **Linode/Akamai（机房备选）** — 亚太机房最全（含大阪），共享档 $96 与前两家持平但只有 6 vCPU；独享档 $144+ 偏贵；无支付宝。适合作为「日本机房且 Vultr 东京不理想」时的备胎。
4. **腾讯云国际/阿里云国际（省钱档备选，带保留）** — 起步期若预算压倒一切，海外轻量促销价无人能敌且支付宝原生；但流量/带宽限制、续费回原价、以及**加密货币业务合规摩擦**三项保留意见（§4.3），不建议作为带 BTCPay 的正式生产宿主。
5. **AWS Lightsail** — 规格档位错配（16GB 档只有 4 vCPU），流量超额最贵，不推荐。
6. **Hetzner** — 亚太节点名存实亡（贵+流量少），排除；EU 档仅当放弃亚太延迟要求时再议。

## §3 购买操作步骤（以 Vultr 为例，step by step）

```
3.1 注册：https://my.vultr.com/register → 邮箱+密码 → 收验证邮件激活。
    无需护照级实名；账单地址如实填写即可。
3.2 充值绑定：Account → Billing → Make a Payment → 选 Alipay →
    充 $10–25 即可开机（预充值余额模式，新账号充值后实例限额放开）。
    不想留卡就纯支付宝充值，余额烧完手动续充（设 Billing Alert 提醒）。
3.3 选机房（下单前先测延迟，在中国大陆开发机上）：
      ping sgp-ping.vultr.com        # 新加坡
      ping hnd-jp-ping.vultr.com     # 东京
      ping osk-jp-ping.vultr.com     # 大阪
      ping sel-kor-ping.vultr.com    # 首尔
    （以 https://www.vultr.com/resources/faq/ Looking Glass 页为准；
     每个测试域同页提供 100MB 测速文件，顺手 curl 一下看丢包）
    经验序：电信→新加坡/日本均可；联通/移动→日本通常更稳。取 RTT 最低且
    丢包 0% 的机房。
3.4 部署：Products → Deploy +  → 类型选 Cloud Compute - High Performance
    （省钱档同此类型选 4C8G）→ Location 选 3.3 实测胜出机房。
3.5 镜像：Ubuntu 24.04 LTS x64。
3.6 规格：T0 正式 = 8 vCPU 16GB（vhp-8c-16gb，$96/mo）；
    省钱档 = 4 vCPU 8GB（vhp-4c-8gb，$48/mo）。
3.7 SSH key（开发机上生成，不要用密码登录）：
      ssh-keygen -t ed25519 -C "windborne-prod" -f ~/.ssh/windborne_prod
    把 ~/.ssh/windborne_prod.pub 内容粘到部署页 SSH Keys → Add New。
3.8 附加项勾选建议：
      ✅ Auto Backups（+20% ≈ $19.2/mo，T0 必开——宿主级备份与栈内
         backup_pg.sh 互为冗余）
      ✅ IPv6（免费，勾上无害）
      ❌ DDoS Protection（$10/mo，CF 橙云前置后可不买；裸奔期想稳可临时开）
      ❌ Block Storage / 额外 IP（不需要）
3.9 Hostname 填 windborne-prod → Deploy Now → 等状态 Running，记下公网 IP。
3.10 第一步验证 + 交接 runbook：
      ssh -i ~/.ssh/windborne_prod root@<IP>
      curl -sI https://api.deepseek.com | head -1     # 出向可达性
      curl -sI https://huggingface.co | head -1
    通过后 → 从 docs/ops/runbooks/production_launch.md §1 系统初始化开始，
    本指南使命完成。
```

> 纠错成本提示：按小时计费下，机房选错 = 销毁实例（Server → Settings → Destroy）重新 3.4 起部署，损失以小时计；快照迁移机房同理。**升级路径**：4C8G → 8C16G 在控制台 Resize 原地升配（磁盘只能升不能降，所以省钱档起步不影响后续）。

## §4 配套决策点

### 4.1 Cloudflare 侧：域名两种情况

| 情况 | 操作 | 备注 |
|---|---|---|
| **已有域名** | 在 CF 添加站点（免费版即可）→ CF 给出两个 NS 地址 → 到现注册商处把 NS 改为 CF 的 → 等生效（分钟到 48h）→ 按 production_launch §3 配 DNS/TLS | 域名续费仍在原注册商；后续可转入 CF Registrar 省钱 |
| **新购域名** | 直接在 Cloudflare Registrar 购买（成本价，.com ≈ $10–11/年，无溢价无强制附加）→ NS 天然就是 CF，零迁移 | CF Registrar 购买需账号先绑卡（信用卡/PayPal）；若支付不便，备选 = 任意注册商（Namecheap 等）买完再迁 NS |

### 4.2 预算汇总表（月度，USD，汇率 ≈7.2 估算 CNY）

| 项目 | T0 正式档 | 起步省钱档 |
|---|---|---|
| VPS（Vultr vhp） | $96.00（8C16G/350G NVMe） | $48.00（4C8G/180G NVMe） |
| 自动备份（+20%） | $19.20 | $9.60 |
| 域名（$10.5/年摊销） | $0.88 | $0.88 |
| **月度总计** | **≈$116/月 ≈ ¥835** | **≈$58/月 ≈ ¥420** |

- 不计入：DeepSeek key 池费用（用量计费，$0.023–0.09/锻，见 capacity_assessment §1.2）；SMTP（免费档可起步）；Cloudflare 免费版 $0。
- **预留项**：BTCPay 按 production_launch §0 要求跑在**独立 VPS**——同厂再开一台最小机（Vultr $6–12/月级）即可，未计入上表，站主决定 BTCPay 形态时一并下单。
- 快照额外费：升级/迁移前手动快照按 $0.05/GB·月计，用完删除，常态 ≈$0。

### 4.3 风险提示（诚实列举）

- **加密货币支付回调（BTCPay）政策**：Vultr/DigitalOcean/Linode 的 AUP 对「自托管 BTCPay 收款、跑钱包节点」常规容忍（Vultr 自己都收 BitPay 加密货币付款）；**阿里云/腾讯云 AUP 对加密货币相关业务明显更严**（挖矿明令禁止，交易/支付类灰区），带 BTCPay 的栈放国内厂商海外节点存在被合规审查的真实风险——这是把它们降到第 4 位的主因之一。
- **滥用投诉处置差异**：Vultr/DO 对 abuse 投诉（垃圾邮件、扫描、版权）处置自动化程度高——误伤时通常是先封端口/锁实例再申诉。对策：① 出站只跑业务流量（本栈无群发邮件，SMTP 走第三方）；② 备份外拷纪律（ops_and_deploy §4.3）保证最坏情况 RTO≤2h 异厂重建；③ `.env` 与 backups/ 异地副本是「账号级风险」的唯一真保险。
- **新账号风控**：Vultr/DO 新账号用大陆 IP + 支付宝注册偶发触发人工审核（要求补充身份信息），属正常流程，预留 1–2 天缓冲，不要赶在上线日当天注册。
- **价格时效**：Hetzner 2026-04 已全线涨价 30–37%，其余厂商价格亦随时可调；本文价格仅在查询日（2026-06-12）有效。
- **促销价陷阱**（针对腾讯/阿里路线）：首年促销价与续费原价差数倍，按 3 年 TCO 算账再比价。

---

> 回写指针：capacity_assessment §4（本指南为其购买执行载体）；production_launch §0 Preconditions「生产宿主已购」项由本指南交付。
> **✅ 站主已拍板（2026-06-12）**：① 域名**已有**——迁 NS 到 Cloudflare（production_launch §2 走"已有域名"分支）；② 预算选**省钱档 4C8G ≈¥420/月**（接受 §1.1 升级触发纪律：4G swap 必配、staging 用完即 down、mem>85%/OOM 信号原地 Resize 升配）；③ BTCPay 独立小机**同厂同批购买**（Vultr 最低档 $6/月即可）。
> 下单清单（Vultr 同批两台）：主机 `vhp-4c-8gb` + BTCPay 小机 1G/2G 档，同机房（先 ping looking glass 选 RTT 最低），均 Ubuntu 24.04 + ed25519 key + Auto Backups。
