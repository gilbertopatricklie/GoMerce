package model

import "time"

type StockReservation struct {
	ID        int64     `json:"id"`
    ProductID int64     `json:"product_id"`
    Quantity  int       `json:"quantity"`
    Status    string    `json:"status"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}