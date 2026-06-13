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
