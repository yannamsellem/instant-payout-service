package http

import (
	"encoding/json"
	"net/http"

	"github.com/yannamsellem/instant-payout-service/internal/application"
	"github.com/yannamsellem/instant-payout-service/internal/domain"
)

// PayoutHandler handles REST endpoints for instant payouts
type PayoutHandler struct {
	useCase *application.PayoutUseCase
	repo    domain.PayoutRepository
}

// NewPayoutHandler constructor injects the payout usecase and database repository
func NewPayoutHandler(useCase *application.PayoutUseCase, repo domain.PayoutRepository) *PayoutHandler {
	return &PayoutHandler{
		useCase: useCase,
		repo:    repo,
	}
}

// CreatePayout handles POST /api/v1/payouts requests to trigger a new payout
func (h *PayoutHandler) CreatePayout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserId      string `json:"user_id"`
		AmountCents uint64 `json:"amount_cents"`
		Currency    string `json:"currency"`
		Destination string `json:"destination"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body format", http.StatusBadRequest)
		return
	}

	// Basic validation
	if req.UserId == "" || req.AmountCents <= 0 || req.Currency == "" || req.Destination == "" {
		http.Error(w, "missing required fields or invalid amount", http.StatusBadRequest)
		return
	}

	input := &application.CreatePayoutInput{
		UserId:      req.UserId,
		AmountCents: req.AmountCents,
		Currency:    req.Currency,
		Destination: req.Destination,
	}

	payout, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted) // StatusAccepted indicates the asynchronous payout workflow has started
	json.NewEncoder(w).Encode(payout)
}

// GetPayout handles GET /api/v1/payouts/{id} to retrieve current status
func (h *PayoutHandler) GetPayout(w http.ResponseWriter, r *http.Request) {
	claimId := r.PathValue("id")
	if claimId == "" {
		http.Error(w, "missing payout claim id", http.StatusBadRequest)
		return
	}

	payout, err := h.repo.Read(r.Context(), claimId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if payout == nil {
		http.Error(w, "payout not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payout)
}

// RegisterRoutes registers the handlers onto the standard ServeMux using modern method-matching patterns (Go 1.22+)
func (h *PayoutHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/payouts", h.CreatePayout)
	mux.HandleFunc("GET /api/v1/payouts/{id}", h.GetPayout)
}
