package payment

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Stripe is a stripped-down stub of a Stripe client. In production this
// wraps github.com/stripe/stripe-go/v76; here we just ape the retry +
// backoff + panic-recovery surface we want the SecurityAnalyzer / unit
// tests to see.
type Stripe struct {
	client      *http.Client
	apiKey      string
	masker      *Masker
	maxAttempts int
}

// NewStripe constructs a Stripe client. maxAttempts must be >= 1.
func NewStripe(apiKey string) *Stripe {
	return &Stripe{
		client:      &http.Client{Timeout: 10 * time.Second},
		apiKey:      apiKey,
		masker:      &Masker{},
		maxAttempts: 3,
	}
}

// Name implements Provider.Name.
func (s *Stripe) Name() string { return "stripe" }

// Charge implements Provider.Charge. Retries on transient errors with
// exponential backoff. Recovers from panics in the underlying HTTP
// layer (defensive — we have seen this once in prod with a bad JSON
// decode).
func (s *Stripe) Charge(ctx context.Context, req ChargeRequest) (result ChargeResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("Stripe.Charge recovered from panic: %v", r)
		}
	}()

	if s.apiKey == "" {
		return ChargeResult{}, fmt.Errorf("Stripe.Charge: api key missing")
	}
	if req.AmountCents <= 0 {
		return ChargeResult{}, fmt.Errorf("Stripe.Charge: non-positive amount %d", req.AmountCents)
	}

	backoff := time.Second
	var lastErr error
	for attempt := 1; attempt <= s.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return ChargeResult{}, fmt.Errorf("Stripe.Charge: %w", err)
		}
		result, lastErr = s.doCharge(ctx, req)
		if lastErr == nil {
			return result, nil
		}
		if errors.Is(lastErr, ErrDeclined) {
			// Declines don't retry.
			return ChargeResult{}, lastErr
		}
		if attempt < s.maxAttempts {
			select {
			case <-ctx.Done():
				return ChargeResult{}, ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 3
		}
	}
	return ChargeResult{}, fmt.Errorf("Stripe.Charge exhausted retries: %w", ErrProviderDown)
}

// doCharge is the single-attempt HTTP call. Stub: returns a canned
// success result; production wires to the real stripe-go SDK.
func (s *Stripe) doCharge(_ context.Context, req ChargeRequest) (ChargeResult, error) {
	return ChargeResult{
		ProviderID: "ch_stripe_" + req.Idempotency,
		Status:     "succeeded",
		AuthedAt:   time.Now().UTC(),
		MaskedPAN:  s.masker.Mask(req.CardToken),
	}, nil
}
