# Task: GCP Demo 发布环境切换

日期：2026-07-18
范围：弃用 Vultr，将 Google Compute Engine 设为唯一 Demo 发布目标；不迁移历史生产数据。

## 已确认裁决

- GCP 目标：`trine-383507 / asia-northeast1-b / instance-20260716-093847`。
- 访问方式：仅 IAP SSH；禁止为了 CI/CD 开放公网 22 端口。
- 环境性质：greenfield Demo，不承诺旧生产数据连续性。
- 弃用数据：旧 Vultr 的 PostgreSQL、MinIO、用户、订单和运行态材料数据。
- 回滚边界：仅回滚 GCP 上已经成功发布的 Demo 版本；Vultr 不作为回滚源。

## Todo

- [x] 记录 Vultr 弃用与 greenfield Demo 数据边界。
- [x] GitHub Actions 改为 OIDC/WIF 鉴权，经 IAP 隧道发布到 GCP。
- [x] 采用 `/srv/windborne/releases/<commit>` + `current` 的不可变 release 布局。
- [x] 修复 staging goldline 的邮箱验证码注册流程。
- [x] 将 GitHub `production` Environment variables/secrets 切换为 GCP。
- [ ] 运行 `平台链路验收 (GCP IAP)` 并取得 `PLATFORM_CONNECTIVITY_OK`。
- [ ] 从不可变远端 commit 部署 staging 并跑通 goldline。
- [ ] 生成全新的 Demo secrets；不得复用旧 Vultr 运行态数据。
- [ ] 配置 Cloudflare 80/443 回源规则；继续禁止公网 SSH。
- [ ] 配置新 Demo 数据的异地备份、恢复演练、Discord 告警与 dead-man 探测。
- [ ] 记录首个成功 Demo commit、镜像 tag、金线结果与回滚点。

## 验收判据

- 发布工作流不再引用 `PROD_HOST` 或连接 `139.180.146.142`。
- GCP 公网 22 保持不可达，GitHub 仅用短期 OIDC 凭据进入 IAP。
- 空库启动、迁移、Demo seed、staging goldline 与生产健康检查通过。
- 任意回滚只引用 GCP 已验证 release，不读取 Vultr。
