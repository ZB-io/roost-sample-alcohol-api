# GDPR — data handling policy

**Type**: internal policy (derived from GDPR).
**Scope**: EU users only. For non-EU users, CCPA / state-level rules apply;
see state-specific compliance docs.

## Personal data we hold

| Field | Purpose | Retention |
|---|---|---|
| Email | authentication, OTP | 7 years after last activity |
| DOB | age verification | for life of account + 30 days after deletion |
| Address | delivery + jurisdiction | 2 years after last order |
| Payment tokens | idempotent retries | 18 months after last order |
| Session tokens | authenticated sessions | 30 minutes (TTL) |
| IP address | rate limiting, fraud | 30 days |

## Right-to-erasure

Users may request deletion via `DELETE /user/me`. On request we:

1. Hard-delete: sessions, IP records.
2. Soft-anonymize: email → `deleted+<sha256 prefix>@roost.example`,
   address → `REDACTED`.
3. Retain: DOB (hashed), payment token refs — kept for financial-records
   compliance for the statutory period.

## Consent

Signup flow presents two checkboxes:
1. "I am 20 years or older" (required — see signup-v2.md).
2. "I consent to data processing for order fulfillment" (required).

A third (optional) checkbox allows marketing emails.

## Known gap

We do not yet support DPO review for automated decisioning; our signup
flow does not make automated decisions beyond the age gate, so this is
low priority.
