package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/yannamsellem/instant-payout-service/internal/domain"
	"gorm.io/gorm"
)

type gormPayoutRepository struct {
	db *gorm.DB
}

func NewGormPayoutRepository(db *gorm.DB) domain.PayoutRepository {
	return &gormPayoutRepository{db: db}
}

func (r *gormPayoutRepository) Create(ctx context.Context, payout *domain.Payout) error {
	if err := r.db.WithContext(ctx).Create(fromDomain(payout)).Error; err != nil {
		return fmt.Errorf("failed to create payout in db: %w", err)
	}
	return nil
}

func (r *gormPayoutRepository) Read(ctx context.Context, claimId string) (*domain.Payout, error) {
	var payout PayoutModel
	if err := r.db.WithContext(ctx).First(&payout, "claim_id = ?", claimId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read payout from db: %w", err)
	}
	return payout.toDomain(), nil
}

func (r *gormPayoutRepository) UpdateStatus(ctx context.Context, claimId string, status domain.PayoutStatus) error {
	err := r.db.WithContext(ctx).Model(&domain.Payout{}).
		Where("claim_id = ?", claimId).
		Update("status", status).Error
	if err != nil {
		return fmt.Errorf("failed to update payout status in db: %w", err)
	}
	return nil
}
