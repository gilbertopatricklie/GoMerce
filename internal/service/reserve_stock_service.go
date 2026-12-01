package service

import (
	"context"
	"fmt"
	"time"

	"gomerce/internal/model"
	"gomerce/internal/repository"
)

type StockReservationService struct {
	repo *repository.StockReservationRepository
}

func  NewStockReservationService(repo *repository.StockReservationRepository) *StockReservationService {
	return &StockReservationService{
		repo: repo,
	}
}

func(s *StockReservationService) Reserve(ctx context.Context, productID int64, quantity int) (*model.StockReservation, error) {
	if productID <= 0 {
		return nil, fmt.Errorf("Invalid product ID")
	}

	if quantity <= 0 {
		return nil, fmt.Errorf("Quantity must be greated than zero")
	}

	return s.repo.Reserve(ctx, productID, quantity, 15*time.Minute)
}

func(s *StockReservationService) Release(ctx context.Context, reservationID int64) error {
	if reservationID <= 0 {
		return fmt.Errorf("Invalid request ID")
	}

	return s.repo.Release(ctx, reservationID)
}