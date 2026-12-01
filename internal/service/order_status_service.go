package service

import "gomerce/internal/model"

func CanTransitionOrderStatus(current model.OrderStatus, next model.OrderStatus) bool {
	switch current {
	case model.OrderStatusPendingPayment:
		return next == model.OrderStatusPaid ||
			   next == model.OrderStatusCancelled ||
			   next == model.OrderStatusExpired ||
			   next == model.OrderStatusFailed

	case model.OrderStatusPaid:
		return next == model.OrderStatusCompleted

	default:
		return false
	}
}