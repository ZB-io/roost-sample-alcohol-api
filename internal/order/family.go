package order

import (
	"strings"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/payment"
)

// ProviderFamily wraps Stripe + PayPal + Mock. Used by the order service
// to pick a provider per order. The interface-family pattern is
// deliberate — the IntegrationAnalyzer should discover `interface_seam`
// here and flag the multi-hop flow as traversing it.
type ProviderFamily struct {
	stripe payment.Provider
	paypal payment.Provider
	mock   payment.Provider
}

// NewProviderFamily constructs a family. Pass nil for `mock` outside
// dev/test.
func NewProviderFamily(stripe, paypal, mock payment.Provider) *ProviderFamily {
	return &ProviderFamily{stripe: stripe, paypal: paypal, mock: mock}
}

// SelectProvider picks a payment provider based on the user's
// jurisdiction + the card BIN (the first few digits of the card number
// reveal the network; here we just look at `cardToken` prefix).
func (f *ProviderFamily) SelectProvider(jurisdiction, cardToken string) payment.Provider {
	if f.mock != nil && strings.HasPrefix(cardToken, "tok_mock_") {
		return f.mock
	}
	// Cross-border → PayPal
	if jurisdiction != "US" && f.paypal != nil {
		return f.paypal
	}
	// Default US → Stripe
	return f.stripe
}
