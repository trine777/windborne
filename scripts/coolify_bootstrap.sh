#!/usr/bin/env bash
# Coolify 控制面一键引导(在 Linux 生产机 / 独立控制面小机上以 root 运行)。
# 它只做"装平台"这一步;装完后照 deploy/coolify/README.md 在 Web UI 里
# 接入仓库、贴 env、设域名、起 prod/staging 两个 Environment。
#
# 用法(在 VPS 上):
#   sudo bash scripts/coolify_bootstrap.sh
# 或远程一条命令(在你本机,占用你手里的 SSH 私钥):
#   ssh ops@<PROD_HOST> 'sudo bash -s' < scripts/coolify_bootstrap.sh
#
# 设计纪律:幂等、可重跑;不动现有 windborne 容器/卷;4C8G 机型强制配 swap
# (vps_purchase_guide §1.1:4G swap 必配),内存吃紧时把本脚本改装到独立小机,
# 再在 UI 里把正式 VPS 作为 remote server 纳管(README §B 方案二)。
set -euo pipefail

log() { printf '\n\033[1;36m== %s\033[0m\n' "$*"; }
warn() { printf '\033[1;33m! %s\033[0m\n' "$*" >&2; }
die() { printf '\033[1;31mx %s\033[0m\n' "$*" >&2; exit 1; }

[ "$(id -u)" = "0" ] || die "请以 root 运行(sudo bash $0)"
[ "$(uname -s)" = "Linux" ] || die "Coolify 仅支持 Linux 宿主;macOS 请装到 VPS/小机上"

log "1/4 探测 Docker"
if command -v docker >/dev/null 2>&1; then
  echo "docker 已存在:$(docker --version)"
else
  warn "docker 缺失 —— Coolify 安装脚本会自行安装 docker,继续"
fi

log "2/4 确保 swap(4C8G 机型守内存:prod + staging + 构建 + 控制面叠加)"
SWAP_KB=$(awk '/SwapTotal/{print $2}' /proc/meminfo 2>/dev/null || echo 0)
if [ "${SWAP_KB:-0}" -lt 2000000 ]; then
  if [ ! -f /swapfile ]; then
    echo "创建 4G /swapfile ..."
    fallocate -l 4G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=4096
    chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile
    grep -q '/swapfile' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
    echo "swap 已启用"
  else
    swapon /swapfile 2>/dev/null || true
  fi
else
  echo "swap 充足($((SWAP_KB/1024))MB),跳过"
fi

log "3/4 端口守卫(防误装到活的正式机:Coolify 的 Traefik 要占 80/443)"
# 已上线的 windborne(Caddy)或 BTCPay 正占着 80/443 —— 在这种机器上装 Coolify,
# Traefik 会与现网抢端口,可能弄停服务。所以占用即拒绝,除非显式 COOLIFY_FORCE=1。
if ss -ltn 2>/dev/null | grep -qE ':(80|443)\b'; then
  warn "检测到 80/443 已被占用(疑似活的正式栈 Caddy / BTCPay)。"
  warn "Coolify 的 Traefik 需要 80/443;在活机上装会抢端口、可能停现网。"
  warn "正确做法:把 Coolify 装到**全新的绿色机**(蓝绿迁移,见 README §G),"
  warn "或确认本机可让出 80/443 后,带 COOLIFY_FORCE=1 重跑本脚本。"
  [ "${COOLIFY_FORCE:-0}" = "1" ] || die "拒绝在占用 80/443 的机器上安装(防停现网)"
  warn "COOLIFY_FORCE=1 已设,继续(你已确认本机可让出 80/443)"
else
  echo "80/443 空闲,可安全安装"
fi

log "4/5 安装 Coolify(官方脚本;幂等,重跑即升级)"
# 官方安装器:装 docker(如缺)+ 起 Coolify 控制面(自带 Postgres/Redis/Traefik)。
# 默认 UI 端口 8000;Traefik 接管 80/443 做后续应用入口。
curl -fsSL https://cdn.coollabs.io/coolify/install.sh -o /tmp/coolify-install.sh \
  || die "下载 Coolify 安装器失败(检查出网 / DNS)"
bash /tmp/coolify-install.sh

log "5/5 完成 —— 下一步在浏览器里做(README §C 接入清单)"
IP=$(hostname -I 2>/dev/null | awk '{print $1}')
cat <<EOF

Coolify 控制面已就绪。接下来(deploy/coolify/README.md 有逐条截图级说明):

  1) 打开  http://${IP:-<本机IP>}:8000  → 创建管理员账号(首个注册者即 owner)
  2) Settings → 绑定你的 GitHub(GitHub App)→ 授权 windborne 仓库
  3) + New → Project "windborne" → 两个 Environment:production / staging
  4) production 环境:
       Resource → Docker Compose → 选仓库 + deploy/docker-compose.yml
       Environment Variables → 粘贴 .env(正式密钥;不进 git,Coolify 存)
       Domains → windborneos.com(front-proxy/web 服务)
  5) staging 环境:同上,env 贴 .env.staging,Domain = staging.windborneos.com
  6) Deploy → 看构建/健康日志全程可视化;PR 自动 preview;回滚一键
  7) Cloudflare:DNS 橙云指向本机;Traefik 自动签 Let's Encrypt(或用 CF Origin 证书)

注意:Caddy front-proxy 保留在内网(Accept 头分流是其专有逻辑),Traefik 按域名
路由到它;detail 见 README §D。现有 release.sh 金线闸保留为部署后健康门 / 破窗回退。
EOF
