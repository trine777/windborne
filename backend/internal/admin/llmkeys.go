package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"

	"github.com/windborne/backend/internal/shared/httpapi"
)

// llmKeyView is the masked A5 row: pool index, the same SHA-256 4-byte
// prefix the forge-worker relay uses as its metric label, and the last
// four characters. Key material never leaves the process
// (observability_spec PII red line #5).
type llmKeyView struct {
	Idx         int                `json:"idx"`
	Hash        string             `json:"hash"`
	Tail4       string             `json:"tail4"`
	Inflight    *float64           `json:"inflight,omitempty"`
	Requests1h  map[string]float64 `json:"requests_1h,omitempty"`
}

type llmKeysResponse struct {
	BaseURL           string       `json:"base_url"`
	Model             string       `json:"model"`
	MaxInflightPerKey int          `json:"max_inflight_per_key"`
	Keys              []llmKeyView `json:"keys"`
	PrometheusOK      bool         `json:"prometheus_ok"`
}

func maskTail(key string) string {
	if len(key) < 8 {
		return "****"
	}
	return key[len(key)-4:]
}

func (h *Handler) llmKeys(w http.ResponseWriter, r *http.Request) {
	resp := llmKeysResponse{
		BaseURL:           h.cfg.DeepSeekBaseURL,
		Model:             h.cfg.DeepSeekModel,
		MaxInflightPerKey: h.cfg.RelayMaxInflightPerKey,
		Keys:              make([]llmKeyView, 0, len(h.cfg.DeepSeekKeys)),
	}
	for i, key := range h.cfg.DeepSeekKeys {
		sum := sha256.Sum256([]byte(key))
		resp.Keys = append(resp.Keys, llmKeyView{
			Idx:   i,
			Hash:  hex.EncodeToString(sum[:4]),
			Tail4: maskTail(key),
		})
	}

	// Live enrichment from the relay metric series; degrade silently
	// when Prometheus is unreachable (config view stays useful).
	byIdx := func(samples []PromSample) map[int]PromSample {
		out := make(map[int]PromSample, len(samples))
		for _, s := range samples {
			idx, err := strconv.Atoi(s.Labels["key_idx"])
			if err == nil {
				out[idx] = s
			}
		}
		return out
	}
	if inflight, err := h.prom.Query(r.Context(), `sum by (key_idx) (relay_inflight)`); err == nil {
		resp.PrometheusOK = true
		for idx, s := range byIdx(inflight) {
			if idx >= 0 && idx < len(resp.Keys) {
				v := s.Value
				resp.Keys[idx].Inflight = &v
			}
		}
	}
	if reqs, err := h.prom.Query(r.Context(), `sum by (key_idx, code) (increase(relay_requests_total[1h]))`); err == nil {
		resp.PrometheusOK = true
		for _, s := range reqs {
			idx, convErr := strconv.Atoi(s.Labels["key_idx"])
			if convErr != nil || idx < 0 || idx >= len(resp.Keys) {
				continue
			}
			if resp.Keys[idx].Requests1h == nil {
				resp.Keys[idx].Requests1h = map[string]float64{}
			}
			resp.Keys[idx].Requests1h[s.Labels["code"]] += s.Value
		}
	}

	httpapi.JSON(w, http.StatusOK, resp)
}
