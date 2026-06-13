package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/db"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

const intentColumns = `id, order_no, provider, COALESCE(provider_ref,''), COALESCE(provider_order_id,''),
	provision_attempts, pay_info, expected_amount::text, COALESCE(paid_amount::text,''),
	COALESCE(mismatch_kind,''), state, expires_at, created_at, updated_at,
	webhook_attempts, COALESCE(raw_event_hash,''), reviewed_at`

func scanIntent(row pgx.Row) (domain.PaymentIntent, error) {
	var it domain.PaymentIntent
	var payInfo []byte
	if err := row.Scan(&it.IntentID, &it.OrderNo, &it.Provider, &it.ProviderRef, &it.ProviderOrderID,
		&it.ProvisionAttempts, &payInfo, &it.ExpectedAmount, &it.PaidAmount, &it.MismatchKind,
		&it.State, &it.ExpiresAt, &it.CreatedAt, &it.UpdatedAt,
		&it.WebhookAttempts, &it.RawEventHash, &it.ReviewedAt); err != nil {
		return domain.PaymentIntent{}, err
	}
	it.ExpectedAmount = domain.NormalizeAmount(it.ExpectedAmount)
	if it.PaidAmount != "" {
		it.PaidAmount = domain.NormalizeAmount(it.PaidAmount)
	}
	if len(payInfo) > 0 {
		var pi domain.PayInfo
		if err := json.Unmarshal(payInfo, &pi); err == nil {
			it.PayInfo = &pi
		}
	}
	return it, nil
}

func (p *Postgres) InsertIntent(ctx context.Context, intent domain.PaymentIntent) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO payment_intents (id, order_no, provider, expected_amount, state, expires_at, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::numeric, 'created', $5, $6, $6)`,
		intent.IntentID, intent.OrderNo, intent.Provider, intent.ExpectedAmount, intent.ExpiresAt, intent.CreatedAt)
	if isUniqueViolation(err) {
		return ErrDuplicate
	}
	return err
}

func (p *Postgres) InsertIntentWithUSDTLock(ctx context.Context, intent domain.PaymentIntent, base string, grace time.Duration) (domain.PaymentIntent, error) {
	var out domain.PaymentIntent
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		var err error
		out, err = p.insertUSDTIntentTx(ctx, tx, intent, base, grace, nil)
		return err
	})
	return out, err
}

func (p *Postgres) InsertIntentWithBSCAddress(ctx context.Context, intent domain.PaymentIntent, base string, grace time.Duration, pool []string) (domain.PaymentIntent, string, error) {
	var out domain.PaymentIntent
	var address string
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		// Exclusive address pick: first pool address not held by another
		// in-flight usdt_bsc intent (pay_info written at tx1, so the hold
		// is visible to concurrent serializable allocations).
		err := tx.QueryRow(ctx,
			`SELECT a.addr FROM unnest($1::text[]) WITH ORDINALITY AS a(addr, ord)
			 WHERE NOT EXISTS (
			   SELECT 1 FROM payment_intents pi
			    WHERE pi.provider = 'usdt_bsc'
			      AND pi.state IN ('created','processing')
			      AND pi.pay_info->>'address' = a.addr)
			 ORDER BY a.ord LIMIT 1`, pool).Scan(&address)
		if errors.Is(err, pgx.ErrNoRows) {
			// Pool exhausted: same busy semantics as δ exhaustion.
			return domain.ErrAmountSlotExhausted
		}
		if err != nil {
			return err
		}
		payInfo := domain.PayInfo{Address: address, Chain: "bsc", ExpiresAt: intent.ExpiresAt}
		out, err = p.insertUSDTIntentTx(ctx, tx, intent, base, grace, &payInfo)
		return err
	})
	return out, address, err
}

// insertUSDTIntentTx is the shared tx1 body of both USDT rails: δ slot
// allocation + intent insert (optionally with a seed pay_info) + held lock.
func (p *Postgres) insertUSDTIntentTx(ctx context.Context, tx pgx.Tx, intent domain.PaymentIntent, base string, grace time.Duration, payInfo *domain.PayInfo) (domain.PaymentIntent, error) {
	// δ allocation (payment_integration_spec §4.1): skip held slots
	// and slots released inside the grace window.
	var n int
	err := tx.QueryRow(ctx,
		`SELECT g.n FROM generate_series(1, 999) AS g(n)
		 WHERE NOT EXISTS (
		   SELECT 1 FROM amount_locks al
		    WHERE al.currency = 'USDT'
		      AND al.locked_amount = ($1::numeric + (g.n * 0.000001)::numeric(38,8))
		      AND (al.state = 'held'
		           OR (al.state = 'released' AND al.released_at > $2)))
		 ORDER BY g.n LIMIT 1`,
		base, intent.CreatedAt.Add(-grace)).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PaymentIntent{}, domain.ErrAmountSlotExhausted
	}
	if err != nil {
		return domain.PaymentIntent{}, err
	}
	expected, err := domain.AddDelta(base, n)
	if err != nil {
		return domain.PaymentIntent{}, err
	}
	intent.ExpectedAmount = expected

	var payInfoJSON []byte
	if payInfo != nil {
		if payInfoJSON, err = json.Marshal(payInfo); err != nil {
			return domain.PaymentIntent{}, err
		}
		clone := *payInfo
		intent.PayInfo = &clone
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO payment_intents (id, order_no, provider, expected_amount, state, expires_at, pay_info, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::numeric, 'created', $5, $6, $7, $7)`,
		intent.IntentID, intent.OrderNo, intent.Provider, intent.ExpectedAmount, intent.ExpiresAt, payInfoJSON, intent.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return domain.PaymentIntent{}, ErrDuplicate
		}
		return domain.PaymentIntent{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO amount_locks (id, intent_id, currency, locked_amount, state, expires_at)
		 VALUES ($1, $2, 'USDT', $3::numeric, 'held', $4)`,
		uuid.NewString(), intent.IntentID, intent.ExpectedAmount, intent.ExpiresAt); err != nil {
		if isExclusionViolation(err) {
			// Concurrent race on the same slot: surface as busy.
			return domain.PaymentIntent{}, domain.ErrAmountSlotExhausted
		}
		return domain.PaymentIntent{}, err
	}
	return intent, nil
}

func (p *Postgres) IntentByOrderNo(ctx context.Context, orderNo string) (domain.PaymentIntent, error) {
	intent, err := scanIntent(p.pool.QueryRow(ctx,
		`SELECT `+intentColumns+` FROM payment_intents WHERE order_no = $1`, orderNo))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	return intent, err
}

func (p *Postgres) IntentByID(ctx context.Context, intentID string) (domain.PaymentIntent, error) {
	if _, err := uuid.Parse(intentID); err != nil {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	intent, err := scanIntent(p.pool.QueryRow(ctx,
		`SELECT `+intentColumns+` FROM payment_intents WHERE id = $1`, intentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PaymentIntent{}, domain.ErrNotFound
	}
	return intent, err
}

func (p *Postgres) FinishProvision(ctx context.Context, intentID string, upd ProvisionUpdate, now time.Time) (domain.PaymentIntent, error) {
	var out domain.PaymentIntent
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		payInfoJSON, err := json.Marshal(upd.PayInfo)
		if err != nil {
			return err
		}
		row := tx.QueryRow(ctx,
			`UPDATE payment_intents
			    SET state = 'processing',
			        provider_ref = $2,
			        provider_order_id = NULLIF($3,''),
			        expected_amount = CASE WHEN $4 = '' THEN expected_amount ELSE $4::numeric END,
			        expires_at = $5,
			        pay_info = $6,
			        provision_attempts = $7,
			        updated_at = $8
			  WHERE id = $1 AND state = 'created'
			 RETURNING `+intentColumns,
			intentID, upd.ProviderRef, upd.ProviderOrderID, upd.ExpectedAmount,
			upd.ExpiresAt, payInfoJSON, upd.Attempts, now)
		out, err = scanIntent(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if upd.InsertCNYLock {
			if _, err := tx.Exec(ctx,
				`INSERT INTO amount_locks (id, intent_id, currency, locked_amount, state, expires_at)
				 VALUES ($1, $2, 'CNY', $3::numeric, 'held', $4)`,
				uuid.NewString(), intentID, out.ExpectedAmount, out.ExpiresAt); err != nil {
				if isExclusionViolation(err) {
					// Local mirror of VMQ-side uniqueness drifted (§1.7 (c)):
					// treat as provision failure upstream.
					return domain.ErrProviderUnavailable
				}
				return err
			}
		} else {
			// Keep the USDT lock TTL aligned with the invoice expiry.
			if _, err := tx.Exec(ctx,
				`UPDATE amount_locks SET expires_at = $2 WHERE intent_id = $1 AND state = 'held'`,
				intentID, out.ExpiresAt); err != nil {
				return err
			}
		}
		return insertEvent(ctx, tx, out.IntentID, events.EventPaymentIntentCreated, events.PaymentIntentCreated{
			IntentID:       out.IntentID,
			OrderNo:        out.OrderNo,
			Provider:       out.Provider,
			ExpectedAmount: out.ExpectedAmount,
			ExpiresAt:      out.ExpiresAt.UTC().Format(time.RFC3339),
		}, now)
	})
	return out, err
}

func (p *Postgres) FailProvision(ctx context.Context, intentID string, attempts int, now time.Time) error {
	return db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE payment_intents
			    SET state = 'failed_provision', provision_attempts = $2, updated_at = $3
			  WHERE id = $1 AND state = 'created'`,
			intentID, attempts, now); err != nil {
			return err
		}
		return releaseLocksTx(ctx, tx, intentID, now)
	})
}

func (p *Postgres) ApplyProviderPaid(ctx context.Context, provider, providerRef, paid, source, rawEventHash string, now time.Time) (ApplyResult, error) {
	var result ApplyResult
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		intent, err := scanIntent(tx.QueryRow(ctx,
			`SELECT `+intentColumns+` FROM payment_intents
			  WHERE provider = $1 AND provider_ref = $2 FOR UPDATE`, provider, providerRef))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if source == "webhook" {
			if _, err := tx.Exec(ctx,
				`UPDATE payment_intents
				    SET webhook_attempts = webhook_attempts + 1, raw_event_hash = NULLIF($2,''), updated_at = $3
				  WHERE id = $1`, intent.IntentID, rawEventHash, now); err != nil {
				return err
			}
		}

		decision := domain.DecideProviderPaid(intent.State, intent.ExpectedAmount, paid)
		result = ApplyResult{Intent: intent, Decision: decision}

		switch decision.Outcome {
		case domain.OutcomeSettled:
			row := tx.QueryRow(ctx,
				`UPDATE payment_intents
				    SET state = 'settled', paid_amount = $2::numeric, updated_at = $3
				  WHERE id = $1 RETURNING `+intentColumns, intent.IntentID, paid, now)
			if result.Intent, err = scanIntent(row); err != nil {
				return err
			}
			if err := releaseLocksTx(ctx, tx, intent.IntentID, now); err != nil {
				return err
			}
			return insertEvent(ctx, tx, intent.IntentID, events.EventPaymentSettled, events.PaymentSettled{
				OrderNo:    intent.OrderNo,
				PaidAmount: result.Intent.PaidAmount,
			}, now)
		case domain.OutcomeQuarantined:
			row := tx.QueryRow(ctx,
				`UPDATE payment_intents
				    SET state = 'mismatched', mismatch_kind = $2, paid_amount = $3::numeric, updated_at = $4
				  WHERE id = $1 RETURNING `+intentColumns, intent.IntentID, decision.MismatchKind, paid, now)
			if result.Intent, err = scanIntent(row); err != nil {
				return err
			}
			if err := releaseLocksTx(ctx, tx, intent.IntentID, now); err != nil {
				return err
			}
			return insertEvent(ctx, tx, intent.IntentID, events.EventPaymentAmountMismatched, events.PaymentAmountMismatched{
				IntentID: intent.IntentID,
				Expected: intent.ExpectedAmount,
				Paid:     result.Intent.PaidAmount,
				Kind:     decision.MismatchKind,
			}, now)
		default:
			return nil // R0/R4 no-op
		}
	})
	return result, err
}

func (p *Postgres) MarkProcessingByRef(ctx context.Context, provider, providerRef string, now time.Time) (bool, error) {
	tag, err := p.pool.Exec(ctx,
		`UPDATE payment_intents SET state = 'processing', updated_at = $3
		  WHERE provider = $1 AND provider_ref = $2 AND state = 'created'`,
		provider, providerRef, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (p *Postgres) ExpireIntent(ctx context.Context, intentID string, now time.Time) (domain.PaymentIntent, bool, error) {
	var out domain.PaymentIntent
	changed := false
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`UPDATE payment_intents SET state = 'expired', updated_at = $2
			  WHERE id = $1 AND state IN ('created','processing')
			 RETURNING `+intentColumns, intentID, now)
		intent, err := scanIntent(row)
		if errors.Is(err, pgx.ErrNoRows) {
			changed = false
			out, err = scanIntent(tx.QueryRow(ctx,
				`SELECT `+intentColumns+` FROM payment_intents WHERE id = $1`, intentID))
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			return err
		}
		if err != nil {
			return err
		}
		out = intent
		changed = true
		if err := releaseLocksTx(ctx, tx, intentID, now); err != nil {
			return err
		}
		return insertEvent(ctx, tx, intent.IntentID, events.EventPaymentIntentExpired, events.PaymentIntentExpired{
			IntentID: intent.IntentID,
			OrderNo:  intent.OrderNo,
		}, now)
	})
	return out, changed, err
}

func (p *Postgres) ExpireIntentByRef(ctx context.Context, provider, providerRef string, now time.Time) (domain.PaymentIntent, bool, error) {
	var intentID string
	err := p.pool.QueryRow(ctx,
		`SELECT id FROM payment_intents WHERE provider = $1 AND provider_ref = $2`,
		provider, providerRef).Scan(&intentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PaymentIntent{}, false, domain.ErrNotFound
	}
	if err != nil {
		return domain.PaymentIntent{}, false, err
	}
	return p.ExpireIntent(ctx, intentID, now)
}

func (p *Postgres) DueIntentIDs(ctx context.Context, now time.Time, limit int) ([]string, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id FROM payment_intents
		  WHERE state IN ('created','processing') AND expires_at <= $1
		  ORDER BY expires_at LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (p *Postgres) PollCandidates(ctx context.Context, limit int) ([]domain.PaymentIntent, error) {
	return p.queryIntents(ctx,
		`SELECT `+intentColumns+` FROM payment_intents
		  WHERE state IN ('created','processing') AND provider_ref IS NOT NULL
		  ORDER BY created_at LIMIT $1`, limit)
}

func (p *Postgres) LateWatchCandidates(ctx context.Context, now time.Time, window time.Duration, limit int) ([]domain.PaymentIntent, error) {
	return p.queryIntents(ctx,
		`SELECT `+intentColumns+` FROM payment_intents
		  WHERE provider IN ('usdt_btcpay','usdt_bsc') AND state = 'expired' AND expires_at > $1
		  ORDER BY expires_at LIMIT $2`, now.Add(-window), limit)
}

func (p *Postgres) MarkReviewed(ctx context.Context, intentID string, now time.Time) (domain.PaymentIntent, error) {
	intent, err := scanIntent(p.pool.QueryRow(ctx,
		`UPDATE payment_intents SET reviewed_at = $2, updated_at = $2
		  WHERE id = $1 AND state = 'mismatched'
		 RETURNING `+intentColumns, intentID, now))
	if errors.Is(err, pgx.ErrNoRows) {
		if _, getErr := p.IntentByID(ctx, intentID); getErr != nil {
			return domain.PaymentIntent{}, getErr
		}
		return domain.PaymentIntent{}, domain.ErrStateConflict
	}
	return intent, err
}

func (p *Postgres) ListQuarantine(ctx context.Context, cursor *httpapi.Cursor, limit int) ([]domain.PaymentIntent, error) {
	query := `SELECT ` + intentColumns + ` FROM payment_intents WHERE state = 'mismatched'`
	args := []any{}
	idx := 1
	if cursor != nil {
		query += fmt.Sprintf(" AND (created_at, id::text) < ($%d, $%d)", idx, idx+1)
		args = append(args, cursor.CreatedAt, cursor.ID)
		idx += 2
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC, id::text DESC LIMIT $%d", idx)
	args = append(args, limit+1)
	return p.queryIntents(ctx, query, args...)
}

func (p *Postgres) IntentLock(ctx context.Context, intentID string) (*AmountLockView, error) {
	var view AmountLockView
	err := p.pool.QueryRow(ctx,
		`SELECT currency, locked_amount::text, state, released_at FROM amount_locks
		  WHERE intent_id = $1 ORDER BY expires_at DESC LIMIT 1`, intentID).
		Scan(&view.Currency, &view.LockedAmount, &view.State, &view.ReleasedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	view.LockedAmount = domain.NormalizeAmount(view.LockedAmount)
	return &view, nil
}

const payoutColumns = `payout_no, account_id::text, to_address, chain, amount::text, state,
	COALESCE(tx_hash,''), confirmations, COALESCE(reason,''), created_at`

func scanPayout(row pgx.Row) (domain.Payout, error) {
	var po domain.Payout
	if err := row.Scan(&po.PayoutNo, &po.AccountID, &po.ToAddress, &po.Chain, &po.Amount,
		&po.State, &po.TxHash, &po.Confirmations, &po.Reason, &po.CreatedAt); err != nil {
		return domain.Payout{}, err
	}
	po.Amount = domain.NormalizeAmount(po.Amount)
	return po, nil
}

func (p *Postgres) InsertPayout(ctx context.Context, payout domain.Payout, now time.Time) (domain.Payout, bool, error) {
	var out domain.Payout
	created := false
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		existing, err := scanPayout(tx.QueryRow(ctx,
			`SELECT `+payoutColumns+` FROM payouts WHERE payout_no = $1 FOR UPDATE`, payout.PayoutNo))
		if err == nil {
			out = existing
			created = false
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// Preflight (payment_integration_spec §4.3): confirmed ledger
		// balance minus in-flight payouts must cover the request.
		var sufficient bool
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE((SELECT SUM(delta) FROM hot_wallet_ledger), 0)
			      - COALESCE((SELECT SUM(amount) FROM payouts
			                   WHERE state IN ('requested','signing','broadcast')), 0)
			     >= $1::numeric`, payout.Amount).Scan(&sufficient); err != nil {
			return err
		}
		if !sufficient {
			return domain.ErrInsufficientHotWallet
		}

		row := tx.QueryRow(ctx,
			`INSERT INTO payouts (payout_no, account_id, to_address, chain, amount, state, created_at, updated_at)
			 VALUES ($1, $2::uuid, $3, 'TRON', $4::numeric, 'requested', $5, $5)
			 RETURNING `+payoutColumns,
			payout.PayoutNo, payout.AccountID, payout.ToAddress, payout.Amount, now)
		if out, err = scanPayout(row); err != nil {
			return err
		}
		created = true
		return insertEvent(ctx, tx, payout.PayoutNo, events.EventPayoutRequested, events.PayoutRequested{
			PayoutNo:  out.PayoutNo,
			ToAddress: out.ToAddress,
			Amount:    out.Amount,
		}, now)
	})
	return out, created, err
}

func (p *Postgres) Payout(ctx context.Context, payoutNo string) (domain.Payout, error) {
	payout, err := scanPayout(p.pool.QueryRow(ctx,
		`SELECT `+payoutColumns+` FROM payouts WHERE payout_no = $1`, payoutNo))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Payout{}, domain.ErrNotFound
	}
	return payout, err
}

func (p *Postgres) ConfirmPayout(ctx context.Context, payoutNo string, confirmations int, now time.Time) (domain.Payout, bool, error) {
	var out domain.Payout
	changed := false
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		payout, err := scanPayout(tx.QueryRow(ctx,
			`SELECT `+payoutColumns+` FROM payouts WHERE payout_no = $1 FOR UPDATE`, payoutNo))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		switch payout.State {
		case domain.PayoutStateConfirmed:
			out = payout
			return nil // debit-once replay
		case domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast:
		default:
			return domain.ErrStateConflict
		}
		row := tx.QueryRow(ctx,
			`UPDATE payouts SET state = 'confirmed', confirmations = $2, updated_at = $3
			  WHERE payout_no = $1 RETURNING `+payoutColumns, payoutNo, confirmations, now)
		if out, err = scanPayout(row); err != nil {
			return err
		}
		changed = true
		// Hot wallet debit in the same tx (uq_hotwallet_ref idempotent).
		if _, err := tx.Exec(ctx,
			`INSERT INTO hot_wallet_ledger (id, ref_no, kind, delta, created_at)
			 VALUES ($1, $2, 'payout', -($3::numeric), $4)
			 ON CONFLICT (ref_no) DO NOTHING`,
			uuid.NewString(), payoutNo, out.Amount, now); err != nil {
			return err
		}
		return insertEvent(ctx, tx, payoutNo, events.EventPayoutConfirmed, events.PayoutConfirmed{
			PayoutNo:      payoutNo,
			TxHash:        out.TxHash,
			Confirmations: confirmations,
		}, now)
	})
	return out, changed, err
}

func (p *Postgres) FreezePayout(ctx context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error) {
	return p.transitionPayout(ctx, payoutNo, reason, now, domain.PayoutStateFrozen,
		[]string{domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast},
		func(po domain.Payout) (string, any) {
			return events.EventPayoutFrozen, events.PayoutFrozen{PayoutNo: payoutNo, Reason: reason}
		})
}

func (p *Postgres) FailPayout(ctx context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error) {
	return p.transitionPayout(ctx, payoutNo, reason, now, domain.PayoutStateFailed,
		[]string{domain.PayoutStateRequested, domain.PayoutStateSigning, domain.PayoutStateBroadcast, domain.PayoutStateFrozen},
		func(po domain.Payout) (string, any) {
			return events.EventPayoutFailed, events.PayoutFailed{PayoutNo: payoutNo, Reason: reason}
		})
}

func (p *Postgres) transitionPayout(ctx context.Context, payoutNo, reason string, now time.Time, target string, from []string, eventFn func(domain.Payout) (string, any)) (domain.Payout, error) {
	var out domain.Payout
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		payout, err := scanPayout(tx.QueryRow(ctx,
			`SELECT `+payoutColumns+` FROM payouts WHERE payout_no = $1 FOR UPDATE`, payoutNo))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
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
				out = payout
				return nil // idempotent replay
			}
			return domain.ErrStateConflict
		}
		row := tx.QueryRow(ctx,
			`UPDATE payouts SET state = $2, reason = NULLIF($3,''), updated_at = $4
			  WHERE payout_no = $1 RETURNING `+payoutColumns, payoutNo, target, reason, now)
		if out, err = scanPayout(row); err != nil {
			return err
		}
		eventType, payload := eventFn(out)
		return insertEvent(ctx, tx, payoutNo, eventType, payload, now)
	})
	return out, err
}

func (p *Postgres) ListPayouts(ctx context.Context, state string, cursor *httpapi.Cursor, limit int) ([]domain.Payout, error) {
	query := `SELECT ` + payoutColumns + ` FROM payouts WHERE 1=1`
	args := []any{}
	idx := 1
	if state != "" {
		query += fmt.Sprintf(" AND state = $%d", idx)
		args = append(args, state)
		idx++
	}
	if cursor != nil {
		query += fmt.Sprintf(" AND (created_at, payout_no) < ($%d, $%d)", idx, idx+1)
		args = append(args, cursor.CreatedAt, cursor.ID)
		idx += 2
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC, payout_no DESC LIMIT $%d", idx)
	args = append(args, limit+1)

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Payout
	for rows.Next() {
		payout, err := scanPayout(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, payout)
	}
	return out, rows.Err()
}

func (p *Postgres) HotWalletAvailable(ctx context.Context) (string, error) {
	var available string
	err := p.pool.QueryRow(ctx,
		`SELECT (COALESCE((SELECT SUM(delta) FROM hot_wallet_ledger), 0)
		       - COALESCE((SELECT SUM(amount) FROM payouts
		                    WHERE state IN ('requested','signing','broadcast')), 0))::text`).
		Scan(&available)
	if err != nil {
		return "", err
	}
	return domain.NormalizeAmount(available), nil
}

func (p *Postgres) queryIntents(ctx context.Context, query string, args ...any) ([]domain.PaymentIntent, error) {
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PaymentIntent
	for rows.Next() {
		intent, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, intent)
	}
	return out, rows.Err()
}

func releaseLocksTx(ctx context.Context, tx pgx.Tx, intentID string, now time.Time) error {
	_, err := tx.Exec(ctx,
		`UPDATE amount_locks SET state = 'released', released_at = $2
		  WHERE intent_id = $1 AND state = 'held'`, intentID, now)
	return err
}

func insertEvent(ctx context.Context, tx pgx.Tx, businessKey, eventType string, payload any, at time.Time) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return bus.InsertOutboxTx(ctx, tx, bus.OutboxRow{
		ID:          uuid.NewString(),
		AggregateID: domain.AggregateID(businessKey),
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  at.UTC(),
	})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01"
}
