// Package payment provides the pluggable payment surface — an interface
// plus concrete Stripe / PayPal / Mock implementations.
package payment

import (
	"context"
	"errors"
	"time"
)

// ChargeRequest is the caller-facing input to a charge. AmountCents is
// integer to avoid float precision landmines; currency is ISO 4217.
type ChargeRequest struct {
	OrderID     string
	UserID      string
	AmountCents int64
	Currency    string
	CardToken   string
	Idempotency string
}

// ChargeResult is the provider's reply. Fields are deliberately
// uniform across providers — the interface hides Stripe/PayPal
// differences.
type ChargeResult struct {
	ProviderID string
	Status     string
	AuthedAt   time.Time
	MaskedPAN  string
}

// ErrDeclined is returned when a provider declines a charge.
var ErrDeclined = errors.New("payment declined")

// ErrProviderDown is returned when a provider is unreachable after
// retries exhaust. Handlers translate to 503.
var ErrProviderDown = errors.New("payment provider unavailable")

// Provider is the pluggable seam. All concrete payment providers
// implement it.
type Provider interface {
	Name() string
	Charge(ctx context.Context, req ChargeRequest) (ChargeResult, error)
}
