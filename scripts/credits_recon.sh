#!/usr/bin/env bash
# 资金/积分旁路核验（read-only 对账器，主交易路径之外的独立验证）。
#
# 不变量（出处：PRICING_AND_BILLING §1/§3、account_wallet DDL、forge_order_loop_spec §8）：
#   I1 账本守恒   wallets.balance == Σ credit_ledger.delta（逐账户）
#   I2 预留守恒   wallets.reserved == Σ reservations(held, kind=paid).amount
#   I3 充值对账   credits_pack 订单(paid/fulfilled, 超宽限期) ↔ recharge 账本行一一对应，
#                 credits 数额符合折扣表（¥100→10,000 / ¥600→75,000 / ¥1000→153,846）
#   I4 扣费对账   reservations(committed, kind=paid) ↔ forge_commit 账本行（ref_no 同、额=−delta）；
#                 done 炉次 reservation 必须 committed，failed/rejected 不得 committed
#   I5 预留滞留   held 且 expires_at 已过 → sweep 失职（容忍宽限期内）
#   I6 守恒底线   balance>=0、reserved<=balance（防绕过应用直改库）
#
# 用法: scripts/credits_recon.sh [postgres容器名] [宽限分钟]
#   默认容器 windborne-test-postgres-1，宽限 5 分钟（吸收 paid→入账 的异步窗口）。
# 退出码: 0 全部 OK / 1 有 MISMATCH。
set -uo pipefail

PG="${1:-windborne-test-postgres-1}"
GRACE_MIN="${2:-5}"
FAIL=0

q() { # q <db> <sql> -> tab 分隔行
  docker exec "$PG" psql -U postgres -d "$1" -tAF $'\t' -c "$2"
}

check() { # check <名> <明细行数>（0 = OK）
  local name="$1" bad="$2" detail="${3:-}"
  if [ "$bad" = "0" ]; then
    echo "CHECK $name: OK"
  else
    echo "CHECK $name: MISMATCH ($bad 行)"
    [ -n "$detail" ] && echo "$detail" | sed 's/^/    /'
    FAIL=1
  fi
}

echo "== credits recon @ $(date '+%F %T') container=$PG grace=${GRACE_MIN}m =="

# I1 账本守恒
D=$(q account_db "
  SELECT w.account_id, w.balance, COALESCE(l.s,0) AS ledger_sum
  FROM wallets w
  LEFT JOIN (SELECT account_id, SUM(delta) s FROM credit_ledger GROUP BY 1) l USING (account_id)
  WHERE w.balance <> COALESCE(l.s,0)")
check "I1 balance==Σledger" "$(echo -n "$D" | grep -c . || true)" "$D"

# I2 预留守恒
D=$(q account_db "
  SELECT w.account_id, w.reserved, COALESCE(r.s,0) AS held_sum
  FROM wallets w
  LEFT JOIN (SELECT account_id, SUM(amount) s FROM reservations
             WHERE state='held' AND kind='paid' GROUP BY 1) r USING (account_id)
  WHERE w.reserved <> COALESCE(r.s,0)")
check "I2 reserved==Σheld(paid)" "$(echo -n "$D" | grep -c . || true)" "$D"

# I3a 已支付充值单（超宽限期）必有 recharge 账本行；金额符合折扣表
ORDERS=$(q commerce_db "
  SELECT order_no, account_id, amount::numeric(38,2)
  FROM orders
  WHERE kind='credits_pack' AND status IN ('paid','fulfilled')
    AND updated_at < now() - interval '${GRACE_MIN} minutes'")
BAD3A=""
while IFS=$'\t' read -r ono acct amt; do
  [ -z "$ono" ] && continue
  expect=$(python3 -c "
amt=float('$amt')
d = 1.0 if amt < 600 else (0.8 if amt < 1000 else 0.65)
print(int(amt*100/d))")
  got=$(q account_db "SELECT COALESCE(SUM(delta),-1) FROM credit_ledger
                      WHERE reason='recharge' AND ref_no='$ono' AND account_id='$acct'")
  [ "$got" = "$expect" ] || BAD3A="${BAD3A}${ono} amt=${amt} expect=${expect} ledger=${got}"$'\n'
done <<< "$ORDERS"
check "I3a 充值单→账本(折扣表核额)" "$(echo -n "$BAD3A" | grep -c . || true)" "$BAD3A"

# I3b 反向：每条 recharge 账本行必有已支付订单
D=""
while IFS=$'\t' read -r ref acct delta; do
  [ -z "$ref" ] && continue
  st=$(q commerce_db "SELECT status FROM orders WHERE order_no='$ref' AND account_id='$acct'")
  case "$st" in paid|fulfilled) ;; *) D="${D}${ref} delta=${delta} order_status=${st:-missing}"$'\n';; esac
done <<< "$(q account_db "SELECT ref_no, account_id, delta FROM credit_ledger WHERE reason='recharge'")"
check "I3b 账本→充值单" "$(echo -n "$D" | grep -c . || true)" "$D"

# I4a committed(paid) 预留 ↔ forge_commit 账本行（同 ref，额=−delta）
D=$(q account_db "
  SELECT r.ref_no, r.amount, COALESCE(-l.delta, -1) AS committed
  FROM reservations r
  LEFT JOIN credit_ledger l
    ON l.account_id=r.account_id AND l.ref_no=r.ref_no AND l.reason='forge_commit'
  WHERE r.state='committed' AND r.kind='paid' AND (l.delta IS NULL OR -l.delta <> r.amount)")
check "I4a committed预留↔forge_commit" "$(echo -n "$D" | grep -c . || true)" "$D"

# I4b 跨库：done 炉次预留必须 committed；failed/rejected 不得 committed
D=""
while IFS=$'\t' read -r jid status; do
  [ -z "$jid" ] && continue
  st=$(q account_db "SELECT state||'/'||kind FROM reservations WHERE ref_no='$jid'")
  case "$status:$st" in
    done:committed/*|done:released/free) ;;  # free 首锻不留 committed 也合法（quota 路径）
    done:*) D="${D}job=${jid} done 但预留=${st:-missing}"$'\n' ;;
    *:committed/*) D="${D}job=${jid} ${status} 但预留 committed（多扣）"$'\n' ;;
    *) ;;
  esac
done <<< "$(q forge_db "SELECT id, status FROM forge_jobs
                        WHERE status IN ('done','failed','rejected')
                          AND updated_at < now() - interval '${GRACE_MIN} minutes'")"
check "I4b 炉次终态↔预留状态" "$(echo -n "$D" | grep -c . || true)" "$D"

# I5 预留滞留（held 超 TTL + 宽限仍未 sweep）
D=$(q account_db "
  SELECT id, account_id, amount, expires_at FROM reservations
  WHERE state='held' AND expires_at < now() - interval '${GRACE_MIN} minutes'")
check "I5 held滞留" "$(echo -n "$D" | grep -c . || true)" "$D"

# I6 守恒底线（防直改库；DB CHECK 同义，再核一遍）
D=$(q account_db "SELECT account_id, balance, reserved FROM wallets
                  WHERE balance < 0 OR reserved < 0 OR reserved > balance")
check "I6 balance/reserved底线" "$(echo -n "$D" | grep -c . || true)" "$D"

echo "== RESULT: $([ $FAIL -eq 0 ] && echo ALL OK || echo MISMATCH FOUND) =="
exit $FAIL
