package service

import "gomerce/internal/model"

func CanTransitionPaymentStatus(current model.PaymentStatus, next model.PaymentStatus) bool {
	switch current {
	case model.PaymentStatusPending:
		return next == model.PaymentStatusSuccess ||
			   next == model.PaymentStatusFailed ||
			   next == model.PaymentStatusExpired

	default:
		return false
	}
}