package order

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/compliance"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/notify"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/payment"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/user"
	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// Service orchestrates order placement across user verification,
// jurisdiction, payment, and notification. It owns the multi-hop flow
// that the IntegrationAnalyzer should exercise end-to-end.
type Service struct {
	users     *user.Service
	providers *ProviderFamily
	notifier  *notify.Enqueuer

	mu     sync.Mutex
	byID   map[string]*Order // in-memory order store (stub)
	byIdem map[string]*Order // idempotency-key cache
}

// NewService constructs a Service.
func NewService(users *user.Service, providers *ProviderFamily, notifier *notify.Enqueuer) *Service {
	return &Service{
		users:     users,
		providers: providers,
		notifier:  notifier,
		byID:      make(map[string]*Order),
		byIdem:    make(map[string]*Order),
	}
}

// Place places an order for `userID` with `req`.
//
// Flow (see docs/specs/order-lifecycle.md):
//  1. Verify age (regulatory floor — compliance.AgeGate).
//  2. Check jurisdiction (state-level overlay).
//  3. Idempotency check.
//  4. Reserve inventory (stubbed; always succeeds here).
//  5. Charge via selected payment provider.
//  6. Persist as paid.
//  7. Enqueue notification.
func (s *Service) Place(ctx context.Context, userID, jurisdiction string, req PlaceRequest) (*Order, error) {
	// Step 1: age gate (regulatory).
	if err := s.users.VerifyAge(ctx, userID); err != nil {
		return nil, fmt.Errorf("Place: %w", err)
	}

	// Step 2: jurisdiction overlay.
	jur := compliance.NewJurisdiction(jurisdiction)
	if err := jur.CheckOrderAllowed(time.Now().UTC(), req.ZipCode, req.Category); err != nil {
		return nil, fmt.Errorf("Place: %w", err)
	}

	// Step 3: idempotency.
	s.mu.Lock()
	if req.IdempotencyKey != "" {
		if existing, ok := s.byIdem[req.IdempotencyKey]; ok {
			s.mu.Unlock()
			return existing, nil
		}
	}
	s.mu.Unlock()

	// Step 4-5: charge via selected provider.
	prov := s.providers.SelectProvider(jurisdiction, req.CardToken)
	chargeReq := payment.ChargeRequest{
		UserID:      userID,
		AmountCents: req.AmountCents,
		Currency:    req.Currency,
		CardToken:   req.CardToken,
		Idempotency: req.IdempotencyKey,
	}
	res, err := prov.Charge(ctx, chargeReq)
	if err != nil {
		return nil, fmt.Errorf("Place: payment via %s failed: %w", prov.Name(), err)
	}

	// Step 6: persist.
	now := time.Now().UTC()
	ord := &Order{
		ID:          newOrderID(),
		UserID:      userID,
		Status:      StatusPaid,
		AmountCents: req.AmountCents,
		Currency:    req.Currency,
		SKU:         req.SKU,
		ZipCode:     req.ZipCode,
		Category:    req.Category,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.mu.Lock()
	s.byID[ord.ID] = ord
	if req.IdempotencyKey != "" {
		s.byIdem[req.IdempotencyKey] = ord
	}
	s.mu.Unlock()

	// Step 7: enqueue notification (non-blocking).
	_ = s.notifier.Enqueue(notify.Event{
		Kind:    "order.paid",
		UserID:  userID,
		OrderID: ord.ID,
		Amount:  ord.AmountCents,
		Note:    fmt.Sprintf("masked=%s provider=%s", res.MaskedPAN, prov.Name()),
	})

	return ord, nil
}

// Get returns the order — but ONLY if the caller owns it. The BOLA gate
// in order/handler.go calls this via auth.AuthorizeOwnership first.
func (s *Service) Get(_ context.Context, orderID string) (*Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.byID[orderID]
	if !ok {
		return nil, fmt.Errorf("Get(%q): %w", orderID, errs.ErrNotFound)
	}
	return o, nil
}

// Cancel moves an order from reserved/paid → cancelled. Returns
// ErrConflict if not eligible for cancellation.
func (s *Service) Cancel(_ context.Context, orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.byID[orderID]
	if !ok {
		return fmt.Errorf("Cancel(%q): %w", orderID, errs.ErrNotFound)
	}
	if o.Status != StatusReserved && o.Status != StatusPaid {
		return fmt.Errorf("Cancel(%q): %w (status=%s)", orderID, errs.ErrConflict, o.Status)
	}
	o.Status = StatusCancelled
	o.UpdatedAt = time.Now().UTC()
	return nil
}

func newOrderID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "ord_" + hex.EncodeToString(b)
}
