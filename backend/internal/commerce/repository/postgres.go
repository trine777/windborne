package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/db"
	"github.com/windborne/backend/internal/shared/events"
)

// Postgres implements Repository on commerce_db (migration_plan §2).
type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

const orderColumns = `order_no, account_id, product_id, kind, status, amount::text, currency,
	snapshot, pay_info, COALESCE(intent_id::text, ''), created_at, paid_at, fulfilled_at`

func scanOrder(row pgx.Row) (domain.Order, error) {
	var o domain.Order
	var snapshot []byte
	var payInfo []byte
	if err := row.Scan(&o.OrderNo, &o.AccountID, &o.ProductID, &o.Kind, &o.Status, &o.Amount,
		&o.Currency, &snapshot, &payInfo, &o.IntentID, &o.CreatedAt, &o.PaidAt, &o.FulfilledAt); err != nil {
		return domain.Order{}, err
	}
	o.Amount = domain.NormalizeAmount(o.Amount)
	if len(snapshot) > 0 {
		_ = json.Unmarshal(snapshot, &o.Snapshot)
	}
	if len(payInfo) > 0 {
		var pi domain.PayInfo
		if err := json.Unmarshal(payInfo, &pi); err == nil {
			o.PayInfo = &pi
		}
	}
	return o, nil
}

func (p *Postgres) SeedProducts(ctx context.Context, products []domain.Product) error {
	for _, product := range products {
		grantSpec, err := json.Marshal(product.GrantSpec)
		if err != nil {
			return err
		}
		_, err = p.pool.Exec(ctx,
			`INSERT INTO products (id, kind, price, currency, grant_spec, asset_ref, purchasable)
			 VALUES ($1, $2, $3::numeric, $4, $5, NULLIF($6,''), $7)
			 ON CONFLICT (id) DO NOTHING`,
			product.ID, product.Kind, product.Price, product.Currency, grantSpec, product.AssetRef, product.Purchasable)
		if err != nil {
			return fmt.Errorf("seed product %s: %w", product.ID, err)
		}
	}
	return nil
}

func (p *Postgres) Product(ctx context.Context, id string) (domain.Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Product{}, domain.ErrNotFound
	}
	var product domain.Product
	var grantSpec []byte
	var assetRef *string
	err := p.pool.QueryRow(ctx,
		`SELECT id, kind, price::text, currency, grant_spec, asset_ref, purchasable
		   FROM products WHERE id = $1`, id).
		Scan(&product.ID, &product.Kind, &product.Price, &product.Currency, &grantSpec, &assetRef, &product.Purchasable)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Product{}, err
	}
	product.Price = domain.NormalizeAmount(product.Price)
	if assetRef != nil {
		product.AssetRef = *assetRef
	}
	_ = json.Unmarshal(grantSpec, &product.GrantSpec)
	return product, nil
}

func (p *Postgres) InsertPlacedOrder(ctx context.Context, order domain.Order) error {
	snapshot, err := json.Marshal(order.Snapshot)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx,
		`INSERT INTO orders (order_no, account_id, product_id, kind, status, amount, currency, snapshot, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, 'placed', $5::numeric, $6, $7, $8, $8)`,
		order.OrderNo, order.AccountID, order.ProductID, order.Kind, order.Amount, order.Currency, snapshot, order.CreatedAt)
	return err
}

func (p *Postgres) AttachPayInfo(ctx context.Context, orderNo, intentID string, payInfo domain.PayInfo, now time.Time) (domain.Order, error) {
	var out domain.Order
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		payInfoJSON, err := json.Marshal(payInfo)
		if err != nil {
			return err
		}
		row := tx.QueryRow(ctx,
			`UPDATE orders SET pay_info = $2, intent_id = NULLIF($3,'')::uuid, updated_at = $4
			  WHERE order_no = $1
			 RETURNING `+orderColumns, orderNo, payInfoJSON, intentID, now)
		out, err = scanOrder(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		return insertEvent(ctx, tx, out.OrderNo, events.EventOrderPlaced, domain.PlacedEvent(out), now)
	})
	return out, err
}

func (p *Postgres) Order(ctx context.Context, orderNo string) (domain.Order, error) {
	order, err := scanOrder(p.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE order_no = $1`, orderNo))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	return order, err
}

func (p *Postgres) MarkPaidFulfilled(ctx context.Context, orderNo string, now time.Time) (MarkPaidResult, error) {
	var result MarkPaidResult
	err := db.RunSerializable(ctx, p.pool, func(tx pgx.Tx) error {
		order, err := scanOrder(tx.QueryRow(ctx,
			`SELECT `+orderColumns+` FROM orders WHERE order_no = $1 FOR UPDATE`, orderNo))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		result = MarkPaidResult{Order: order}
		if order.Status == domain.OrderStatusFulfilled {
			return nil // replay no-op
		}
		result.PaidNow = order.PaidAt == nil
		result.FulfilledNow = true
		paidAt := order.PaidAt
		if paidAt == nil {
			paidAt = &now
		}
		row := tx.QueryRow(ctx,
			`UPDATE orders SET status = 'fulfilled', paid_at = $2, fulfilled_at = $3, updated_at = $3
			  WHERE order_no = $1
			 RETURNING `+orderColumns, orderNo, paidAt, now)
		if result.Order, err = scanOrder(row); err != nil {
			return err
		}
		return insertEvent(ctx, tx, orderNo, events.EventOrderFulfilled, domain.FulfilledEvent(result.Order), now)
	})
	return result, err
}

func (p *Postgres) ExpireOrder(ctx context.Context, orderNo string, now time.Time) (domain.Order, bool, error) {
	order, err := scanOrder(p.pool.QueryRow(ctx,
		`UPDATE orders SET status = 'expired', updated_at = $2
		  WHERE order_no = $1 AND status = 'placed'
		 RETURNING `+orderColumns, orderNo, now))
	if errors.Is(err, pgx.ErrNoRows) {
		// Not placed (already paid/fulfilled/expired) or unknown.
		existing, getErr := p.Order(ctx, orderNo)
		if getErr != nil {
			return domain.Order{}, false, getErr
		}
		return existing, false, nil
	}
	if err != nil {
		return domain.Order{}, false, err
	}
	return order, true, nil
}

func (p *Postgres) SweepExpired(ctx context.Context, before, now time.Time, limit int) (int, error) {
	tag, err := p.pool.Exec(ctx,
		`UPDATE orders SET status = 'expired', updated_at = $2
		  WHERE order_no IN (
			SELECT order_no FROM orders
			 WHERE status = 'placed' AND created_at < $1
			 ORDER BY created_at LIMIT $3)`,
		before, now, limit)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (p *Postgres) PaidOrderByAsset(ctx context.Context, accountID, assetRef string) (domain.Order, error) {
	order, err := scanOrder(p.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders
		  WHERE account_id = $1
		    AND snapshot->>'asset_ref' = $2
		    AND status IN ('paid','fulfilled')
		  ORDER BY created_at DESC LIMIT 1`, accountID, assetRef))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	return order, err
}

func (p *Postgres) ListOrders(ctx context.Context, q ListQuery) ([]domain.Order, error) {
	query := `SELECT ` + orderColumns + ` FROM orders WHERE 1=1`
	args := []any{}
	idx := 1
	if q.AccountID != "" {
		query += fmt.Sprintf(" AND account_id = $%d", idx)
		args = append(args, q.AccountID)
		idx++
	}
	if q.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, q.Status)
		idx++
	}
	if q.Cursor != nil {
		query += fmt.Sprintf(" AND (created_at, order_no) < ($%d, $%d)", idx, idx+1)
		args = append(args, q.Cursor.CreatedAt, q.Cursor.ID)
		idx += 2
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC, order_no DESC LIMIT $%d", idx)
	args = append(args, q.Limit+1)

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Order
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, order)
	}
	return out, rows.Err()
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
