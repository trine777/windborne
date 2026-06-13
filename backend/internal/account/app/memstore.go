package app

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/windborne/backend/internal/account/domain"
)

// MemStore is the in-memory Store fake used by domain/HTTP unit tests.
// InTx is atomic: on error the whole state snapshot is restored.
type MemStore struct {
	mu sync.Mutex
	st memState
}

type OutboxRecord struct {
	ID          string
	AggregateID string
	EventType   string
	Payload     json.RawMessage
	OccurredAt  time.Time
	SentAt      *time.Time
}

type memState struct {
	accounts     map[string]domain.Account
	identities   map[string]domain.Identity // key id
	credentials  map[string]domain.Credential
	wallets      map[string]domain.Wallet
	reservations map[string]domain.Reservation
	ledger       map[string]domain.LedgerEntry
	refresh      map[string]domain.RefreshToken
	nonces       map[string]domain.Nonce // key address\x00value
	ott          map[string]domain.OneTimeToken
	emailCodes   map[string]domain.EmailVerificationChallenge
	outbox       []OutboxRecord
}

func NewMemStore() *MemStore {
	return &MemStore{st: memState{
		accounts:     map[string]domain.Account{},
		identities:   map[string]domain.Identity{},
		credentials:  map[string]domain.Credential{},
		wallets:      map[string]domain.Wallet{},
		reservations: map[string]domain.Reservation{},
		ledger:       map[string]domain.LedgerEntry{},
		refresh:      map[string]domain.RefreshToken{},
		nonces:       map[string]domain.Nonce{},
		ott:          map[string]domain.OneTimeToken{},
		emailCodes:   map[string]domain.EmailVerificationChallenge{},
	}}
}

func (s *memState) clone() memState {
	out := memState{
		accounts:     map[string]domain.Account{},
		identities:   map[string]domain.Identity{},
		credentials:  map[string]domain.Credential{},
		wallets:      map[string]domain.Wallet{},
		reservations: map[string]domain.Reservation{},
		ledger:       map[string]domain.LedgerEntry{},
		refresh:      map[string]domain.RefreshToken{},
		nonces:       map[string]domain.Nonce{},
		ott:          map[string]domain.OneTimeToken{},
		emailCodes:   map[string]domain.EmailVerificationChallenge{},
		outbox:       append([]OutboxRecord(nil), s.outbox...),
	}
	for k, v := range s.accounts {
		out.accounts[k] = v
	}
	for k, v := range s.identities {
		out.identities[k] = v
	}
	for k, v := range s.credentials {
		out.credentials[k] = v
	}
	for k, v := range s.wallets {
		out.wallets[k] = v
	}
	for k, v := range s.reservations {
		out.reservations[k] = v
	}
	for k, v := range s.ledger {
		out.ledger[k] = v
	}
	for k, v := range s.refresh {
		out.refresh[k] = v
	}
	for k, v := range s.nonces {
		out.nonces[k] = v
	}
	for k, v := range s.ott {
		out.ott[k] = v
	}
	for k, v := range s.emailCodes {
		out.emailCodes[k] = v
	}
	return out
}

type memTx struct{ st *memState }

func (s *MemStore) InTx(ctx context.Context, fn func(tx Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := s.st.clone()
	if err := fn(&memTx{st: &s.st}); err != nil {
		s.st = snapshot
		return err
	}
	return nil
}

// ---- Tx: accounts / identities / credentials ----

func (t *memTx) InsertAccount(_ context.Context, a domain.Account) error {
	if _, ok := t.st.accounts[a.ID]; ok {
		return ErrDuplicate
	}
	t.st.accounts[a.ID] = a
	return nil
}

func (t *memTx) GetAccount(_ context.Context, accountID string) (domain.Account, error) {
	a, ok := t.st.accounts[accountID]
	if !ok {
		return domain.Account{}, ErrNotFound
	}
	return a, nil
}

func (t *memTx) UpdateAccountStatus(_ context.Context, accountID string, status domain.AccountStatus, now time.Time) error {
	a, ok := t.st.accounts[accountID]
	if !ok {
		return ErrNotFound
	}
	a.Status = status
	a.UpdatedAt = now
	t.st.accounts[accountID] = a
	return nil
}

func (t *memTx) InsertIdentity(_ context.Context, id domain.Identity) error {
	for _, existing := range t.st.identities {
		if existing.Provider == id.Provider && existing.ProviderUID == id.ProviderUID {
			return ErrIdentityConflict
		}
	}
	t.st.identities[id.ID] = id
	return nil
}

func (t *memTx) FindIdentity(_ context.Context, provider, providerUID string) (domain.Identity, error) {
	for _, id := range t.st.identities {
		if id.Provider == provider && id.ProviderUID == providerUID {
			return id, nil
		}
	}
	return domain.Identity{}, ErrNotFound
}

func (t *memTx) UpsertPasswordCredential(_ context.Context, c domain.Credential) error {
	for key, existing := range t.st.credentials {
		if existing.AccountID == c.AccountID && existing.Kind == "password" {
			delete(t.st.credentials, key)
		}
	}
	t.st.credentials[c.ID] = c
	return nil
}

func (t *memTx) GetPasswordCredential(_ context.Context, accountID string) (domain.Credential, error) {
	for _, c := range t.st.credentials {
		if c.AccountID == accountID && c.Kind == "password" {
			return c, nil
		}
	}
	return domain.Credential{}, ErrNotFound
}

// ---- Tx: wallet / reservations / ledger ----

func (t *memTx) EnsureWallet(_ context.Context, accountID string, freeForgeQuota int, now time.Time) error {
	if _, ok := t.st.wallets[accountID]; !ok {
		t.st.wallets[accountID] = domain.Wallet{
			AccountID:      accountID,
			FreeForgeQuota: freeForgeQuota,
			UpdatedAt:      now,
		}
	}
	return nil
}

func (t *memTx) GetWallet(_ context.Context, accountID string) (domain.Wallet, error) {
	w, ok := t.st.wallets[accountID]
	if !ok {
		return domain.Wallet{}, ErrNotFound
	}
	return w, nil
}

func (t *memTx) SaveWallet(_ context.Context, w domain.Wallet) error {
	if _, ok := t.st.wallets[w.AccountID]; !ok {
		return ErrNotFound
	}
	t.st.wallets[w.AccountID] = w
	return nil
}

func (t *memTx) FindReservationByRef(_ context.Context, accountID, refNo string) (domain.Reservation, error) {
	for _, r := range t.st.reservations {
		if r.AccountID == accountID && r.RefNo == refNo {
			return r, nil
		}
	}
	return domain.Reservation{}, ErrNotFound
}

func (t *memTx) GetReservation(_ context.Context, reservationID string) (domain.Reservation, error) {
	r, ok := t.st.reservations[reservationID]
	if !ok {
		return domain.Reservation{}, ErrNotFound
	}
	return r, nil
}

func (t *memTx) InsertReservation(_ context.Context, r domain.Reservation) error {
	for _, existing := range t.st.reservations {
		if existing.AccountID == r.AccountID && existing.RefNo == r.RefNo {
			return ErrDuplicate
		}
	}
	t.st.reservations[r.ID] = r
	return nil
}

func (t *memTx) UpdateReservation(_ context.Context, r domain.Reservation) error {
	if _, ok := t.st.reservations[r.ID]; !ok {
		return ErrNotFound
	}
	t.st.reservations[r.ID] = r
	return nil
}

func (t *memTx) CountHeldFreeReservations(_ context.Context, accountID string) (int, error) {
	n := 0
	for _, r := range t.st.reservations {
		if r.AccountID == accountID && r.Kind == domain.ReservationKindFree && r.State == domain.ReservationStateHeld {
			n++
		}
	}
	return n, nil
}

func (t *memTx) FindLedgerByRef(_ context.Context, accountID, refNo string) (domain.LedgerEntry, error) {
	for _, e := range t.st.ledger {
		if e.AccountID == accountID && e.RefNo == refNo {
			return e, nil
		}
	}
	return domain.LedgerEntry{}, ErrNotFound
}

func (t *memTx) InsertLedger(_ context.Context, e domain.LedgerEntry) error {
	for _, existing := range t.st.ledger {
		if existing.AccountID == e.AccountID && existing.RefNo == e.RefNo {
			return ErrDuplicate
		}
	}
	t.st.ledger[e.ID] = e
	return nil
}

// ---- Tx: refresh tokens ----

func (t *memTx) FindRefreshByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	for _, r := range t.st.refresh {
		if r.TokenHash == tokenHash {
			return r, nil
		}
	}
	return domain.RefreshToken{}, ErrNotFound
}

func (t *memTx) InsertRefresh(_ context.Context, r domain.RefreshToken) error {
	for _, existing := range t.st.refresh {
		if existing.TokenHash == r.TokenHash {
			return ErrDuplicate
		}
	}
	t.st.refresh[r.ID] = r
	return nil
}

func (t *memTx) MarkRefreshRotated(_ context.Context, id, rotatedTo string) error {
	r, ok := t.st.refresh[id]
	if !ok {
		return ErrNotFound
	}
	r.RotatedTo = rotatedTo
	t.st.refresh[id] = r
	return nil
}

func (t *memTx) RevokeRefresh(_ context.Context, id string, now time.Time) error {
	r, ok := t.st.refresh[id]
	if !ok {
		return ErrNotFound
	}
	if r.RevokedAt == nil {
		at := now
		r.RevokedAt = &at
		t.st.refresh[id] = r
	}
	return nil
}

func (t *memTx) RevokeRefreshFamily(_ context.Context, familyID string, now time.Time) error {
	for id, r := range t.st.refresh {
		if r.FamilyID == familyID && r.RevokedAt == nil {
			at := now
			r.RevokedAt = &at
			t.st.refresh[id] = r
		}
	}
	return nil
}

func (t *memTx) RevokeAccountRefresh(_ context.Context, accountID string, now time.Time) error {
	for id, r := range t.st.refresh {
		if r.AccountID == accountID && r.RevokedAt == nil {
			at := now
			r.RevokedAt = &at
			t.st.refresh[id] = r
		}
	}
	return nil
}

// ---- Tx: nonces ----

func nonceKey(address, value string) string { return address + "\x00" + value }

func (t *memTx) InsertNonce(_ context.Context, n domain.Nonce) error {
	key := nonceKey(n.Address, n.Value)
	if _, ok := t.st.nonces[key]; ok {
		return ErrDuplicate
	}
	t.st.nonces[key] = n
	return nil
}

func (t *memTx) GetNonce(_ context.Context, address, value string) (domain.Nonce, error) {
	n, ok := t.st.nonces[nonceKey(address, value)]
	if !ok {
		return domain.Nonce{}, ErrNotFound
	}
	return n, nil
}

func (t *memTx) ConsumeNonce(_ context.Context, address, value string, now time.Time) error {
	key := nonceKey(address, value)
	n, ok := t.st.nonces[key]
	if !ok {
		return ErrNotFound
	}
	at := now
	n.ConsumedAt = &at
	t.st.nonces[key] = n
	return nil
}

// ---- Tx: one-time tokens ----

func (t *memTx) InsertOneTimeToken(_ context.Context, token domain.OneTimeToken) error {
	for _, existing := range t.st.ott {
		if existing.TokenHash == token.TokenHash {
			return ErrDuplicate
		}
	}
	t.st.ott[token.ID] = token
	return nil
}

func (t *memTx) FindOneTimeTokenByHash(_ context.Context, tokenHash string) (domain.OneTimeToken, error) {
	for _, token := range t.st.ott {
		if token.TokenHash == tokenHash {
			return token, nil
		}
	}
	return domain.OneTimeToken{}, ErrNotFound
}

func (t *memTx) ConsumeOneTimeToken(_ context.Context, id string, now time.Time) error {
	token, ok := t.st.ott[id]
	if !ok {
		return ErrNotFound
	}
	at := now
	token.ConsumedAt = &at
	t.st.ott[id] = token
	return nil
}

// ---- Tx: email verification challenges ----

func (t *memTx) InsertEmailVerificationChallenge(_ context.Context, c domain.EmailVerificationChallenge) error {
	for _, existing := range t.st.emailCodes {
		if existing.CodeHash == c.CodeHash {
			return ErrDuplicate
		}
	}
	t.st.emailCodes[c.ID] = c
	return nil
}

func (t *memTx) LatestEmailVerificationChallenge(_ context.Context, email, purpose string) (domain.EmailVerificationChallenge, error) {
	var (
		out domain.EmailVerificationChallenge
		ok  bool
	)
	for _, c := range t.st.emailCodes {
		if c.Email != email || c.Purpose != purpose {
			continue
		}
		if !ok || c.IssuedAt.After(out.IssuedAt) {
			out = c
			ok = true
		}
	}
	if !ok {
		return domain.EmailVerificationChallenge{}, ErrNotFound
	}
	return out, nil
}

func (t *memTx) FindEmailVerificationChallengeByHash(_ context.Context, codeHash, purpose string) (domain.EmailVerificationChallenge, error) {
	for _, c := range t.st.emailCodes {
		if c.CodeHash == codeHash && c.Purpose == purpose {
			return c, nil
		}
	}
	return domain.EmailVerificationChallenge{}, ErrNotFound
}

func (t *memTx) IncrementEmailVerificationAttempts(_ context.Context, id string) error {
	c, ok := t.st.emailCodes[id]
	if !ok {
		return ErrNotFound
	}
	c.Attempts++
	t.st.emailCodes[id] = c
	return nil
}

func (t *memTx) ConsumeEmailVerificationChallenge(_ context.Context, id string, now time.Time) error {
	c, ok := t.st.emailCodes[id]
	if !ok {
		return ErrNotFound
	}
	at := now
	c.ConsumedAt = &at
	t.st.emailCodes[id] = c
	return nil
}

func (t *memTx) CountRecentEmailVerificationByIP(_ context.Context, requestIP string, since time.Time) (int, error) {
	n := 0
	for _, c := range t.st.emailCodes {
		if c.RequestIP == requestIP && !c.IssuedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

// ---- Tx: outbox ----

func (t *memTx) AppendOutbox(_ context.Context, eventID, aggregateID, eventType string, payload any, occurredAt time.Time) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	t.st.outbox = append(t.st.outbox, OutboxRecord{
		ID:          eventID,
		AggregateID: aggregateID,
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  occurredAt,
	})
	return nil
}

// ---- Store reads ----

func (s *MemStore) GetWallet(_ context.Context, accountID string) (domain.Wallet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.st.wallets[accountID]
	if !ok {
		return domain.Wallet{}, ErrNotFound
	}
	return w, nil
}

func (s *MemStore) GetAccount(_ context.Context, accountID string) (domain.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.st.accounts[accountID]
	if !ok {
		return domain.Account{}, ErrNotFound
	}
	return a, nil
}

func (s *MemStore) ListIdentities(_ context.Context, accountID string) ([]domain.Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Identity, 0)
	for _, id := range s.st.identities {
		if id.AccountID == accountID {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LinkedAt.Before(out[j].LinkedAt) })
	return out, nil
}

func (s *MemStore) LedgerPage(_ context.Context, accountID string, cursorCreatedAt *time.Time, cursorID string, limit int) ([]domain.LedgerEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]domain.LedgerEntry, 0)
	for _, e := range s.st.ledger {
		if e.AccountID != accountID {
			continue
		}
		if cursorCreatedAt != nil {
			if e.CreatedAt.After(*cursorCreatedAt) {
				continue
			}
			if e.CreatedAt.Equal(*cursorCreatedAt) && e.ID >= cursorID {
				continue
			}
		}
		all = append(all, e)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].ID > all[j].ID
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	if len(all) > limit+1 {
		all = all[:limit+1]
	}
	return all, nil
}

func (s *MemStore) RecentLedger(ctx context.Context, accountID string, limit int) ([]domain.LedgerEntry, error) {
	entries, err := s.LedgerPage(ctx, accountID, nil, "", limit)
	if err != nil {
		return nil, err
	}
	if len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

func (s *MemStore) HeldReservations(_ context.Context, accountID string) ([]domain.Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Reservation, 0)
	for _, r := range s.st.reservations {
		if r.AccountID == accountID && r.State == domain.ReservationStateHeld {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemStore) ExpiredHeldReservations(_ context.Context, now time.Time, limit int) ([]domain.Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Reservation, 0)
	for _, r := range s.st.reservations {
		if r.State == domain.ReservationStateHeld && r.ExpiresAt.Before(now) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExpiresAt.Before(out[j].ExpiresAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *MemStore) AuditLedgerInvariants(_ context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	violations := 0
	for accountID, w := range s.st.wallets {
		var ledgerSum, heldPaid int64
		for _, e := range s.st.ledger {
			if e.AccountID == accountID {
				ledgerSum += e.Delta
			}
		}
		for _, r := range s.st.reservations {
			if r.AccountID == accountID && r.Kind == domain.ReservationKindPaid && r.State == domain.ReservationStateHeld {
				heldPaid += r.Amount
			}
		}
		if w.Balance != ledgerSum || w.Reserved != heldPaid {
			violations++
		}
	}
	return violations, nil
}

func (s *MemStore) OutboxStats(_ context.Context) (int64, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var unsent int64
	var oldest *time.Time
	for _, row := range s.st.outbox {
		if row.SentAt == nil {
			unsent++
			if oldest == nil || row.OccurredAt.Before(*oldest) {
				at := row.OccurredAt
				oldest = &at
			}
		}
	}
	var age time.Duration
	if oldest != nil {
		age = time.Since(*oldest)
	}
	return unsent, age, nil
}

// OutboxRows exposes appended events for test assertions.
func (s *MemStore) OutboxRows() []OutboxRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]OutboxRecord(nil), s.st.outbox...)
}

// OutboxEventTypes lists appended event types in order (test helper).
func (s *MemStore) OutboxEventTypes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.st.outbox))
	for _, row := range s.st.outbox {
		out = append(out, row.EventType)
	}
	return out
}
