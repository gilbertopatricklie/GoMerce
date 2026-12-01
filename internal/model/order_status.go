package model

type OrderStatus string

const (
	OrderStatusPendingPayment OrderStatus = "pending_payment"
    OrderStatusPaid           OrderStatus = "paid"
    OrderStatusCompleted      OrderStatus = "completed"
    OrderStatusCancelled      OrderStatus = "cancelled"
    OrderStatusExpired        OrderStatus = "expired"
    OrderStatusFailed         OrderStatus = "failed"
)