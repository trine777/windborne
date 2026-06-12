package admin

import (
	"context"
	"net/http"
	"sync"

	"github.com/windborne/backend/internal/shared/httpapi"
)

// overviewCatalogue is the fixed A6 query set (admin_console_spec §5).
// Keeping it a literal table makes the surface auditable and bounded.
type overviewQuery struct {
	Group string
	Name  string
	Query string
}

var overviewCatalogue = []overviewQuery{
	{"services", "up", `up`},
	{"http", "error_rate_5xx_15m", `sum by (service) (rate(http_requests_total{status_code=~"5.."}[15m]))`},
	{"http", "p99_latency_seconds_15m", `histogram_quantile(0.99, sum by (le, service) (rate(http_request_duration_seconds_bucket[15m])))`},
	{"business", "registrations_24h", `sum(increase(auth_registrations_total[24h]))`},
	{"business", "orders_placed_24h", `sum(increase(orders_placed_total[24h]))`},
	{"business", "orders_paid_24h", `sum(increase(orders_paid_total[24h]))`},
	{"business", "orders_fulfilled_24h", `sum(increase(orders_fulfilled_total[24h]))`},
	{"business", "payment_success_ratio_24h", `sum(increase(payments_settled_total[24h])) / sum(increase(payments_intent_created_total[24h]))`},
	{"forge", "jobs_by_status_24h", `sum by (status) (increase(forge_jobs_total[24h]))`},
	{"forge", "deepseek_tokens_24h", `sum by (direction) (increase(forge_deepseek_tokens_total[24h]))`},
	{"forge", "deepseek_cost_usd_24h", `sum(increase(forge_deepseek_cost_usd_total[24h]))`},
	{"forge", "token_gate_rejected_24h", `sum by (gate) (increase(forge_token_gate_rejected_total[24h]))`},
	{"events", "outbox_unsent_rows", `sum by (service) (outbox_unsent_rows)`},
	{"events", "dead_events_total", `sum by (service) (dead_events_total)`},
	{"llm_relay", "requests_by_key_code_1h", `sum by (key_idx, key_hash, code) (increase(relay_requests_total[1h]))`},
	{"llm_relay", "inflight", `sum by (key_idx, key_hash) (relay_inflight)`},
	{"llm_relay", "key_switches_1h", `sum(increase(relay_key_switch_total[1h]))`},
}

type overviewItem struct {
	Name    string       `json:"name"`
	Query   string       `json:"query"`
	Samples []PromSample `json:"samples,omitempty"`
	Error   string       `json:"error,omitempty"`
}

type overviewResponse struct {
	PrometheusOK bool                      `json:"prometheus_ok"`
	Groups       map[string][]overviewItem `json:"groups"`
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	resp := overviewResponse{Groups: map[string][]overviewItem{}}
	items := make([]overviewItem, len(overviewCatalogue))

	// Instant queries are independent; fan out with a small bound so a
	// slow Prometheus does not serialize into a 17x timeout.
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, q := range overviewCatalogue {
		wg.Add(1)
		go func(i int, q overviewQuery) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			items[i] = h.runQuery(r.Context(), q)
		}(i, q)
	}
	wg.Wait()

	for i, q := range overviewCatalogue {
		if items[i].Error == "" {
			resp.PrometheusOK = true
		}
		resp.Groups[q.Group] = append(resp.Groups[q.Group], items[i])
	}
	httpapi.JSON(w, http.StatusOK, resp)
}

func (h *Handler) runQuery(ctx context.Context, q overviewQuery) overviewItem {
	item := overviewItem{Name: q.Name, Query: q.Query}
	samples, err := h.prom.Query(ctx, q.Query)
	if err != nil {
		// Degrade per item (test compose runs without Prometheus); the
		// endpoint itself stays 200 so probes don't flap.
		item.Error = err.Error()
		return item
	}
	item.Samples = samples
	return item
}
