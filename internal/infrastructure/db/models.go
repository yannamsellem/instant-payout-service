package db

import (
	"time"

	"github.com/yannamsellem/instant-payout-service/internal/domain"
	"gorm.io/gorm"
)

type PayoutModel struct {
	ClaimId string `gorm:"column:claim_id;primaryKey"`
	UserId  string `gorm:"column:user_id;not null"`

	/// Amount in cents
	AmountCents uint64 `gorm:"column:amount_cents;not null"`
	Currency    string `gorm:"column:currency;not null"`

	/// Company Identification Number (IBAN)
	Destination string `gorm:"column:destination;not null"`

	Status int `gorm:"type:smallint;column:status;not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func fromDomain(d *domain.Payout) *PayoutModel {
	return &PayoutModel{
		ClaimId:     d.ClaimId,
		UserId:      d.UserId,
		AmountCents: d.AmountCents,
		Currency:    d.Currency,
		Destination: d.Destination,
		Status:      int(d.Status),
	}
}

func (m PayoutModel) TableName() string {
	return "payouts"
}

func (m PayoutModel) toDomain() *domain.Payout {
	return &domain.Payout{
		ClaimId:     m.ClaimId,
		UserId:      m.UserId,
		AmountCents: m.AmountCents,
		Currency:    m.Currency,
		Destination: m.Destination,
		Status:      domain.PayoutStatus(m.Status),
	}
}
