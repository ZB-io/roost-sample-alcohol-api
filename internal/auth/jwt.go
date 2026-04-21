package auth

import (
	"crypto/subtle"
	"fmt"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
	"github.com/golang-jwt/jwt/v5"
)

// TokenTTL is the lifetime of an issued session token.
const TokenTTL = 30 * time.Minute

// Claims are the JWT payload we sign.
type Claims struct {
	UserID       string `json:"sub"`
	Jurisdiction string `json:"jur"`
	jwt.RegisteredClaims
}

// TokenIssuer signs and parses session tokens. A single global issuer
// exists per process; rotation is out-of-band via the ops runbook.
type TokenIssuer struct {
	secret []byte
}

// NewTokenIssuer constructs a TokenIssuer. Secret must be at least 32
// bytes; a shorter secret panics at construction time (we want the
// misconfiguration to be loud, not a silent HS256 weakness).
func NewTokenIssuer(secret []byte) *TokenIssuer {
	if len(secret) < 32 {
		panic("auth.NewTokenIssuer: secret must be at least 32 bytes")
	}
	return &TokenIssuer{secret: secret}
}

// Issue mints a token for the given user + jurisdiction.
func (t *TokenIssuer) Issue(userID, jurisdiction string) (string, error) {
	now := time.Now().UTC()
	claims := &Claims{
		UserID:       userID,
		Jurisdiction: jurisdiction,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   userID,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("Issue: %w", err)
	}
	return signed, nil
}

// Parse validates a token and returns its claims. Enforces the HS256
// allow-list to prevent the "alg:none" attack class.
func (t *TokenIssuer) Parse(raw string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) {
		if tok.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected alg %q: %w", tok.Method.Alg(), errs.ErrMalformedToken)
		}
		return t.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("Parse: %w", err)
	}
	if !tok.Valid {
		return nil, fmt.Errorf("Parse: %w", errs.ErrMalformedToken)
	}
	return claims, nil
}

// AuthorizeOwnership returns nil when the claims' Subject matches the
// expected owner (constant-time comparison), or ErrForbidden otherwise.
// Used by the order handler to enforce the BOLA gate.
func AuthorizeOwnership(claims *Claims, expectedUserID string) error {
	if claims == nil {
		return fmt.Errorf("AuthorizeOwnership: %w", errs.ErrMalformedToken)
	}
	got := []byte(claims.Subject)
	want := []byte(expectedUserID)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return fmt.Errorf("AuthorizeOwnership (sub=%q, expected=%q): %w", claims.Subject, expectedUserID, errs.ErrForbidden)
	}
	return nil
}
