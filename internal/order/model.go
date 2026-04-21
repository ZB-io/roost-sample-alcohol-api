package order

import "time"

// Status is the order lifecycle state.
type Status string

const (
	StatusDraft         Status = "draft"
	StatusReserved      Status = "reserved"
	StatusPaid          Status = "paid"
	StatusFulfilled     Status = "fulfilled"
	StatusDelivered     Status = "delivered"
	StatusCompleted     Status = "completed"
	StatusCancelled     Status = "cancelled"
	StatusPaymentFailed Status = "payment_failed"
)

// Order is the domain object.
type Order struct {
	ID          string
	UserID      string
	Status      Status
	AmountCents int64
	Currency    string
	SKU         string
	ZipCode     string
	Category    string // "beer" | "wine" | "spirits"
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PlaceRequest is the request body for POST /orders.
type PlaceRequest struct {
	SKU             string `json:"sku"`
	AmountCents     int64  `json:"amount_cents"`
	Currency        string `json:"currency"`
	CardToken       string `json:"card_token"`
	IdempotencyKey  string `json:"-"` // from header, not body
	Category        string `json:"category"`
	ZipCode         string `json:"zip_code"`
}
