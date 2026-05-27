package workflow

import (
	"time"

	"github.com/yannamsellem/instant-payout-service/internal/domain"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// PayoutWorkflow orchestrates the step-by-step processing of a payout
func PayoutWorkflow(ctx workflow.Context, payout *domain.Payout) error {
	// Configure options for database status updates (fast retries)
	dbAo := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    10 * time.Second,
			MaximumAttempts:    5,
		},
	}

	// Configure options for external payment calls (unstable third-party API)
	paymentAo := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    1 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    10 * time.Second,
			MaximumAttempts:    5, // Try 5 times before giving up
		},
	}

	// 1. Execute Fraud Check (Simulation)
	ctxDB := workflow.WithActivityOptions(ctx, dbAo)
	err := workflow.ExecuteActivity(ctxDB, "CheckFraudActivity", payout.UserId).Get(ctxDB, nil)
	if err != nil {
		// If fraud check fails, transition payout status to FAILED in DB and abort
		_ = workflow.ExecuteActivity(ctxDB, "UpdatePayoutStatusActivity", payout.ClaimId, domain.PayoutStatusFailed).Get(ctxDB, nil)
		return err
	}

	// 2. Transition status to PROCESSING
	err = workflow.ExecuteActivity(ctxDB, "UpdatePayoutStatusActivity", payout.ClaimId, domain.PayoutStatusProcessing).Get(ctxDB, nil)
	if err != nil {
		return err
	}

	// 3. Execute Payment processing (Bank Transfer)
	ctxPayment := workflow.WithActivityOptions(ctx, paymentAo)
	err = workflow.ExecuteActivity(ctxPayment, "ProcessPayoutActivity", payout).Get(ctxPayment, nil)

	// Determine final status
	var finalStatus domain.PayoutStatus
	if err != nil {
		finalStatus = domain.PayoutStatusFailed
	} else {
		finalStatus = domain.PayoutStatusSuccess
	}

	// 4. Transition status to SUCCESS or FAILED
	errUpdate := workflow.ExecuteActivity(ctxDB, "UpdatePayoutStatusActivity", payout.ClaimId, finalStatus).Get(ctxDB, nil)
	if errUpdate != nil {
		return errUpdate
	}

	return err
}
