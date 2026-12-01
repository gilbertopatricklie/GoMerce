package repository

import (
	"context"
	"encoding/json"

	"gomerce/internal/database"
	"gomerce/internal/model"
)

type PaymentWebhookRepository struct {
	db database.DBTX
}

func NewPaymentWebhookRepository(db database.DBTX) *PaymentWebhookRepository {
	return &PaymentWebhookRepository{
		db: db,
	}
}


func (r *PaymentWebhookRepository) Create(ctx context.Context, event model.PaymentWebhookRequest) (bool, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return false, err
	}

	result, err := r.db.Exec(ctx, `
		INSERT INTO payment_webhook_events (
			event_id,
			event_type,
			order_id,
			payload
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (event_id) DO NOTHING
	`,
		event.EventID,
		event.EventType,
		event.OrderID,
		payload,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}


func (r *PaymentWebhookRepository) MarkAsCompleted(ctx context.Context, eventID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE payment_webhook_events
		SET
			status = 'completed',
			processed_at = NOW()
		WHERE event_id = $1
		  AND status = 'processing'
	`, eventID)

	return err
}
