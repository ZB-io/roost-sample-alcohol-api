# Signup — v2 (Post-compliance, 2023-05)

> Status: **ACTIVE**. Supersedes `signup-v1.md`.

## Scope

After the Q1-2023 legal review, the signup floor was lifted. This version
is the current product truth **for business rules only** — regulatory
requirements live in `compliance/state-regulations.pdf` and take precedence
over anything here.

## Rules

- Users must be **at least 20 years old** to create an account.
- Address is **required** at signup (we need the state to apply jurisdiction).
- Email must be verified via OTP before first order.
- Password minimum length: 10 characters.
- Password maximum length: 72 bytes (bcrypt truncation boundary — see
  `SECURITY.md`).

## Age gate interaction

The age threshold on signup is NOT the purchase threshold. The
`compliance.AgeGate` package applies the more-restrictive of the signup
floor (20) and the purchase floor (21, from regulation) at order time.

## Jurisdictions

- US: apply federal + state rules via `compliance.Jurisdiction.ForState`.
- EU: flag as out-of-scope for v2; v3 will add per-country rules.

## Why 20, not 18?

We raised the signup floor from 18 to 20 to align with the strictest
US state for draft-beer carry-out (Minnesota: 21 for all alcohol; we
chose 20 as the *signup* minimum so account creation is possible before
a user turns 21, and the purchase gate blocks until their actual DOB
crosses 21).

## Known gap

Between 20-year-old signup and 21-year-old purchase, the user sees a
"Not yet eligible to order" screen in the app. Product wants a waitlist
email in v2.1; not in scope here.
