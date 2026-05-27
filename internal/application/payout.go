package application

import (
	"context"
	"fmt"
	"strconv"

	"github.com/yannamsellem/instant-payout-service/internal/application/workflow"
	"github.com/yannamsellem/instant-payout-service/internal/domain"
	"github.com/yannamsellem/instant-payout-service/internal/utils"
	"go.temporal.io/sdk/client"
)

// CreatePayoutInput defines parameters needed to request a payout
type CreatePayoutInput struct {
	UserId      string
	AmountCents uint64
	Currency    string
	Destination string
}

// PayoutUseCase encapsulates business orchestration dependencies
type PayoutUseCase struct {
	repo           domain.PayoutRepository
	temporalClient client.Client
}

// NewPayoutUseCase creates a new payout usecase instance
func NewPayoutUseCase(repo domain.PayoutRepository, temporalClient client.Client) *PayoutUseCase {
	return &PayoutUseCase{
		repo:           repo,
		temporalClient: temporalClient,
	}
}

// Execute performs DB insertion and initiates the Temporal workflow if the payout is new
func (uc *PayoutUseCase) Execute(ctx context.Context, input *CreatePayoutInput) (*domain.Payout, error) {
	// Generate unique hash (idempotency key) for the payout
	claimId := utils.Hash(
		input.UserId,
		strconv.FormatUint(input.AmountCents, 10),
		input.Currency,
		input.Destination,
	)

	// Idempotency: Check if the payout is already registered
	exist, err := uc.repo.Read(ctx, claimId)
	if err != nil {
		return nil, fmt.Errorf("failed to query existing payout: %w", err)
	}
	if exist != nil {
		return exist, nil
	}

	// Create and persist initial pending payout entity
	payout := &domain.Payout{
		ClaimId:     claimId,
		UserId:      input.UserId,
		AmountCents: input.AmountCents,
		Currency:    input.Currency,
		Destination: input.Destination,
		Status:      domain.PayoutStatusPending,
	}

	if err := uc.repo.Create(ctx, payout); err != nil {
		return nil, fmt.Errorf("failed to save pending payout: %w", err)
	}

	// Trigger asynchronous orchestration workflow in Temporal
	workflowOptions := client.StartWorkflowOptions{
		ID:        payout.ClaimId,
		TaskQueue: "payout-task-queue",
	}

	// Reference PayoutWorkflow function directly for compile-time safety
	_, err = uc.temporalClient.ExecuteWorkflow(ctx, workflowOptions, workflow.PayoutWorkflow, payout)
	if err != nil {
		return nil, fmt.Errorf("failed to trigger payout workflow: %w", err)
	}

	return payout, nil
}
