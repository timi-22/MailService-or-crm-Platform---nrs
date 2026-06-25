// Package claims is the shared-kernel access-token model + office-id access gate,
// mirroring debt-mgt-service's pkg/claims. It holds ONE Claims struct (embedding
// jwt.RegisteredClaims) that rides on every access token, an HS256 validator, and
// an office Gate that authorises a request by the caller's office_id.
//
// It lives in infrastructure/ as a leaf shared kernel: the issuer (jwt_service),
// the session issuer, the auth middleware, and the useclaims transport helper all
// import this one definition. It depends on nothing else in the tree (only the
// stdlib + golang-jwt), so importing it can never form a cycle. The JSON keys are
// the wire contract the frontend + api-gateway agree on — do not rename casually.
package claims

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

// Coverage levels — a claim's data-access breadth, mirroring debt-mgt's coverage
// concept. NATIONAL sees every office; REGIONAL sees a fixed set of offices that
// ride on the token (RegionalOffices); OFFICE is scoped to its own office_id. The
// level scopes both who a caller may send to and what rows they may view (a
// NATIONAL officer may target any office; a REGIONAL officer only the offices in
// their list; an OFFICE officer only their own).
const (
	CoverageNational = "NATIONAL"
	CoverageRegional = "REGIONAL"
	CoverageOffice   = "OFFICE"
)

// Claims is the access-token payload. The identity fields ride on c.Locals so
// handlers never re-query the DB; the office fields gate access (Gate) and scope
// taxpayer queries.
type Claims struct {
	UserID          string `json:"user_id"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	IRNumber        string `json:"ir_no"`
	Rank            string `json:"rank"`
	IsHead          string `json:"is_head"` // "YES" | "NO"
	Unit            string `json:"unit"`
	TaxOffice       string `json:"tax_office"`
	OfficeID        int    `json:"office_id"`
	OfficeName      string `json:"office_name,omitempty"`
	Coverage        string `json:"coverage,omitempty"`         // NATIONAL | REGIONAL | OFFICE
	RegionalOffices []int  `json:"regional_offices,omitempty"` // the office set a REGIONAL caller may reach
	IsSuperAdmin    bool   `json:"is_superadmin"`              // true or false — nothing in between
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
