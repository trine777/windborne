package repository

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// Memory is the in-memory Repository fake for unit tests: same state
// transitions as Postgres, with outbox rows captured in Events.
type Memory struct {
	mu      sync.Mutex
	intents map[string]*domain.PaymentIntent // by intent id
	locks   []*memLock
	payouts map[string]*domain.Payout
	ledger  map[string]string // ref_no -> delta (decimal string)
	Events  []bus.OutboxRow
}

type memLock struct {
	intentID   string
	currency   string
	amount     string
	state      string // held|released
	releasedAt time.Time
}

func NewMemory() *Memory {
	return &Memory{
		intents: make(map[string]*domain.PaymentIntent),
		payouts: make(map[string]*domain.Payout),
		ledger:  make(map[string]string),
	}
}

func (m *Memory) InsertIntent(_ context.Context, intent domain.PaymentIntent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.intents {
		if existing.OrderNo == intent.OrderNo {
			return ErrDuplicate
		}
	}
	clone := intent
	clone.State = domain.IntentStateCreated
	m.intents[intent.IntentID] = &clone
	return nil
}

func (m *Memory) InsertIntentWithUSDTLock(_ context.Context, intent domain.PaymentIntent, base string, grace time.Duration) (domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.insertUSDTIntentLocked(intent, base, grace, nil)
}

func (m *Memory) InsertIntentWithBSCAddress(_ context.Context, intent domain.PaymentIntent, base string, grace time.Duration, pool []string) (domain.PaymentIntent, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var address string
	for _, candidate := range pool {
		held := false
		for _, existing := range m.intents {
			if existing.Provider == domain.ProviderUSDTBSC &&
				(existing.State == domain.IntentStateCreated || existing.State == domain.IntentStateProcessing) &&
				existing.PayInfo != nil && existing.PayInfo.Address == candidate {
				held = true
				break
			}
		}
		if !held {
			address = candidate
			break
		}
	}
	if address == "" {
		return domain.PaymentIntent{}, "", domain.ErrAmountSlotExhausted
	}
	payInfo := domain.PayInfo{Address: address, Chain: "bsc", ExpiresAt: intent.ExpiresAt}
	out, err := m.insertUSDTIntentLocked(intent, base, grace, &payInfo)
	return out, address, err
}

// insertUSDTIntentLocked is the shared tx1 body (mirrors Postgres):
// δ allocation + intent (optionally seeded with pay_info) + held lock.
func (m *Memory) insertUSDTIntentLocked(intent domain.PaymentIntent, base string, grace time.Duration, payInfo *domain.PayInfo) (domain.PaymentIntent, error) {
	for _, existing := range m.intents {
		if existing.OrderNo == intent.OrderNo {
			return domain.PaymentIntent{}, ErrDuplicate
		}
	}
	graceFloor := intent.CreatedAt.Add(-grace)
	var expected string
	for n := 1; n <= 999; n++ {
		candidate, err := domain.AddDelta(base, n)
		if err != nil {
			return domain.PaymentIntent{}, err
		}
		taken := false
		for _, lock := range m.locks {
			if lock.currency != domain.CurrencyUSDT || !domain.AmountsEqual(lock.amount, candidate) {
				continue
			}
			if lock.state == "held" || lock.releasedAt.After(graceFloor) {
				taken = true
				break
			}
		}
		if !taken {
			expected = candidate
			break
		}
	}
	if expected == "" {
		return domain.PaymentIntent{}, domain.ErrAmountSlotExhausted
	}
	clone := intent
	clone.State = domain.IntentStateCreated
	clone.ExpectedAmount = expected
	if payInfo != nil {
		pi := *payInfo
		clone.PayInfo = &pi
	}
	m.intents[intent.IntentID] = &clone
	m.locks = append(m.locks, &memLock{
		intentID: intent.IntentID, currency: domain.CurrencyUSDT, amount: expected, state: "held",
	})
	return clone, nil
}

func (m *Memory) IntentByOrderNo(_ context.Context, orderNo string) (domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, intent := range m.intents {
		if intent.OrderNo == orderNo {
			return *intent, nil
		}
	}
	return domain.PaymentIntent{}, domain.ErrNotFound
}

func (m *Memory) IntentByID(_ context.Context, intentID string) (domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent, ok := m.intents[intentID]
	if !ok {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	return *intent, nil
}

func (m *Memory) FinishProvision(_ context.Context, intentID string, upd ProvisionUpdate, now time.Time) (domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent, ok := m.intents[intentID]
	if !ok || intent.State != domain.IntentStateCreated {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	intent.State = domain.IntentStateProcessing
	intent.ProviderRef = upd.ProviderRef
	intent.ProviderOrderID = upd.ProviderOrderID
	if upd.ExpectedAmount != "" {
		intent.ExpectedAmount = upd.ExpectedAmount
	}
	intent.ExpiresAt = upd.ExpiresAt
	pi := upd.PayInfo
	intent.PayInfo = &pi
	intent.ProvisionAttempts = upd.Attempts
	intent.UpdatedAt = now
	if upd.InsertCNYLock {
		for _, lock := range m.locks {
			if lock.currency == domain.CurrencyCNY && lock.state == "held" &&
				domain.AmountsEqual(lock.amount, intent.ExpectedAmount) {
				return domain.PaymentIntent{}, domain.ErrProviderUnavailable
			}
		}
		m.locks = append(m.locks, &memLock{
			intentID: intentID, currency: domain.CurrencyCNY, amount: intent.ExpectedAmount, state: "held",
		})
	}
	m.appendEvent(intent.IntentID, events.EventPaymentIntentCreated, events.PaymentIntentCreated{
		IntentID:       intent.IntentID,
		OrderNo:        intent.OrderNo,
		Provider:       intent.Provider,
		ExpectedAmount: intent.ExpectedAmount,
		ExpiresAt:      intent.ExpiresAt.UTC().Format(time.RFC3339),
	}, now)
	return *intent, nil
}

func (m *Memory) FailProvision(_ context.Context, intentID string, attempts int, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent, ok := m.intents[intentID]
	if !ok {
		return domain.ErrNotFound
	}
	if intent.State == domain.IntentStateCreated {
		intent.State = domain.IntentStateFailedProvision
		intent.ProvisionAttempts = attempts
		intent.UpdatedAt = now
	}
	m.releaseLocks(intentID, now)
	return nil
}

func (m *Memory) ApplyProviderPaid(_ context.Context, provider, providerRef, paid, source, rawEventHash string, now time.Time) (ApplyResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent := m.findByRef(provider, providerRef)
	if intent == nil {
		return ApplyResult{}, domain.ErrNotFound
	}
	if source == "webhook" {
		intent.WebhookAttempts++
		if rawEventHash != "" {
			intent.RawEventHash = rawEventHash
		}
	}
	decision := domain.DecideProviderPaid(intent.State, intent.ExpectedAmount, paid)
	switch decision.Outcome {
	case domain.OutcomeSettled:
		intent.State = domain.IntentStateSettled
		intent.PaidAmount = paid
		intent.UpdatedAt = now
		m.releaseLocks(intent.IntentID, now)
		m.appendEvent(intent.IntentID, events.EventPaymentSettled, events.PaymentSettled{
			OrderNo: intent.OrderNo, PaidAmount: paid,
		}, now)
	case domain.OutcomeQuarantined:
		intent.State = domain.IntentStateMismatched
		intent.MismatchKind = decision.MismatchKind
		intent.PaidAmount = paid
		intent.UpdatedAt = now
		m.releaseLocks(intent.IntentID, now)
		m.appendEvent(intent.IntentID, events.EventPaymentAmountMismatched, events.PaymentAmountMismatched{
			IntentID: intent.IntentID, Expected: intent.ExpectedAmount, Paid: paid, Kind: decision.MismatchKind,
		}, now)
	}
	return ApplyResult{Intent: *intent, Decision: decision}, nil
}

func (m *Memory) MarkProcessingByRef(_ context.Context, provider, providerRef string, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent := m.findByRef(provider, providerRef)
	if intent == nil || intent.State != domain.IntentStateCreated {
		return false, nil
	}
	intent.State = domain.IntentStateProcessing
	intent.UpdatedAt = now
	return true, nil
}

func (m *Memory) ExpireIntent(_ context.Context, intentID string, now time.Time) (domain.PaymentIntent, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent, ok := m.intents[intentID]
	if !ok {
		return domain.PaymentIntent{}, false, domain.ErrNotFound
	}
	return m.expireLocked(intent, now)
}

func (m *Memory) ExpireIntentByRef(_ context.Context, provider, providerRef string, now time.Time) (domain.PaymentIntent, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent := m.findByRef(provider, providerRef)
	if intent == nil {
		return domain.PaymentIntent{}, false, domain.ErrNotFound
	}
	return m.expireLocked(intent, now)
}

func (m *Memory) expireLocked(intent *domain.PaymentIntent, now time.Time) (domain.PaymentIntent, bool, error) {
	if intent.State != domain.IntentStateCreated && intent.State != domain.IntentStateProcessing {
		return *intent, false, nil
	}
	intent.State = domain.IntentStateExpired
	intent.UpdatedAt = now
	m.releaseLocks(intent.IntentID, now)
	m.appendEvent(intent.IntentID, events.EventPaymentIntentExpired, events.PaymentIntentExpired{
		IntentID: intent.IntentID, OrderNo: intent.OrderNo,
	}, now)
	return *intent, true, nil
}

func (m *Memory) DueIntentIDs(_ context.Context, now time.Time, limit int) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for id, intent := range m.intents {
		if len(ids) >= limit {
			break
		}
		if (intent.State == domain.IntentStateCreated || intent.State == domain.IntentStateProcessing) &&
			!intent.ExpiresAt.After(now) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (m *Memory) PollCandidates(_ context.Context, limit int) ([]domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.PaymentIntent
	for _, intent := range m.intents {
		if len(out) >= limit {
			break
		}
		if (intent.State == domain.IntentStateCreated || intent.State == domain.IntentStateProcessing) &&
			intent.ProviderRef != "" {
			out = append(out, *intent)
		}
	}
	return out, nil
}

func (m *Memory) LateWatchCandidates(_ context.Context, now time.Time, window time.Duration, limit int) ([]domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.PaymentIntent
	for _, intent := range m.intents {
		if len(out) >= limit {
			break
		}
		if (intent.Provider == domain.ProviderUSDTBTCPay || intent.Provider == domain.ProviderUSDTBSC) &&
			intent.State == domain.IntentStateExpired &&
			intent.ExpiresAt.After(now.Add(-window)) {
			out = append(out, *intent)
		}
	}
	return out, nil
}

func (m *Memory) MarkReviewed(_ context.Context, intentID string, now time.Time) (domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intent, ok := m.intents[intentID]
	if !ok {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	if intent.State != domain.IntentStateMismatched {
		return domain.PaymentIntent{}, domain.ErrStateConflict
	}
	reviewed := now.UTC()
	intent.ReviewedAt = &reviewed
	intent.UpdatedAt = now
	return *intent, nil
}

func (m *Memory) ListQuarantine(_ context.Context, cursor *httpapi.Cursor, limit int) ([]domain.PaymentIntent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.PaymentIntent
	for _, intent := range m.intents {
		if intent.State != domain.IntentStateMismatched {
			continue
		}
		if cursor != nil {
			if !intent.CreatedAt.Before(cursor.CreatedAt) &&
				!(intent.CreatedAt.Equal(cursor.CreatedAt) && intent.IntentID < cursor.ID) {
				continue
			}
		}
		out = append(out, *intent)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].IntentID > out[j].IntentID
	})
	if len(out) > limit+1 {
		out = out[:limit+1]
	}
	return out, nil
}

func (m *Memory) IntentLock(_ context.Context, intentID string) (*AmountLockView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.locks) - 1; i >= 0; i-- {
		lock := m.locks[i]
		if lock.intentID != intentID {
			continue
		}
		view := &AmountLockView{Currency: lock.currency, LockedAmount: lock.amount, State: lock.state}
		if lock.state == "released" {
			released := lock.releasedAt
			view.ReleasedAt = &released
		}
		return view, nil
	}
	return nil, nil
}

func (m *Memory) InsertPayout(_ context.Context, payout domain.Payout, now time.Time) (domain.Payout, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.payouts[payout.PayoutNo]; ok {
		return *existing, false, nil
	}
	if !m.sufficientLocked(payout.Amount) {
		return domain.Payout{}, false, domain.ErrInsufficientHotWallet
	}
	clone := payout
	clone.State = domain.PayoutStateRequested
	clone.Chain = "TRON"
	clone.CreatedAt = now.UTC()
	m.payouts[payout.PayoutNo] = &clone
	m.appendEvent(payout.PayoutNo, events.EventPayoutRequested, events.PayoutRequested{
		PayoutNo: payout.PayoutNo, ToAddress: payout.ToAddress, Amount: payout.Amount,
	}, now)
	return clone, true, nil
}

func (m *Memory) Payout(_ context.Context, payoutNo string) (domain.Payout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	payout, ok := m.payouts[payoutNo]
	if !ok {
		return domain.Payout{}, domain.ErrNotFound
	}
	return *payout, nil
}

func (m *Memory) ConfirmPayout(_ context.Context, payoutNo string, confirmations int, now time.Time) (domain.Payout, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	payout, ok := m.payouts[payoutNo]
	if !ok {
		return domain.Payout{}, false, domain.ErrNotFound
	}
	switch payout.State {
	case domain.PayoutStateConfirmed:
		return *payout, false, nil
	case domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast:
	default:
		return domain.Payout{}, false, domain.ErrStateConflict
	}
	payout.State = domain.PayoutStateConfirmed
	payout.Confirmations = confirmations
	if _, ok := m.ledger[payoutNo]; !ok {
		m.ledger[payoutNo] = "-" + payout.Amount
	}
	m.appendEvent(payoutNo, events.EventPayoutConfirmed, events.PayoutConfirmed{
		PayoutNo: payoutNo, TxHash: payout.TxHash, Confirmations: confirmations,
	}, now)
	return *payout, true, nil
}

func (m *Memory) FreezePayout(_ context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error) {
	return m.transition(payoutNo, reason, now, domain.PayoutStateFrozen,
		[]string{domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast},
		events.EventPayoutFrozen, func() any { return events.PayoutFrozen{PayoutNo: payoutNo, Reason: reason} })
}

func (m *Memory) FailPayout(_ context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error) {
	return m.transition(payoutNo, reason, now, domain.PayoutStateFailed,
		[]string{domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast, domain.PayoutStateFrozen},
		events.EventPayoutFailed, func() any { return events.PayoutFailed{PayoutNo: payoutNo, Reason: reason} })
}

func (m *Memory) transition(payoutNo, reason string, now time.Time, target string, from []string, eventType string, payloadFn func() any) (domain.Payout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	payout, ok := m.payouts[payoutNo]
	if !ok {
		return domain.Payout{}, domain.ErrNotFound
	}
	allowed := false
	for _, state := range from {
		if payout.State == state {
			allowed = true
			break
		}
	}
	if !allowed {
		if payout.State == target {
			return *payout, nil
		}
		return domain.Payout{}, domain.ErrStateConflict
	}
	payout.State = target
	payout.Reason = reason
	m.appendEvent(payoutNo, eventType, payloadFn(), now)
	return *payout, nil
}

func (m *Memory) ListPayouts(_ context.Context, state string, cursor *httpapi.Cursor, limit int) ([]domain.Payout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Payout
	for _, payout := range m.payouts {
		if state != "" && payout.State != state {
			continue
		}
		if cursor != nil {
			if !payout.CreatedAt.Before(cursor.CreatedAt) &&
				!(payout.CreatedAt.Equal(cursor.CreatedAt) && payout.PayoutNo < cursor.ID) {
				continue
			}
		}
		out = append(out, *payout)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].PayoutNo > out[j].PayoutNo
	})
	if len(out) > limit+1 {
		out = out[:limit+1]
	}
	return out, nil
}

func (m *Memory) HotWalletAvailable(_ context.Context) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.availableLocked(), nil
}

// SeedDeposit registers a hot wallet deposit row (test helper mirroring
// the operator's manual deposit registration).
func (m *Memory) SeedDeposit(refNo, amount string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ledger[refNo] = amount
}

// EventsOfType returns captured outbox rows for assertions.
func (m *Memory) EventsOfType(eventType string) []bus.OutboxRow {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []bus.OutboxRow
	for _, row := range m.Events {
		if row.EventType == eventType {
			out = append(out, row)
		}
	}
	return out
}

// HeldLocks counts currently held amount locks (test helper).
func (m *Memory) HeldLocks() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, lock := range m.locks {
		if lock.state == "held" {
			count++
		}
	}
	return count
}

func (m *Memory) findByRef(provider, providerRef string) *domain.PaymentIntent {
	for _, intent := range m.intents {
		if intent.Provider == provider && intent.ProviderRef == providerRef && intent.ProviderRef != "" {
			return intent
		}
	}
	return nil
}

func (m *Memory) releaseLocks(intentID string, now time.Time) {
	for _, lock := range m.locks {
		if lock.intentID == intentID && lock.state == "held" {
			lock.state = "released"
			lock.releasedAt = now.UTC()
		}
	}
}

func (m *Memory) sufficientLocked(amount string) bool {
	balance, _ := domain.ParseDecimal("0")
	for _, delta := range m.ledger {
		if d, ok := domain.ParseDecimal(delta); ok {
			balance.Add(balance, d)
		}
	}
	for _, payout := range m.payouts {
		switch payout.State {
		case domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast:
			if d, ok := domain.ParseDecimal(payout.Amount); ok {
				balance.Sub(balance, d)
			}
		}
	}
	request, ok := domain.ParseDecimal(amount)
	if !ok {
		return false
	}
	return balance.Cmp(request) >= 0
}

func (m *Memory) availableLocked() string {
	balance, _ := domain.ParseDecimal("0")
	for _, delta := range m.ledger {
		if d, ok := domain.ParseDecimal(delta); ok {
			balance.Add(balance, d)
		}
	}
	for _, payout := range m.payouts {
		switch payout.State {
		case domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast:
			if d, ok := domain.ParseDecimal(payout.Amount); ok {
				balance.Sub(balance, d)
			}
		}
	}
	return domain.FormatRat(balance, 6)
}

func (m *Memory) appendEvent(businessKey, eventType string, payload any, at time.Time) {
	raw, _ := json.Marshal(payload)
	m.Events = append(m.Events, bus.OutboxRow{
		ID:          uuid.NewString(),
		AggregateID: domain.AggregateID(businessKey),
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  at.UTC(),
	})
}
