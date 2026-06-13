package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
)

// BSC is the self-hosted BEP-20 USDT watcher client for the usdt_bsc
// rail (payment_integration_spec §2A). Unlike the BTCPay rail there is
// no external invoicing system: provisioning assigns a pool address
// locally and this client only reads the chain over plain JSON-RPC
// (eth_blockNumber / eth_getLogs), so any public BSC endpoint works.
type BSC struct {
	RPCURL   string
	Contract string // BEP-20 USDT contract (18 decimals)
	Client   *http.Client
	// MaxLogRange caps a single eth_getLogs span; public endpoints
	// commonly reject wide ranges, so wider scans are chunked.
	MaxLogRange uint64
}

// BSCUSDTContract is mainnet BEP-20 USDT. NOTE the 18 decimals — TRON
// USDT is 6; conversion goes through FormatUnits, never floats.
const (
	BSCUSDTContract = "0x55d398326f99059fF775485246999027B3197955"
	BSCUSDTDecimals = 18
	bscDefaultRange = uint64(2000)
	// keccak256("Transfer(address,address,uint256)")
	erc20TransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
)

func NewBSC(rpcURL, contract string) *BSC {
	if contract == "" {
		contract = BSCUSDTContract
	}
	return &BSC{
		RPCURL:      rpcURL,
		Contract:    contract,
		Client:      &http.Client{Timeout: 15 * time.Second},
		MaxLogRange: bscDefaultRange,
	}
}

// ERC20Transfer is one decoded Transfer event relevant to a pool address.
type ERC20Transfer struct {
	TxHash      string
	From        string
	To          string
	Value       *big.Int // raw token units (18 decimals for BEP-20 USDT)
	BlockNumber uint64
}

// Amount renders the transfer value as a USDT decimal string (18dp,
// trailing zeros trimmed by NormalizeAmount on read paths; comparison is
// decimal-valued so representation does not matter).
func (t ERC20Transfer) Amount() string {
	return FormatUnits(t.Value, BSCUSDTDecimals)
}

// FormatUnits converts raw integer token units to a decimal string with
// `decimals` fractional digits (exact; no rounding can occur).
func FormatUnits(v *big.Int, decimals int) string {
	r := new(big.Rat).SetFrac(new(big.Int).Set(v), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	return domain.FormatRat(r, decimals)
}

// BlockNumber returns the current chain tip (eth_blockNumber).
func (b *BSC) BlockNumber(ctx context.Context) (uint64, error) {
	var out string
	if err := b.rpc(ctx, "eth_blockNumber", []any{}, &out); err != nil {
		return 0, err
	}
	return parseHexUint(out)
}

// USDTTransfersTo lists confirmed Transfer events on the USDT contract
// with `to` == addr inside [fromBlock, toBlock], chunking eth_getLogs to
// stay under public-RPC range limits.
func (b *BSC) USDTTransfersTo(ctx context.Context, addr string, fromBlock, toBlock uint64) ([]ERC20Transfer, error) {
	if fromBlock > toBlock {
		return nil, nil
	}
	span := b.MaxLogRange
	if span == 0 {
		span = bscDefaultRange
	}
	var all []ERC20Transfer
	for start := fromBlock; start <= toBlock; start += span {
		end := start + span - 1
		if end > toBlock {
			end = toBlock
		}
		chunk, err := b.getLogs(ctx, addr, start, end)
		if err != nil {
			return nil, err
		}
		all = append(all, chunk...)
	}
	return all, nil
}

func (b *BSC) getLogs(ctx context.Context, addr string, fromBlock, toBlock uint64) ([]ERC20Transfer, error) {
	params := []any{map[string]any{
		"fromBlock": hexUint(fromBlock),
		"toBlock":   hexUint(toBlock),
		"address":   b.Contract,
		"topics":    []any{erc20TransferTopic, nil, addressTopic(addr)},
	}}
	var logs []struct {
		TxHash      string   `json:"transactionHash"`
		BlockNumber string   `json:"blockNumber"`
		Data        string   `json:"data"`
		Topics      []string `json:"topics"`
		Removed     bool     `json:"removed"`
	}
	if err := b.rpc(ctx, "eth_getLogs", params, &logs); err != nil {
		return nil, err
	}
	out := make([]ERC20Transfer, 0, len(logs))
	for _, l := range logs {
		if l.Removed || len(l.Topics) < 3 {
			continue
		}
		value, ok := new(big.Int).SetString(strings.TrimPrefix(l.Data, "0x"), 16)
		if !ok || value.Sign() <= 0 {
			continue
		}
		block, err := parseHexUint(l.BlockNumber)
		if err != nil {
			continue
		}
		out = append(out, ERC20Transfer{
			TxHash:      l.TxHash,
			From:        topicAddress(l.Topics[1]),
			To:          topicAddress(l.Topics[2]),
			Value:       value,
			BlockNumber: block,
		})
	}
	return out, nil
}

func (b *BSC) rpc(ctx context.Context, method string, params []any, out any) error {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": method, "params": params,
	})
	if err != nil {
		return &Error{Msg: err.Error()}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.RPCURL, bytes.NewReader(payload))
	if err != nil {
		return &Error{Msg: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	client := b.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return &Error{Retryable: true, Msg: "bsc rpc request failed: " + err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return &Error{Retryable: resp.StatusCode >= 500, Msg: fmt.Sprintf("bsc rpc http status %d", resp.StatusCode)}
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&envelope); err != nil {
		return &Error{Retryable: true, Msg: "bsc rpc decode: " + err.Error()}
	}
	if envelope.Error != nil {
		return &Error{Retryable: true, Msg: fmt.Sprintf("bsc rpc error %d: %s", envelope.Error.Code, envelope.Error.Message)}
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return &Error{Retryable: true, Msg: "bsc rpc result decode: " + err.Error()}
	}
	return nil
}

func hexUint(v uint64) string { return fmt.Sprintf("0x%x", v) }

func parseHexUint(s string) (uint64, error) {
	v, ok := new(big.Int).SetString(strings.TrimPrefix(s, "0x"), 16)
	if !ok || !v.IsUint64() {
		return 0, fmt.Errorf("invalid hex quantity %q", s)
	}
	return v.Uint64(), nil
}

// addressTopic left-pads a 0x address to a 32-byte log topic.
func addressTopic(addr string) string {
	hexPart := strings.ToLower(strings.TrimPrefix(addr, "0x"))
	return "0x" + strings.Repeat("0", 64-len(hexPart)) + hexPart
}

// topicAddress extracts the 20-byte address from a 32-byte topic.
func topicAddress(topic string) string {
	hexPart := strings.TrimPrefix(topic, "0x")
	if len(hexPart) < 40 {
		return "0x" + hexPart
	}
	return "0x" + hexPart[len(hexPart)-40:]
}
