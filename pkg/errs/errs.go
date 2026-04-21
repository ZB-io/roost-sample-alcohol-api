// Package errs is the shared sentinel-error surface. Clients (other
// internal packages AND external API consumers via error-code translation)
// depend on the stability of these sentinels.
package errs

import "errors"

var (
	// ErrNotFound is returned when a lookup misses. Handlers translate to 404.
	ErrNotFound = errors.New("not found")

	// ErrForbidden is returned when the caller is authenticated but not
	// authorized (e.g., BOLA: accessing another user's order). 403.
	ErrForbidden = errors.New("forbidden")

	// ErrConflict is returned for idempotency or state-transition conflicts.
	// Note: spec drift — some handler paths currently return ErrForbidden
	// where the OpenAPI spec declares 409. Tracked in PAY-1284.
	ErrConflict = errors.New("conflict")

	// ErrAgeGate is returned when a user fails the regulatory 21+ check.
	ErrAgeGate = errors.New("age gate failed")

	// ErrJurisdictionBlocked is returned when a state prohibits the
	// requested transaction (e.g., Sunday delivery in a dry county).
	ErrJurisdictionBlocked = errors.New("jurisdiction blocked")

	// ErrRateLimited is returned when the sliding-window limiter rejects
	// a request. Handlers translate to 429.
	ErrRateLimited = errors.New("rate limited")

	// ErrPasswordTooLong is returned when a password exceeds bcrypt's
	// 72-byte truncation boundary. Handlers translate to 400.
	ErrPasswordTooLong = errors.New("password too long (> 72 bytes)")

	// ErrMalformedToken is returned when a JWT fails to parse or has an
	// unexpected signing method.
	ErrMalformedToken = errors.New("malformed token")
)
