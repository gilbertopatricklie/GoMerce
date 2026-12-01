package service

import (
	"context"
	"errors"

	"gomerce/internal/database"
	"gomerce/internal/model"
	"gomerce/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentService struct {
	pool *pgxpool.Pool
}

func NewPaymentService(pool *pgxpool.Pool) *PaymentService {
	return &PaymentService{
		pool: pool,
	}
}

func (s *PaymentService) MarkAsSuccess(ctx context.Context, orderID int64) error {
	return database.WithTransaction(
		ctx,
		s.pool,
		func(tx pgx.Tx) error {
			paymentRepo := repository.NewPaymentRepository(tx)
			orderRepo := repository.NewOrderRepository(tx)

			
			if err := paymentRepo.MarkAsSuccess(
				ctx,
				orderID,
			); err != nil {
				return err
			}

			if err := orderRepo.MarkAsPaid(
				ctx,
				orderID,
			); err != nil {
				return err
			}

			return nil
		},
	)
}


func (s *PaymentService) ProcessWebhook(ctx context.Context, event *model.PaymentWebhookRequest) error {
	return database.WithTransaction(
		ctx,
		s.pool,
		func(tx pgx.Tx) error {
			webhookRepo := repository.NewPaymentWebhookRepository(tx)
			paymentRepo := repository.NewPaymentRepository(tx)
			orderRepo := repository.NewOrderRepository(tx)

			if err := validateWebhookEvent(event); err != nil {
				return err
			}

			created, err := webhookRepo.Create(ctx, *event)
			if err != nil {
				return err
			}

			if !created {
				return nil
			}

			switch event.EventType {
			case "payment.success":

				if err := paymentRepo.MarkAsSuccessWithAmount(
					ctx,
					event.OrderID,
					event.Amount,
				); err != nil {
					return err
				}

				if err := orderRepo.MarkAsPaid(
					ctx,
					event.OrderID,
				); err != nil {
					return err
				}

			case "payment.failed":

				if err := paymentRepo.MarkAsFailed(
					ctx,
					event.OrderID,
				); err != nil {
					return err
				}

			default:
				return errors.New("unsupported webhook event")
			}

			return webhookRepo.MarkAsCompleted(
				ctx,
				event.EventID,
			)
		},
	)
}

func validateWebhookEvent(event *model.PaymentWebhookRequest) error {
    if event.EventID == "" {
        return errors.New("event ID is required")
    }

    if event.OrderID <= 0 {
        return errors.New("invalid order ID")
    }

    if event.Amount <= 0 {
        return errors.New("invalid payment amount")
    }

    switch event.EventType {
    case "payment.success":
        if event.Status != "success" {
            return errors.New("event type and status mismatch")
        }

    case "payment.failed":
        if event.Status != "failed" {
            return errors.New("event type and status mismatch")
        }

    default:
        return errors.New("unsupported webhook event type")
    }

    return nil
}