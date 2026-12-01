package repository

import (
	"context"
	"errors"

	"gomerce/internal/database"
	"gomerce/internal/model"
)

var ErrPaymentNotPending = errors.New("payment is not pending")

type PaymentRepository struct {
	db database.DBTX
}

func NewPaymentRepository(db database.DBTX) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

func (r *PaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	query := `
		INSERT INTO payments (
			order_id,
			amount,
			status,
			payment_method
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		payment.OrderID,
		payment.Amount,
		payment.Status,
		payment.PaymentMethod,
	).Scan(
		&payment.ID,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
}

func (r *PaymentRepository) MarkAsSuccess(ctx context.Context, orderID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE payments
		SET
			status = 'success',
			paid_at = NOW(),
			updated_at = NOW()
		WHERE order_id = $1
		  AND status = 'pending'
	`, orderID)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrPaymentNotPending
	}

	return nil
}

func (r *PaymentRepository) MarkAsSuccessWithAmount(ctx context.Context, orderID int64, amount int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE payments
		SET
			status = 'success',
			paid_at = NOW(),
			updated_at = NOW()
		WHERE order_id = $1
		  AND amount = $2
		  AND status = 'pending'
	`, orderID, amount)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrPaymentNotPending
	}

	return nil
}


func (r *PaymentRepository) MarkAsFailed(ctx context.Context, orderID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE payments
		SET
			status = 'failed',
			updated_at = NOW()
		WHERE order_id = $1
		  AND status = 'pending'
	`, orderID)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrPaymentNotPending
	}

	return nil
}

