# PCI-DSS — internal policy

**Type**: internal policy (not regulatory).
**Scope**: derived from PCI-DSS v4.0, scoped to SAQ-A — we never touch
the raw PAN, we only handle tokenized references from our payment
providers.

## Non-negotiables

1. **No PAN in logs, stack traces, or error responses.** Ever.
2. **Masking**: first 6 + last 4 of a PAN is the maximum we may display.
   Our internal `payment.Masker.Mask` is stricter — last 4 only.
3. **Tokenization**: all card references in our database are provider-issued
   tokens (e.g. `pm_1234abcd` for Stripe). We do NOT persist PANs, even
   encrypted.
4. **Transit**: all communication to provider APIs is HTTPS with TLS 1.2+.
   No plaintext.
5. **Key rotation**: JWT signing key rotates every 90 days. Rotation
   procedure is in the ops runbook.
6. **Logging of payment state transitions is mandatory.** We log the
   `order_id`, `provider`, `status`, and `masked_pan` — nothing else from
   the payment context.

## Scope of this repo

This sample code demonstrates the masking helper and the tokenization
invariant. Actual PCI audit applies to the production deployment, not
this fixture.
