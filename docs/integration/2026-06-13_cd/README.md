# 2026-06-13 · GitHub CD 首次真实联调

## 结论

- GitHub `ci` run `27457001578`：success。
- GitHub `cd-deploy` run `27457001997`：success，`confirm=DEPLOY`，`skip_staging=true`。
- 生产 `IMAGE_TAG=1034a30efd7207c8c8455b0d8e39cf7156f28d5c`。
- 注册修复已上线：邮箱 + `provider=account` 返回 201；旧 `provider=password` 返回 400；手机号注册返回 400。
- 核心服务保持上线：gateway/account/payment/web health 均 200；alertmanager 缺 `DISCORD_WEBHOOK_URL` 时 no-op healthy，不发 Discord。

## 首联调踩坑

1. `PROD_SSH_KEY` secret 格式错误：`Load key ... error in libcrypto`。已改为生产机 `github-cd` 公钥对应的专用私钥。
2. 生产机无法从私有 GitHub HTTPS remote 非交互 `git fetch`。CD 改为 runner checkout 后 `rsync` 到生产机，再远端执行 `release.sh`。
3. 生产宿主无 Go，不能跑 host-local `make ci`。CD 改用 GitHub CI 作为发布闸，远端 `release.sh --skip-ci`。
4. `make release` 原只构建 Go 服务镜像。已补 `windborne/web:$TAG`，保证前端注册修复随 CD 上线。
5. 缺 `DISCORD_WEBHOOK_URL` 时 alertmanager 重启。已改为 no-op receiver，凭证到位后再启用 Discord。

## 证据文件

- `evidence/register_account_final.txt`：邮箱注册 201（JWT/refresh 已脱敏）。
- `evidence/register_legacy_provider_final.txt`：旧 provider 400。
- `evidence/register_phone_final.txt`：手机号注册 400。
- `evidence/production_health_final.txt`：生产 tag、容器状态、gateway/account/payment/web health。
- `evidence/origin_pages_final.txt`：源站经 front-proxy 页面路由可达（308 重定向到 https）。
- `evidence/home.txt`：公网首页 200（较早请求，完整 HTML 响应）。
- `evidence/smtp_email_verification.txt`：SMTP 上线 + 邮箱验证码注册闭环线上实测（见下）。

## 追加（2026-06-13 下午）· 邮箱验证码注册 + 生产 SMTP

- GitHub `cd-deploy` run `27460000851`：success，`confirm=DEPLOY`，`skip_staging=true`。
- 生产 `IMAGE_TAG=f915b65911b2c018337700a71091e3e44860799f`。
- 站主提供阿里云 DirectMail 凭证，已写入生产 `.env`（`SMTP_HOST/PORT/USER/PASS/FROM`，600 ops:ops，未入 Git）。
- 实测：`start` 200（真实发信成功，无 mail error）；无码注册 400；错码注册 401；account/gateway/web healthy；`/register` 200。
- Σ1 ✉ SMTP 由「待填」转为「激活」（见 `credentials_manifest.md`）。

### 本轮踩坑（关键）

1. **键名**：`config.Load` 实读 `SMTP_USER`/`SMTP_PASS`（非 `SMTP_USERNAME`/`SMTP_PASSWORD`）。按真实键名写入。
2. **迁移漏建表**：`email_verification_challenges` 原被追加进已应用的 `0001` 迁移，prod 不重跑 0001 → 表缺失 → `start` 500。拆出独立 `0002_email_verification` 迁移修复，部署时前滚应用（version→2）。
3. **465 隐式 TLS**：`SMTPMailer` 原走 `net/smtp.SendMail`（STARTTLS），无法对接 Aliyun 465（SMTPS）。改为 465 直接 `tls.Dial` 隐式 TLS、其余端口保留 STARTTLS（生产实测 25 出向被封、80 明文、仅 465 可用）。
4. **未切 `ENV=prod`**：`SMTPMailer` 由 `SMTP_HOST` 存在即启用，与 `ENV` 解耦；无需为发信强切 prod 触发其它通道 fail-fast。
