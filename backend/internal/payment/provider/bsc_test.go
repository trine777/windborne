package provider

import (
	"context"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFormatUnits18Decimals(t *testing.T) {
	cases := []struct {
		wei  string
		want string
	}{
		// 1 USDT in 18-decimal raw units.
		{"1000000000000000000", "1.000000000000000000"},
		// 100.000001 USDT (a δ=1 expected amount) — must survive exactly.
		{"100000001000000000000", "100.000001000000000000"},
		// 1 wei: far below 6dp but representable without loss at 18dp.
		{"1", "0.000000000000000001"},
		{"0", "0.000000000000000000"},
	}
	for _, c := range cases {
		v, ok := new(big.Int).SetString(c.wei, 10)
		if !ok {
			t.Fatalf("bad case %q", c.wei)
		}
		if got := FormatUnits(v, BSCUSDTDecimals); got != c.want {
			t.Fatalf("FormatUnits(%s) = %s, want %s", c.wei, got, c.want)
		}
	}
}

func TestAddressTopicRoundTrip(t *testing.T) {
	addr := "0xAbCd000000000000000000000000000000001234"
	topic := addressTopic(addr)
	if len(topic) != 2+64 {
		t.Fatalf("topic %q has wrong length", topic)
	}
	if got := topicAddress(topic); got != strings.ToLower(addr) {
		t.Fatalf("topicAddress = %s, want %s", got, strings.ToLower(addr))
	}
}

// rpcFixture serves a scripted JSON-RPC endpoint and records requests.
type rpcFixture struct {
	t        *testing.T
	tip      string
	logs     []map[string]any
	getLogsN int
	ranges   [][2]string
	topics   []any
}

func (f *rpcFixture) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Method string           `json:"method"`
		Params []map[string]any `json:"params"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		f.t.Fatalf("bad rpc body: %v", err)
	}
	var result any
	switch req.Method {
	case "eth_blockNumber":
		result = f.tip
	case "eth_getLogs":
		f.getLogsN++
		filter := req.Params[0]
		f.ranges = append(f.ranges, [2]string{filter["fromBlock"].(string), filter["toBlock"].(string)})
		f.topics = filter["topics"].([]any)
		result = f.logs
	default:
		f.t.Fatalf("unexpected method %s", req.Method)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
}

func TestBSCBlockNumberAndGetLogsParsing(t *testing.T) {
	to := "0x1111111111111111111111111111111111111111"
	// 100.000001 USDT in 18-decimal raw units.
	value, _ := new(big.Int).SetString("100000001000000000000", 10)
	fix := &rpcFixture{
		t:   t,
		tip: "0x3f0", // 1008
		logs: []map[string]any{
			{
				"transactionHash": "0xtx1",
				"blockNumber":     "0x3ed", // 1005
				"data":            "0x" + strings.Repeat("0", 64-len(value.Text(16))) + value.Text(16),
				"topics": []string{
					erc20TransferTopic,
					addressTopic("0x2222222222222222222222222222222222222222"),
					addressTopic(to),
				},
			},
			{ // removed (reorged) log must be skipped
				"transactionHash": "0xtx2",
				"blockNumber":     "0x3ee",
				"data":            "0x01",
				"removed":         true,
				"topics": []string{
					erc20TransferTopic,
					addressTopic("0x3333333333333333333333333333333333333333"),
					addressTopic(to),
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(fix.handler))
	defer srv.Close()

	bsc := NewBSC(srv.URL, "")
	tip, err := bsc.BlockNumber(context.Background())
	if err != nil || tip != 1008 {
		t.Fatalf("BlockNumber = %d err=%v, want 1008", tip, err)
	}

	transfers, err := bsc.USDTTransfersTo(context.Background(), to, 990, 1008)
	if err != nil {
		t.Fatalf("USDTTransfersTo: %v", err)
	}
	if len(transfers) != 1 {
		t.Fatalf("transfers = %d, want 1 (removed log skipped)", len(transfers))
	}
	tr := transfers[0]
	if tr.BlockNumber != 1005 || tr.To != to {
		t.Fatalf("transfer = %+v", tr)
	}
	if got := tr.Amount(); got != "100.000001000000000000" {
		t.Fatalf("Amount = %s, want 100.000001000000000000", got)
	}
	// Filter must pin contract Transfer events to the `to` address topic.
	if fix.topics[0].(string) != erc20TransferTopic || fix.topics[2].(string) != addressTopic(to) {
		t.Fatalf("topics = %v", fix.topics)
	}
	if fix.topics[1] != nil {
		t.Fatalf("from topic must be unconstrained, got %v", fix.topics[1])
	}
}

func TestBSCGetLogsChunking(t *testing.T) {
	fix := &rpcFixture{t: t, tip: "0x0"}
	srv := httptest.NewServer(http.HandlerFunc(fix.handler))
	defer srv.Close()

	bsc := NewBSC(srv.URL, "")
	bsc.MaxLogRange = 100
	if _, err := bsc.USDTTransfersTo(context.Background(), "0x1111111111111111111111111111111111111111", 0, 249); err != nil {
		t.Fatalf("USDTTransfersTo: %v", err)
	}
	if fix.getLogsN != 3 {
		t.Fatalf("getLogs calls = %d, want 3 (0-99, 100-199, 200-249)", fix.getLogsN)
	}
	want := [][2]string{{"0x0", "0x63"}, {"0x64", "0xc7"}, {"0xc8", "0xf9"}}
	for i, r := range fix.ranges {
		if r != want[i] {
			t.Fatalf("range[%d] = %v, want %v", i, r, want[i])
		}
	}
}
