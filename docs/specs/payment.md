# Payment — spec (2023-08)

## Providers

Three providers behind the `payment.Provider` interface:

1. **Stripe** — primary for US cards.
2. **PayPal** — fallback for cross-border.
3. **Mock** — test + dev only. Never routed in prod.

The `order.Service` picks a provider via the `family.SelectProvider`
function, which considers the user's jurisdiction and card BIN.

## PCI requirements

We never store or log the Primary Account Number (PAN). When logging a
card reference, we mask via `payment.Masker.Mask`:

- All but the last 4 digits replaced with `*`.
- Length preserved (so a 16-digit card stays 16 chars).
- Issuer prefix (first 1-2 digits) masked — we do NOT leak brand info in
  logs.

Any code path that calls `fmt.Sprintf("%s", card)` or equivalent on a raw
PAN is a PCI-DSS violation. CI greps for `%s" + card` patterns and
blocks the PR.

## Idempotency

`POST /orders` accepts an `Idempotency-Key` header (UUIDv4). We cache the
first response for 24 hours; a retry with the same key returns the same
status + body.

**Open drift**: the OpenAPI spec in `api/openapi.yaml` declares a stale key
returns `409 Conflict`. The handler currently returns `403 Forbidden` for
that case. Tracking in ticket PAY-1284.

## Retries

- Stripe failures: retry with exponential backoff (1s, 3s, 9s) up to 3 attempts.
- Network timeout: 10s per attempt.
- If all retries fail, the order state becomes `payment_failed` and the
  notification worker emails the user.
