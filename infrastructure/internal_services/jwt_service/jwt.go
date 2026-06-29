// Package jwt_service signs and validates JWT access and refresh tokens. It is an
// infrastructure adapter (an "internal service"): it wraps the golang-jwt SDK and
// is constructed once in the composition root, then handed to the auth flows.
package jwt_service

import (
	"errors"
	"time"

	"email-service-app/infrastructure/claims"

	"github.com/golang-jwt/jwt/v5"
)

// Service signs and validates JWT access and refresh tokens.
type Service struct {
	accessSecret  string
	refreshSecret string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

// RefreshClaims carries only the user ID — minimal surface in the long-lived token.
type RefreshClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func NewService(accessSecret, refreshSecret string, accessExpiry, refreshExpiry time.Duration) *Service {
	return &Service{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

// GenerateTokenPair issues an access + refresh token for the given claims. The
// caller fills the identity fields; the registered (exp/iat/sub) claims are
// stamped here from the configured expiries.
func (s *Service) GenerateTokenPair(c claims.Claims) (accessToken, refreshToken string, err error) {
	now := time.Now()

	c.RegisteredClaims = jwt.RegisteredClaims{
		Subject:   c.UserID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.accessExpiry)),
	}
	at, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &c).SignedString([]byte(s.accessSecret))
	if err != nil {
		return "", "", err
	}

	rt, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &RefreshClaims{
		UserID: c.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   c.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshExpiry)),
		},
	}).SignedString([]byte(s.refreshSecret))
	if err != nil {
		return "", "", err
	}

	return at, rt, nil
}

// VerifyAccessToken validates an access token and returns its claims. It delegates
// to the shared infrastructure/claims validator so the issue + verify paths share one model.
func (s *Service) VerifyAccessToken(tokenString string) (*claims.Claims, error) {
	return claims.ValidateHS256(tokenString, s.accessSecret)
}

// VerifyAccessTokenAllowExpired validates the signature but tolerates expiry. It
// backs the admin-page route guard only (see claims.ValidateHS256AllowExpired):
// page navigation can't silent-refresh, so an admin may arrive with a freshly
// expired access token; the signature still proves the role claim. Data APIs keep
// using VerifyAccessToken, which enforces the real expiry window.
func (s *Service) VerifyAccessTokenAllowExpired(tokenString string) (*claims.Claims, error) {
	return claims.ValidateHS256AllowExpired(tokenString, s.accessSecret)
}

// VerifyRefreshToken validates a refresh token and returns the embedded userID.
func (s *Service) VerifyRefreshToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.refreshSecret), nil
	})
	if err != nil {
		return "", err
	}
	if claims, ok := token.Claims.(*RefreshClaims); ok && token.Valid {
		return claims.UserID, nil
	}
	return "", errors.New("invalid refresh token")
}
