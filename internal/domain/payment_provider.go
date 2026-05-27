package domain

import "context"

type PaymentProvider interface {
	Refund(context.Context, *Payout) error
}
