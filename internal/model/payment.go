package model

import "time"

type PaymentStatus string

const (
    PaymentStatusPending PaymentStatus = "pending"
    PaymentStatusSuccess PaymentStatus = "success"
    PaymentStatusFailed  PaymentStatus = "failed"
    PaymentStatusExpired PaymentStatus = "expired"
)

type Payment struct {
    ID            int64         `json:"id"`
    OrderID       int64         `json:"order_id"`
    Amount        int64         `json:"amount"`
    Status        PaymentStatus `json:"status"`
    PaymentMethod string        `json:"payment_method"`
    PaidAt        *time.Time    `json:"paid_at"`
    CreatedAt     time.Time     `json:"created_at"`
    UpdatedAt     time.Time     `json:"updated_at"`
}