package domain

import "context"

type PayoutRepository interface {
	Create(context.Context, *Payout) error
	Read(context.Context, string) (*Payout, error)
	UpdateStatus(context.Context, string, PayoutStatus) error
}
