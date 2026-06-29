// Package claims is the shared-kernel access-token model. It holds ONE Claims
// struct (embedding jwt.RegisteredClaims) that rides on every access token, plus
// an HS256 validator.
//
// It lives in infrastructure/ as a leaf shared kernel: the issuer (jwt_service),
// the session issuer, and the auth middleware all import this one definition. It
// depends on nothing else in the tree (only the stdlib + golang-jwt), so importing
// it can never form a cycle. The JSON keys are the wire contract the frontend
// agrees on — do not rename casually.
package claims

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the access-token payload. Identity is resolved against our own users
// table at sign-in (email + ir_no), and the resolved identity rides here on
// c.Locals so handlers never re-query the DB. There are two access levels only:
// is_superadmin true or false.
type Claims struct {
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	IRNumber     string `json:"ir_no"`
	Rank         string `json:"rank"`
	IsHead       string `json:"is_head"` // "YES" | "NO"
	Unit         string `json:"unit"`
	TaxOffice    string `json:"tax_office"`
	IsSuperAdmin bool   `json:"is_superadmin"` // true or false — nothing in between
	jwt.RegisteredClaims
}

// ErrInvalidToken is returned when a token parses but fails validity checks.
var ErrInvalidToken = errors.New("invalid access token")

// ValidateHS256 parses and verifies an HS256-signed access token, returning the
// typed claims. It enforces the HMAC signing method, rejecting "alg":"none" and
// any asymmetric-algorithm swap exactly as the issuer expects.
func ValidateHS256(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if c, ok := token.Claims.(*Claims); ok && token.Valid {
		return c, nil
	}
	return nil, ErrInvalidToken
}

// ValidateHS256AllowExpired verifies the token's SIGNATURE but tolerates an expired
// token, returning its claims regardless of the exp window. It exists only for the
// admin-page route guard: a top-level browser navigation can't trigger the silent
// refresh that API calls do, so a still-signed-in admin may arrive with a just-
// expired (15-minute) access token. The signature still proves WE issued it, so the
// is_superadmin claim is trustworthy for a routing decision. Real expiry + session
// revocation stay enforced by ValidateHS256 on every data API the page then calls —
// this is deliberately NOT a substitute for that check.
//
// A bad signature, malformed token, or otherwise-unverifiable token is still fatal:
// only a purely time-based (expired) failure is allowed through.
func ValidateHS256AllowExpired(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		// Accept ONLY when the sole problem is expiry; any signature/format failure
		// (even if also expired) is rejected so a forged token can never pass.
		if !errors.Is(err, jwt.ErrTokenExpired) ||
			errors.Is(err, jwt.ErrTokenSignatureInvalid) ||
			errors.Is(err, jwt.ErrTokenMalformed) ||
			errors.Is(err, jwt.ErrTokenUnverifiable) {
			return nil, err
		}
	}
	if c, ok := token.Claims.(*Claims); ok {
		return c, nil
	}
	return nil, ErrInvalidToken
}
