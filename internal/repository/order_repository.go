package repository

import (
	"context"
	"errors"

	"gomerce/internal/database"
	"gomerce/internal/model"
)

var ErrOrderNotPending = errors.New("order is not pending payment")

type OrderRepository struct {
	db database.DBTX
}

func NewOrderRepository(db database.DBTX) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Create(ctx context.Context, order *model.Order,) error {
	query := `
		INSERT INTO orders (
			user_id,
			status,
			subtotal,
			total
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		order.UserID,
		order.Status,
		order.Subtotal,
		order.Total,
	).Scan(
		&order.ID,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
}

func (r *OrderRepository) MarkAsPaid(ctx context.Context, orderID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE orders
		SET
			status = 'paid',
			updated_at = NOW()
		WHERE id = $1
		  AND status = 'pending_payment'
	`, orderID)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrOrderNotPending
	}

	return nil
}
