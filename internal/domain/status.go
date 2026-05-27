package domain

import (
	"encoding/json"
	"fmt"
)

type PayoutStatus int

const (
	PayoutStatusPending PayoutStatus = iota + 1
	PayoutStatusProcessing
	PayoutStatusSuccess
	PayoutStatusFailed
)

var (
	payoutStatusName = map[PayoutStatus]string{
		PayoutStatusPending:    "PENDING",
		PayoutStatusProcessing: "PROCESSING",
		PayoutStatusSuccess:    "SUCCESS",
		PayoutStatusFailed:     "FAILED",
	}

	payoutStatusValue = map[string]PayoutStatus{
		"PENDING":    PayoutStatusPending,
		"PROCESSING": PayoutStatusProcessing,
		"SUCCESS":    PayoutStatusSuccess,
		"FAILED":     PayoutStatusFailed,
	}
)

func (ps PayoutStatus) String() string {
	return payoutStatusName[ps]
}

func (ps PayoutStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(ps.String())
}

func (ps *PayoutStatus) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}

	value, ok := payoutStatusValue[name]
	if !ok {
		*ps = PayoutStatus(0)
		return fmt.Errorf("%q is not a valid payout status", name)
	}

	*ps = value

	return nil
}
