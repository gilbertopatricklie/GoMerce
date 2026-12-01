package model

type PaymentWebhookRequest struct {
	EventID   string `json:"event_id" binding:"required"`
	EventType string `json:"event_type" binding:"required,oneof=payment.success payment.failed"`
	OrderID   int64  `json:"order_id" binding:"required,gt=0"`
	Amount    int64  `json:"amount" binding:"required,gt=0"`
	Status    string `json:"status" binding:"required,oneof=success failed"`
}
