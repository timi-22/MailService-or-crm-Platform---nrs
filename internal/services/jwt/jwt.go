// internal/services/jwt/jwt.go
package jwt_service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Service signs and validates JWT access and refresh tokens.
type Service struct {
	accessSecret  string
	refreshSecret string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

// Claims is the access token payload.
// Fields mirror the mock's User struct exactly:
//   id, name, email, rank, is_head, unit, tax_office, is_superadmin, ir_no
// These ride on every request via c.Locals — no DB round-trip needed per request.
type Claims struct {
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	IRNumber     string `json:"ir_no"`
	Rank         string `json:"rank"`
	IsHead       string `json:"is_head"`       // "YES" | "NO"
	Unit         string `json:"unit"`
	TaxOffice    string `json:"tax_office"`
	IsSuperAdmin bool   `json:"is_superadmin"` // true or false — nothing in between
	jwt.RegisteredClaims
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

// GenerateTokenPair issues an access + refresh token for the given user.
func (s *Service) GenerateTokenPair(
	userID, name, email, irNumber, rank, isHead, unit, taxOffice string,
	isSuperAdmin bool,
) (accessToken, refreshToken string, err error) {
	now := time.Now()

	at, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID:       userID,
		Name:         name,
		Email:        email,
		IRNumber:     irNumber,
		Rank:         rank,
		IsHead:       isHead,
		Unit:         unit,
		TaxOffice:    taxOffice,
		IsSuperAdmin: isSuperAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessExpiry)),
		},
	}).SignedString([]byte(s.accessSecret))
	if err != nil {
		return "", "", err
	}

	rt, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &RefreshClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshExpiry)),
		},
	}).SignedString([]byte(s.refreshSecret))
	if err != nil {
		return "", "", err
	}

	return at, rt, nil
}

// VerifyAccessToken validates an access token and returns its claims.
func (s *Service) VerifyAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.accessSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid access token")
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
