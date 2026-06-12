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
	Idx           int                `json:"idx"`
	Hash          string             `json:"hash"`
	Tail4         string             `json:"tail4"`
	Inflight      *float64           `json:"inflight,omitempty"`
	Requests1h    map[string]float64 `json:"requests_1h,omitempty"`
	LastErrorCode string             `json:"last_error_code,omitempty"`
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
	// when Prometheus is unreachable (config view stays useful). Match on
	// idx+hash, not idx alone: if DEEPSEEK_KEYS order changes before a
	// worker restart, stale Prometheus series must not be shown on the
	// wrong configured key.
	keyMetricID := func(idx int, hash string) string {
		return strconv.Itoa(idx) + "|" + hash
	}
	metricID := func(s PromSample) (string, bool) {
		idx, err := strconv.Atoi(s.Labels["key_idx"])
		if err != nil {
			return "", false
		}
		hash := s.Labels["key_hash"]
		if hash == "" {
			return "", false
		}
		return keyMetricID(idx, hash), true
	}
	keyIndex := make(map[string]int, len(resp.Keys))
	for i, key := range resp.Keys {
		keyIndex[keyMetricID(key.Idx, key.Hash)] = i
	}
	byKey := func(samples []PromSample) map[string]PromSample {
		out := make(map[string]PromSample, len(samples))
		for _, s := range samples {
			if id, ok := metricID(s); ok {
				out[id] = s
			}
		}
		return out
	}
	if inflight, err := h.prom.Query(r.Context(), `sum by (key_idx, key_hash) (relay_inflight)`); err == nil {
		resp.PrometheusOK = true
		for id, s := range byKey(inflight) {
			if idx, ok := keyIndex[id]; ok {
				v := s.Value
				resp.Keys[idx].Inflight = &v
			}
		}
	}
	if reqs, err := h.prom.Query(r.Context(), `sum by (key_idx, key_hash, code) (increase(relay_requests_total[1h]))`); err == nil {
		resp.PrometheusOK = true
		for _, s := range reqs {
			id, ok := metricID(s)
			if !ok {
				continue
			}
			idx, ok := keyIndex[id]
			if !ok {
				continue
			}
			key := &resp.Keys[idx]
			if key.Requests1h == nil {
				key.Requests1h = map[string]float64{}
			}
			code := s.Labels["code"]
			key.Requests1h[code] += s.Value
			if s.Value > 0 && isRelayErrorCode(code) &&
				(key.LastErrorCode == "" || relayErrorPriority(code) > relayErrorPriority(key.LastErrorCode)) {
				key.LastErrorCode = code
			}
		}
	}

	httpapi.JSON(w, http.StatusOK, resp)
}

func isRelayErrorCode(code string) bool {
	return code != "" && code != "ok" && code != "200"
}

func relayErrorPriority(code string) int {
	switch code {
	case "401", "402":
		return 50
	case "429":
		return 40
	case "network":
		return 30
	}
	if len(code) == 3 && code[0] == '5' {
		return 35
	}
	if len(code) == 3 && code[0] == '4' {
		return 20
	}
	return 10
}
