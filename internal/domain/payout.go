package domain

type Payout struct {
	// Idempotency key + Unique ID
	ClaimId string `json:"claim_id"`
	UserId  string `json:"user_id"`

	// Amount in cents
	AmountCents uint64 `json:"amount_cents"`
	Currency    string `json:"currency"`

	// Company Identification Number (IBAN)
	Destination string `json:"destination"`

	Status PayoutStatus `json:"status"`
}
