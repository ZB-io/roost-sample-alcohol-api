# Security

## Threat model

This service handles user PII (DOB, address) and payment card references
(tokens, not raw PANs). The main threats:

| Threat | Asset | Surface | Current control |
|---|---|---|---|
| BOLA | other users' orders | `GET /orders/{id}` | JWT userID must match `order.UserID` |
| Brute-force login | credentials | `POST /login` | Sliding-window rate limit (per IP + per user) |
| Session theft | session tokens | `Authorization: Bearer ...` | HS256 JWT, 30-minute TTL, revocation list on logout |
| Card data exposure | PAN | logs, error responses | `payment.masker.Mask` — only last 4 digits in any output |
| Age-gate bypass | regulated purchase | signup, order | `compliance.AgeGate.Check` — regulatory floor, not user-editable |
| Password-length bypass | weak credentials | signup | bcrypt cost 14; passwords > 72 bytes are rejected at handler |
| Mass assignment | role escalation | signup body | explicit allow-list on signup payload (no `is_admin` from client) |

## Known edges + mitigations

- **bcrypt 72-byte truncation**: passwords longer than 72 bytes have their
  tail silently truncated by `golang.org/x/crypto/bcrypt`. The signup
  handler rejects with 400 before calling `HashPassword` — see
  `internal/auth/bcrypt.go:HashPassword`.
- **JWT parse malformed**: we call `jwt.ParseWithClaims` with an explicit
  signing-method allow-list (HS256 only) to avoid the "alg:none" class.
- **Ownership gate**: ALWAYS compare `claims.Subject == order.UserID` using
  constant-time equality (`subtle.ConstantTimeCompare`). The handler in
  `internal/order/handler.go` does this.

## Known drift

- `api/openapi.yaml` declares `409 Conflict` for a stale-idempotency-key
  collision on `POST /orders`. The handler actually returns `403 Forbidden`
  for that case — this is a known drift that should be fixed in the next
  cycle. The APIContract analyzer should flag this.

## Not yet mitigated

- CSRF on form POSTs — we only accept JSON + bearer auth, so CSRF is
  mitigated in practice, but we don't set `SameSite=strict` cookies.
- Timing side-channels on `POST /login` — we don't compare constant-time
  on the user-lookup step, so an attacker can distinguish "user exists but
  wrong password" from "user does not exist" by response time.
