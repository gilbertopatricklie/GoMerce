package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gomerce/internal/model"
)

type StockReservationRepository struct {
	db *pgxpool.Pool
}

func NewStockReservationRepository(db *pgxpool.Pool) *StockReservationRepository {
	return &StockReservationRepository{
		db: db,
	}
}

//method to create reservation
func(r *StockReservationRepository) Reserve(ctx context.Context, productID int64, quantity int, duration time.Duration) (*model.StockReservation, error) {
	tx, err := r.db.Begin(ctx)

	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	//check stock directly to db
	result, err := tx.Exec(ctx, `UPDATE products SET reserved_stock = reserved_stock + $1 WHERE id = $2 
								 AND is_active = TRUE AND stock - reserved_stock >= $1`, quantity, productID)

	if err != nil {
		return nil, fmt.Errorf("reserve product stock: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, fmt.Errorf("product not found or stock not enough")
	}

	reservation := &model.StockReservation{}

	err = tx.QueryRow(ctx, `
        INSERT INTO stock_reservations (
            product_id,
            quantity,
            expires_at
        )
        VALUES ($1, $2, NOW() + $3::interval)
        RETURNING id, product_id, quantity, status, expires_at, created_at
    `, productID, quantity, duration.String()).Scan(
        &reservation.ID,
        &reservation.ProductID,
        &reservation.Quantity,
        &reservation.Status,
        &reservation.ExpiresAt,
        &reservation.CreatedAt,
    )

	if err != nil {
		return nil, fmt.Errorf("create stock reservation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit reservation: %w", err)
	}

	return reservation, nil
}

//Method to release reservation
func (r *StockReservationRepository) Release(ctx context.Context, reservationID int64) error {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }
    defer tx.Rollback(ctx)

    var productID int64
    var quantity int

    err = tx.QueryRow(ctx, `SELECT product_id, quantity FROM stock_reservations WHERE id = $1 AND status = 'active'
        					FOR UPDATE`, reservationID).Scan(&productID, &quantity)

    if err != nil {
        if err == pgx.ErrNoRows {
            return fmt.Errorf("active reservation not found")
        }

        return fmt.Errorf("get reservation: %w", err)
    }

    result, err := tx.Exec(ctx, `UPDATE products SET reserved_stock = reserved_stock - $1 WHERE id = $2
          						 AND reserved_stock >= $1`, quantity, productID)

    if err != nil {
        return fmt.Errorf("release product stock: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("reserved stock is inconsistent")
    }

    _, err = tx.Exec(ctx, `UPDATE stock_reservations SET status = 'released', updated_at = NOW() 
						   WHERE id = $1`, reservationID)

    if err != nil {
        return fmt.Errorf("update reservation status: %w", err)
    }

    return tx.Commit(ctx)
}
