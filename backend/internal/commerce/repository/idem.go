package repository

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/idem"
)

// PGIdem wraps the shared idem.Store and adds Forget (release a claimed
// key when execution failed, so the client may retry with the same key).
type PGIdem struct {
	store *idem.Store
	pool  *pgxpool.Pool
}

func NewPGIdem(pool *pgxpool.Pool) *PGIdem {
	return &PGIdem{store: idem.NewStore(pool), pool: pool}
}

func (p *PGIdem) Begin(ctx context.Context, key, endpoint, accountID, requestHash string) (bool, []byte, error) {
	return p.store.Begin(ctx, key, endpoint, accountID, requestHash)
}

func (p *PGIdem) Complete(ctx context.Context, key string, response any) error {
	return p.store.Complete(ctx, key, response)
}

func (p *PGIdem) Forget(ctx context.Context, key string) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE key = $1 AND response IS NULL`, key)
	return err
}

// MemoryIdem is the unit-test fake with the same Begin/Complete/Forget
// semantics as PGIdem.
type MemoryIdem struct {
	mu   sync.Mutex
	rows map[string]*memIdemRow
}

type memIdemRow struct {
	requestHash string
	response    []byte
}

func NewMemoryIdem() *MemoryIdem {
	return &MemoryIdem{rows: make(map[string]*memIdemRow)}
}

func (m *MemoryIdem) Begin(_ context.Context, key, _, _, requestHash string) (bool, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[key]
	if !ok {
		m.rows[key] = &memIdemRow{requestHash: requestHash}
		return false, nil, nil
	}
	if row.requestHash != requestHash {
		return false, nil, idem.ErrKeyConflict
	}
	return true, row.response, nil
}

func (m *MemoryIdem) Complete(_ context.Context, key string, response any) error {
	raw, err := json.Marshal(response)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if row, ok := m.rows[key]; ok {
		row.response = raw
	}
	return nil
}

func (m *MemoryIdem) Forget(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if row, ok := m.rows[key]; ok && row.response == nil {
		delete(m.rows, key)
	}
	return nil
}
