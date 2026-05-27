package payment

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/yannamsellem/instant-payout-service/internal/domain"
)

type BankPaymentProvider struct {
	failureRate float64
}

func NewBankPaymentProvider(failureRate float64) domain.PaymentProvider {
	return &BankPaymentProvider{failureRate: failureRate}
}

func (p *BankPaymentProvider) Refund(ctx context.Context, payout *domain.Payout) error {
	log.Printf("[BankPaymentProvider] Attempting bank transfer payout for claim: %s, amount: %d %s to destination: %s",
		payout.ClaimId, payout.AmountCents, payout.Currency, payout.Destination)

	// Simulate API call delay
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	// Determine if we should simulate a transient failure (e.g. timeout or connection drop)
	if rand.Float64() < p.failureRate {
		log.Printf("[BankPaymentProvider] [FAILURE] Transient connection error for claim: %s", payout.ClaimId)
		return fmt.Errorf("failed to connect to bank server (transient network error)")
	}

	// Check if IBAN is valid (simple check for demonstration)
	if len(payout.Destination) < 5 {
		log.Printf("[BankPaymentProvider] [FATAL] Invalid destination IBAN: %s", payout.Destination)
		return errors.New("invalid IBAN format: destination is too short")
	}

	log.Printf("[BankPaymentProvider] [SUCCESS] Payout successfully sent for claim: %s", payout.ClaimId)
	return nil
}
