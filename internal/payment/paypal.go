package payment

import (
	"context"
	"fmt"
	"time"
)

// PayPal is the cross-border / non-card fallback.
type PayPal struct {
	clientID string
	secret   string
	masker   *Masker
}

// NewPayPal constructs a PayPal provider.
func NewPayPal(clientID, secret string) *PayPal {
	return &PayPal{clientID: clientID, secret: secret, masker: &Masker{}}
}

// Name implements Provider.Name.
func (p *PayPal) Name() string { return "paypal" }

// Charge implements Provider.Charge.
func (p *PayPal) Charge(ctx context.Context, req ChargeRequest) (ChargeResult, error) {
	if p.clientID == "" || p.secret == "" {
		return ChargeResult{}, fmt.Errorf("PayPal.Charge: credentials missing")
	}
	if err := ctx.Err(); err != nil {
		return ChargeResult{}, fmt.Errorf("PayPal.Charge: %w", err)
	}
	// Stub: pretend-success. Real code wires to paypal-go SDK.
	return ChargeResult{
		ProviderID: "pp_" + req.Idempotency,
		Status:     "COMPLETED",
		AuthedAt:   time.Now().UTC(),
		MaskedPAN:  p.masker.Mask(req.CardToken),
	}, nil
}
