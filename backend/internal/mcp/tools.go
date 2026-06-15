package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/windborne/backend/internal/shared/pricing"
)

// NewTools builds the Windborne tool set over an authenticated client.
// materials_search is deliberately absent: /internal/materials/search
// is internal-network-only (api_spec §5.2) and the gateway never
// proxies /internal/** — there is no public retrieval surface to wrap.
func NewTools(client *Client) []Tool {
	return []Tool{
		{
			Name: "forge_submit",
			Description: "提交一个 nail 锻造订单(POST /v1/forge)。intent_brief 描述要锻造的能力(<=4000 字符);" +
				"返回 forge_id 与排队状态。计费: 每炉预留 500 credits(若账号有 free_forge_quota 则首炉免费)," +
				"成功扣除/失败退还。提交后用 forge_status 轮询进度。",
			InputSchema: schema(`{
				"type":"object",
				"properties":{
					"intent_brief":{"type":"string","description":"锻造意图(要做什么 nail),1..4000 字符"},
					"materials_ref":{"type":"string","description":"可选,原料引用"},
					"idempotency_key":{"type":"string","description":"可选,幂等键(UUID);重试同一订单时复用"}
				},
				"required":["intent_brief"]
			}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				var in struct {
					IntentBrief    string `json:"intent_brief"`
					MaterialsRef   string `json:"materials_ref"`
					IdempotencyKey string `json:"idempotency_key"`
				}
				if err := parseArgs(args, &in); err != nil {
					return "", err
				}
				if strings.TrimSpace(in.IntentBrief) == "" {
					return "", errors.New("intent_brief is required")
				}
				if n := len([]rune(in.IntentBrief)); n > intentMaxChars {
					return "", fmt.Errorf("intent_brief is %d chars, exceeding the %d-char gate (would be rejected as INTENT_TOO_LONG); shorten it", n, intentMaxChars)
				}
				res, err := client.SubmitForge(ctx, in.IntentBrief, in.MaterialsRef, in.IdempotencyKey)
				if err != nil {
					return "", err
				}
				return marshal(map[string]any{
					"forge_id": res.ForgeID,
					"status":   res.Status,
					"billing":  "500 credits reserved (or one free-forge quota consumed); committed on success, released on failure",
					"next":     "poll forge_status with this forge_id (typical run: 3-8 minutes)",
				})
			},
		},
		{
			Name: "forge_status",
			Description: "查询锻造进度(GET /v1/forge/:id): 状态(queued/forging/done/failed/rejected)、当前节点、" +
				"已完成节点、重锻轮次(fire<->earth)、token 消耗、完成 flags、验收状态;终态 done 时返回 skill_id。",
			InputSchema: schema(`{
				"type":"object",
				"properties":{"forge_id":{"type":"string","description":"forge_submit 返回的订单 id"}},
				"required":["forge_id"]
			}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				var in struct {
					ForgeID string `json:"forge_id"`
				}
				if err := parseArgs(args, &in); err != nil {
					return "", err
				}
				if strings.TrimSpace(in.ForgeID) == "" {
					return "", errors.New("forge_id is required")
				}
				job, err := client.ForgeJob(ctx, in.ForgeID)
				if err != nil {
					return "", err
				}
				return marshal(projectJob(job))
			},
		},
		{
			Name: "forge_result",
			Description: "锻造终态后取产物: 解析 skill_id -> 取 owner 签名下载 URL -> 把 nail_pack.zip 下载到本地," +
				"返回 {skill_id, signed_url, local_path, nail:{name,version}}。仅 status=done 的 forge 可用。",
			InputSchema: schema(`{
				"type":"object",
				"properties":{
					"forge_id":{"type":"string","description":"已完成的锻造订单 id"},
					"output_dir":{"type":"string","description":"可选,本地保存目录(默认系统临时目录下 windborne-nails/)"}
				},
				"required":["forge_id"]
			}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				var in struct {
					ForgeID   string `json:"forge_id"`
					OutputDir string `json:"output_dir"`
				}
				if err := parseArgs(args, &in); err != nil {
					return "", err
				}
				if strings.TrimSpace(in.ForgeID) == "" {
					return "", errors.New("forge_id is required")
				}
				job, err := client.ForgeJob(ctx, in.ForgeID)
				if err != nil {
					return "", err
				}
				status, _ := job["status"].(string)
				skillID, _ := job["skill_id"].(string)
				if status != "done" || skillID == "" {
					failReason, _ := job["fail_reason"].(string)
					return "", fmt.Errorf("forge %s is not retrievable yet: status=%s%s; %s",
						in.ForgeID, status, formatFailReason(failReason),
						nonTerminalAdvice(status))
				}
				signed, err := client.SkillArtifactURL(ctx, skillID)
				if err != nil {
					return "", err
				}
				data, err := client.FetchURL(ctx, signed.SignedURL)
				if err != nil {
					return "", fmt.Errorf("artifact download failed: %w", err)
				}
				dir := in.OutputDir
				if dir == "" {
					dir = filepath.Join(os.TempDir(), "windborne-nails")
				}
				if err := os.MkdirAll(dir, 0o755); err != nil {
					return "", fmt.Errorf("create output dir: %w", err)
				}
				localPath := filepath.Join(dir, fmt.Sprintf("nail_pack_%s.zip", in.ForgeID))
				if err := os.WriteFile(localPath, data, 0o644); err != nil {
					return "", fmt.Errorf("write artifact: %w", err)
				}
				out := map[string]any{
					"skill_id":   skillID,
					"signed_url": signed.SignedURL,
					"expires_at": signed.ExpiresAt,
					"local_path": localPath,
					"bytes":      len(data),
				}
				if pack, err := ParseNailPack(data); err == nil {
					out["nail"] = map[string]string{"name": pack.Name, "version": pack.Version}
				}
				return marshal(out)
			},
		},
		{
			Name: "nail_upgrade",
			Description: "升级一个已有 nail: 没有专门的升级端点,升级 = 解析旧 nail 包要点(manifest 锻造规格 + SKILL.md)," +
				"组装『保留既有能力 + 升级诉求』的新 intent_brief,提交一笔新锻造订单(正常计费 500 credits)。" +
				"旧包来源三选一: nail_path(本地 nail_pack.zip 路径) / skill_id(我锻的 nail,走 owner 下载) / " +
				"asset_ref(我买的 nail 包,走权益下载)。返回新 forge_id,之后用 forge_status 轮询。",
			InputSchema: schema(`{
				"type":"object",
				"properties":{
					"upgrade_brief":{"type":"string","description":"升级诉求: 要加什么能力/改什么行为"},
					"nail_path":{"type":"string","description":"本地 nail_pack.zip 路径(三选一)"},
					"skill_id":{"type":"string","description":"自己锻出的 skill id(三选一)"},
					"asset_ref":{"type":"string","description":"已购 nail 包的 asset_ref(三选一)"},
					"idempotency_key":{"type":"string","description":"可选幂等键"}
				},
				"required":["upgrade_brief"]
			}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				var in struct {
					UpgradeBrief   string `json:"upgrade_brief"`
					NailPath       string `json:"nail_path"`
					SkillID        string `json:"skill_id"`
					AssetRef       string `json:"asset_ref"`
					IdempotencyKey string `json:"idempotency_key"`
				}
				if err := parseArgs(args, &in); err != nil {
					return "", err
				}
				if strings.TrimSpace(in.UpgradeBrief) == "" {
					return "", errors.New("upgrade_brief is required")
				}
				sources := 0
				for _, s := range []string{in.NailPath, in.SkillID, in.AssetRef} {
					if strings.TrimSpace(s) != "" {
						sources++
					}
				}
				if sources != 1 {
					return "", errors.New("exactly one of nail_path / skill_id / asset_ref is required")
				}
				data, err := loadPackBytes(ctx, client, in.NailPath, in.SkillID, in.AssetRef)
				if err != nil {
					return "", err
				}
				pack, err := ParseNailPack(data)
				if err != nil {
					return "", err
				}
				brief, err := BuildUpgradeBrief(pack, in.UpgradeBrief)
				if err != nil {
					return "", err
				}
				res, err := client.SubmitForge(ctx, brief, "", in.IdempotencyKey)
				if err != nil {
					return "", err
				}
				return marshal(map[string]any{
					"forge_id":      res.ForgeID,
					"status":        res.Status,
					"upgraded_from": map[string]string{"name": pack.Name, "version": pack.Version, "forge_id": pack.ForgeID},
					"intent_brief":  brief,
					"billing":       "this is a NEW forge order: 500 credits reserved (or free quota)",
					"next":          "poll forge_status, then forge_result to download the upgraded pack",
				})
			},
		},
		{
			Name: "wallet_balance",
			Description: "查询钱包余额(GET /me/wallet): balance/reserved/available/free_forge_quota。" +
				"锻造前自查: available >= 500 或 free_forge_quota > 0 才能成功提交。",
			InputSchema: schema(`{"type":"object","properties":{}}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				wallet, err := client.Wallet(ctx)
				if err != nil {
					return "", err
				}
				wallet["forge_cost_note"] = "one forge reserves 500 credits (free_forge_quota grants a free run)"
				return marshal(wallet)
			},
		},
		{
			Name: "account_audit",
			Description: "全链路数据审计(只读): 核心不变量 钱包 balance == 信用账本 Σ(delta);" +
				"另报 reserved/available、按 reason 汇总账本、forge 作业 done/failed 计数、资产库权益数。" +
				"返回 consistent 与逐项明细,用于确认链上数据一致(锻造/计费/权益)。",
			InputSchema: schema(`{"type":"object","properties":{}}`),
			Handler: func(ctx context.Context, args json.RawMessage) (string, error) {
				wallet, err := client.Wallet(ctx)
				if err != nil {
					return "", err
				}
				ledger, err := client.ListItems(ctx, "/me/wallet/ledger")
				if err != nil {
					return "", err
				}
				var sum int64
				byReason := map[string]int64{}
				for _, e := range ledger {
					d := toInt64(e["delta"])
					sum += d
					if rs, ok := e["reason"].(string); ok {
						byReason[rs] += d
					}
				}
				balance := toInt64(wallet["balance"])
				matches := balance == sum
				forges, _ := client.ListItems(ctx, "/me/forge-jobs")
				library, _ := client.ListItems(ctx, "/me/library")
				done, failed := 0, 0
				for _, j := range forges {
					switch j["status"] {
					case "done":
						done++
					case "failed", "rejected":
						failed++
					}
				}
				// Recharge discount reconciliation (cross-service: commerce order
				// RMB -> account ledger credits). balance==Σdelta alone CANNOT
				// catch a discount miscalc -- a wrong grant makes both the delta
				// and the balance wrong together. Re-derive each recharge's credits
				// from its order amount via the authoritative ladder and compare.
				orders, _ := client.ListItems(ctx, "/me/orders")
				reconciled, manualGrants, mismatches := reconcileRecharges(ledger, orders)
				return marshal(map[string]any{
					"invariant":                  "balance==Σledger.delta AND recharge.credits==ladder(order.rmb)",
					"wallet_balance":             balance,
					"ledger_sum_delta":           sum,
					"balance_matches_ledger":     matches,
					"reserved":                   wallet["reserved"],
					"available":                  wallet["available"],
					"ledger_entry_count":         len(ledger),
					"ledger_by_reason":           byReason,
					"forges_done":                done,
					"forges_failed":              failed,
					"library_assets":             len(library),
					"recharge_reconciled":        reconciled,
					"recharge_manual_grants":     manualGrants,
					"recharge_discount_mismatch": mismatches,
					"consistent":                 matches && len(mismatches) == 0,
				})
			},
		},
	}
}

// reconcileRecharges cross-checks every recharge ledger entry against its
// commerce order via the authoritative discount ladder: granted credits must
// equal pricing.CreditsForAmountRMB(order.amount). Entries whose ref_no is not
// an order (operator/manual grants) are counted separately, not reconciled.
// This is what balance==Σdelta cannot catch: a discount miscalc corrupts the
// delta and the balance together, so only re-deriving from the order RMB
// surfaces it.
func reconcileRecharges(ledger, orders []map[string]any) (reconciled, manual int, mismatches []map[string]any) {
	orderAmt := map[string]string{}
	for _, o := range orders {
		no, _ := o["order_no"].(string)
		amt, _ := o["amount"].(string)
		if no != "" && amt != "" {
			orderAmt[no] = amt
		}
	}
	mismatches = []map[string]any{}
	for _, e := range ledger {
		if e["reason"] != "recharge" {
			continue
		}
		ref, _ := e["ref_no"].(string)
		amt, ok := orderAmt[ref]
		if !ok {
			manual++ // operator/manual credit grant, no order to reconcile against
			continue
		}
		want, err := pricing.CreditsForAmountRMB(amt)
		if err != nil {
			continue
		}
		if got := toInt64(e["delta"]); got != want {
			mismatches = append(mismatches, map[string]any{
				"ref_no": ref, "order_rmb": amt, "granted": got, "expected_by_ladder": want,
			})
		} else {
			reconciled++
		}
	}
	return reconciled, manual, mismatches
}

// toInt64 coerces a JSON-decoded number (float64/json.Number) to int64.
func toInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		return 0
	}
}

func loadPackBytes(ctx context.Context, client *Client, nailPath, skillID, assetRef string) ([]byte, error) {
	switch {
	case nailPath != "":
		data, err := os.ReadFile(nailPath)
		if err != nil {
			return nil, fmt.Errorf("read nail_path: %w", err)
		}
		return data, nil
	case skillID != "":
		signed, err := client.SkillArtifactURL(ctx, skillID)
		if err != nil {
			return nil, err
		}
		return client.FetchURL(ctx, signed.SignedURL)
	default:
		signed, err := client.AssetDownloadURL(ctx, assetRef)
		if err != nil {
			return nil, err
		}
		return client.FetchURL(ctx, signed.SignedURL)
	}
}

// projectJob digests the JobView into the fields an agent acts on.
func projectJob(job map[string]any) map[string]any {
	out := map[string]any{
		"forge_id":         job["id"],
		"status":           job["status"],
		"acceptance_state": job["acceptance_state"],
	}
	for _, key := range []string{"phase", "skill_id", "fail_reason", "flags", "estimated_wait"} {
		if v, ok := job[key]; ok && v != nil {
			out[key] = v
		}
	}
	if progress, ok := job["progress"].(map[string]any); ok {
		out["current_node"] = progress["current_node"]
		out["reforge_round"] = progress["reforge_round"]
		out["tokens_spent"] = progress["tokens_spent"]
		if nodes, ok := progress["nodes_done"].([]any); ok {
			done := make([]any, 0, len(nodes))
			for _, n := range nodes {
				if m, ok := n.(map[string]any); ok {
					done = append(done, m["node"])
				}
			}
			out["nodes_done"] = done
		}
	}
	status, _ := job["status"].(string)
	switch status {
	case "done":
		out["next"] = "call forge_result to download the nail package"
	case "failed", "rejected":
		failReason, _ := job["fail_reason"].(string)
		out["explain"] = strings.TrimPrefix(formatFailReason(failReason), ", ")
	default:
		out["next"] = "still running: poll again in ~10s"
	}
	return out
}

func nonTerminalAdvice(status string) string {
	switch status {
	case "failed", "rejected":
		return "the forge ended without a deliverable; billing was released. Submit a new forge_submit (adjust the intent per fail_reason)"
	default:
		return "keep polling forge_status until status=done"
	}
}

// formatFailReason translates the pipeline fail_reason closed set into
// agent-actionable text.
func formatFailReason(reason string) string {
	if reason == "" {
		return ""
	}
	explain := map[string]string{
		"insufficient_materials": "confirm 节点驳回: 原料场缺该领域关键质源,缺口已自动登记补矿工单;换个领域或等站主补矿后重试",
		"plan_rejected":          "confirm 节点驳回: 锻造计划未通过监理,通常 intent 含糊或自相矛盾;改写 intent_brief 后重试",
		"escalate_abort":         "重锻轮次耗尽(fire<->earth 审查多轮未过): intent 可能过于复杂,拆小或细化验收口径后重试",
		"ttl_release":            "锻造超时被看门狗释放,费用已退;直接重试",
		"flags_incomplete":       "完成 flags 不齐,计费拒绝 commit 并退费;属系统侧异常,重试或报站主",
		"wind_failed":            "wind 节点(意图澄清)失败;重试,若复现请精简 intent_brief",
		"confirm_failed":         "confirm 节点失败;重试",
		"fire_failed":            "fire 节点(锻造主笔)失败;重试",
		"earth_failed":           "earth 节点(审查)失败;重试",
		"artifact_upload_failed": "产物上传对象存储失败;重试,复现则报站主",
	}
	if msg, ok := explain[reason]; ok {
		return fmt.Sprintf(", fail_reason=%s (%s)", reason, msg)
	}
	return fmt.Sprintf(", fail_reason=%s", reason)
}

// toolErrorText renders an error as the structured JSON the calling
// agent receives in the isError result.
func toolErrorText(err error) string {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		out := map[string]any{
			"error_code":  apiErr.Code,
			"http_status": apiErr.HTTPStatus,
			"message":     apiErr.Message,
		}
		if advice, ok := apiErrorAdvice[apiErr.Code]; ok {
			out["advice"] = advice
		}
		text, _ := json.MarshalIndent(out, "", "  ")
		return string(text)
	}
	text, _ := json.MarshalIndent(map[string]any{"error": err.Error()}, "", "  ")
	return string(text)
}

// apiErrorAdvice maps the api_spec §0.1 closed set to what the agent
// should do next.
var apiErrorAdvice = map[string]string{
	"ErrInsufficient":        "credits 余额不足(单炉 500): 用 wallet_balance 自查;充值需站主侧购买 credits_pack,MCP 不代购",
	"ErrTokenBudgetExceeded": "intent 估算 token 超锻造预算,零计费: 精简 intent_brief 后重新提交",
	"ValidationError":        "请求形态不合法: 检查 intent_brief 非空且 <=4000 字符",
	"TooManyActiveSessions":  "并发锻造数达上限: 等现有 forge 终态(forge_status 轮询)后再提交",
	"ForgeQueueSaturated":    "锻造队列饱和(503): 稍后重试",
	"AuthFailed":             "认证失败: 检查 WINDBORNE_PROVIDER_UID/WINDBORNE_PASSWORD(或 WINDBORNE_JWT 是否过期)",
	"ErrNotFound":            "资源不存在或不属于当前账号: 核对 id",
	"SkillNotOwned":          "该 skill 不属于当前账号: owner 下载只能取自己锻的 nail;已购包请用 asset_ref",
	"AssetNotEntitled":       "无该资产权益: 该 asset_ref 未购买,或换用 skill_id(自己锻的)",
	"DownloadPending":        "权益发放在途(202): 几秒后重试同一调用",
	"RateLimited":            "网关限流(100 req/min/IP): 降低轮询频率后重试",
}

func schema(s string) json.RawMessage { return json.RawMessage(s) }

func parseArgs(args json.RawMessage, into any) error {
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	if err := json.Unmarshal(args, into); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

func marshal(v any) (string, error) {
	text, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(text), nil
}
