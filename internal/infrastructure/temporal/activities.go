package temporal

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yannamsellem/instant-payout-service/internal/domain"
)

// PayoutActivities holds the dependencies required to execute workflow activities
type PayoutActivities struct {
	repo         domain.PayoutRepository
	bankProvider domain.PaymentProvider
}

// NewPayoutActivities constructor injects domain repository and payment provider
func NewPayoutActivities(
	repo domain.PayoutRepository,
	bankProvider domain.PaymentProvider,
) *PayoutActivities {
	return &PayoutActivities{
		repo:         repo,
		bankProvider: bankProvider,
	}
}

// UpdatePayoutStatusActivity updates the status of the payout in the database
func (a *PayoutActivities) UpdatePayoutStatusActivity(ctx context.Context, claimId string, status domain.PayoutStatus) error {
	log.Printf("[Activity] Transitioning claim %s to status: %s", claimId, status)
	if err := a.repo.UpdateStatus(ctx, claimId, status); err != nil {
		return fmt.Errorf("failed to update status in database: %w", err)
	}
	return nil
}

// ProcessPayoutActivity handles executing the payment transfer through the bank provider
func (a *PayoutActivities) ProcessPayoutActivity(ctx context.Context, payout *domain.Payout) error {
	log.Printf("[Activity] Processing bank transfer payment for claim %s with destination: %s", payout.ClaimId, payout.Destination)

	if err := a.bankProvider.Refund(ctx, payout); err != nil {
		return err
	}

	return nil
}

// CheckFraudActivity simulates a fraud check validating if the user isn't blacklisted
func (a *PayoutActivities) CheckFraudActivity(ctx context.Context, userId string) error {
	log.Printf("[Activity] Initiating fraud check for user: %s", userId)

	// Simulate latency
	select {
	case <-time.After(150 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	// Simple simulation: fail if user ID is 'blacklist-user' or 'fraud-user'
	if userId == "blacklist-user" || userId == "fraud-user" {
		log.Printf("[Activity] [FATAL] User %s is blacklisted!", userId)
		return fmt.Errorf("user is blacklisted (fraud check failed)")
	}

	log.Printf("[Activity] [SUCCESS] Fraud check passed for user: %s", userId)
	return nil
}
