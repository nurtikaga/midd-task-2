package repo

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nurtikaga/midd-task-2/domain"
)

// OrderRepo is the Postgres implementation of contracts.OrderRepository.
type OrderRepo struct {
	db *sql.DB
}

// New creates a new OrderRepo backed by the given *sql.DB.
func New(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) Retrieve(ctx context.Context, orderID string) (*domain.Order, error) {
	const q = `SELECT id, customer_id, status, total_cents, created_at FROM orders WHERE id = $1`
	row := r.db.QueryRowContext(ctx, q, orderID)

	var o domain.Order
	if err := row.Scan(&o.ID, &o.CustomerID, &o.Status, &o.TotalCents, &o.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order %q not found", orderID)
		}
		return nil, fmt.Errorf("retrieve order: %w", err)
	}
	return &o, nil
}

func (r *OrderRepo) Update(ctx context.Context, order *domain.Order) error {
	const q = `UPDATE orders SET customer_id=$1, status=$2, total_cents=$3 WHERE id=$4`
	_, err := r.db.ExecContext(ctx, q, order.CustomerID, order.Status, order.TotalCents, order.ID)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}
	return nil
}

// CompleteInTx wraps the status update in a transaction so partial writes
// can never leak through.
func (r *OrderRepo) CompleteInTx(ctx context.Context, order *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const q = `UPDATE orders SET status=$1 WHERE id=$2`
	if _, err = tx.ExecContext(ctx, q, order.Status, order.ID); err != nil {
		return fmt.Errorf("complete order in tx: %w", err)
	}

	return tx.Commit()
}

// TransferInTx atomically updates the customer and records the audit log.
// If the audit log write fails the order update is also rolled back —
// fixing the transaction integrity bug from the original code.
func (r *OrderRepo) TransferInTx(ctx context.Context, order *domain.Order, newCustomerID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const updateQ = `UPDATE orders SET customer_id=$1 WHERE id=$2`
	if _, err = tx.ExecContext(ctx, updateQ, order.CustomerID, order.ID); err != nil {
		return fmt.Errorf("transfer update: %w", err)
	}

	const auditQ = `INSERT INTO audit_logs (order_id, event, payload, created_at) VALUES ($1,$2,$3,$4)`
	if _, err = tx.ExecContext(ctx, auditQ, order.ID, "TRANSFERRED", newCustomerID, time.Now()); err != nil {
		return fmt.Errorf("audit log: %w", err)
	}

	return tx.Commit()
}
