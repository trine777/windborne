#!/usr/bin/env bash
# 制备 ¥5000 nail_pack 实物（PRICING_AND_BILLING §5 · O11 站主离线制备）。
#
# 包定位：独立工坊理论（认知原子论 md 文档集）——一次性买断的内容商品，
# 不是软件服务（✅站主澄清 2026-06-12）。
#
# IP 边界硬规则（PRICING §5 / NailForge/CLAUDE.md）：
#   入包  = theory/ 方法论 md（认知原子论、工坊蓝图、操作手册 · 市场化公开）
#   绝不入包 = theory_formal/（私有形式化理论）、warehouse/（私有生产资产 nail 文件）
#
# 用法: scripts/build_nail_pack.sh [NailForge根目录] [输出tar.gz]
set -euo pipefail

SRC="${1:-/Users/trine/windborneos/NailForge}"
OUT="${2:-$(dirname "$0")/../deploy/artifacts/workshop-theory-pack-v1.tar.gz}"
THEORY="$SRC/theory"

[ -d "$THEORY" ] || { echo "找不到 theory/: $THEORY" >&2; exit 1; }

STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
PKG="$STAGE/workshop-theory-pack"
mkdir -p "$PKG"

# 只收 theory/ 下的 .md（theory_formal/ 与 warehouse/ 在 theory/ 之外，天然排除；
# 双保险：路径含 theory_formal|warehouse 一律跳过）
COUNT=0
while IFS= read -r f; do
  case "$f" in
    *theory_formal*|*warehouse*) continue ;;
  esac
  rel="${f#"$THEORY"/}"
  mkdir -p "$PKG/$(dirname "$rel")"
  cp "$f" "$PKG/$rel"
  COUNT=$((COUNT + 1))
done < <(find "$THEORY" -name '*.md' -type f | sort)

[ "$COUNT" -gt 0 ] || { echo "theory/ 下没有 md，拒绝出空包" >&2; exit 1; }

# manifest.json（商品页内容物清单承诺：认知原子论文档集 + manifest.json）
python3 - "$PKG" "$COUNT" <<'PY'
import json, os, sys, datetime
pkg, count = sys.argv[1], int(sys.argv[2])
files = sorted(
    os.path.relpath(os.path.join(r, f), pkg)
    for r, _, fs in os.walk(pkg) for f in fs if f.endswith(".md")
)
manifest = {
    "name": "workshop-theory-pack",
    "title": "成套钉装文件包 · 独立工坊理论（认知原子论文档集）",
    "version": "v1",
    "kind": "one_time_purchase_content",
    "license": "买断自用，载入自己的 agent 无限用；不得转售分发",
    "built_at": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    "file_count": count,
    "files": files,
}
with open(os.path.join(pkg, "manifest.json"), "w", encoding="utf-8") as fh:
    json.dump(manifest, fh, ensure_ascii=False, indent=2)
PY

mkdir -p "$(dirname "$OUT")"
tar -czf "$OUT" -C "$STAGE" workshop-theory-pack
echo "打包完成: $OUT （md $COUNT 份 + manifest.json，$(du -h "$OUT" | cut -f1 | tr -d ' ')）"
