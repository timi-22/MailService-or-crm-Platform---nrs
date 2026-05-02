// internal/services/auth/auth.go
package auth_service

import (
	"context"
	"fmt"
	"strings"
	"time"

	jwt_service "email-service-app/internal/services/jwt"
	"email-service-app/models"
	"email-service-app/pkg/config"
	"email-service-app/pkg/storage/redis"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Service handles SSO-only authentication.
// No password login — only WSO2 SSO callback → JWT pair.
type Service struct {
	db     *gorm.DB
	redis  *redis.Client
	jwt    *jwt_service.Service
	logger *zap.Logger
	cfg    *config.Configuration
}

func NewService(db *gorm.DB, redis *redis.Client, jwt *jwt_service.Service, logger *zap.Logger) *Service {
	return &Service{db: db, redis: redis, jwt: jwt, logger: logger, cfg: config.GetConfig()}
}

// ─── Token storage keys ───────────────────────────────────────────────────────
// token:access:<userID>         → raw access token string
// token:refresh:<userID>        → raw refresh token string
// token:blacklist:<accessToken> → "1" (revoked)

func accessKey(userID string) string  { return "token:access:" + userID }
func refreshKey(userID string) string { return "token:refresh:" + userID }
func blacklistKey(token string) string { return "token:blacklist:" + token }

// ─── IssueTokens ─────────────────────────────────────────────────────────────

// IssueTokens generates a new access + refresh token pair for the user and
// persists both in Redis with their configured TTLs (survive restarts via AOF).
func (s *Service) IssueTokens(user *models.User) (accessToken, refreshToken string, expiresAt time.Time, err error) {
	at, rt, err := s.jwt.GenerateTokenPair(
		user.ID, user.Name, user.Email, user.IRNumber,
		user.Rank, user.IsHead, user.Unit, user.TaxOffice,
		user.IsSuperAdmin,
	)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("generate tokens: %w", err)
	}

	// Store access token: any new login replaces the previous session
	if err := s.redis.SetEx(accessKey(user.ID), at, s.cfg.Redis.AccessTokenTTL); err != nil {
		s.logger.Warn("failed to store access token in redis", zap.String("user_id", user.ID), zap.Error(err))
	}

	// Store refresh token
	if err := s.redis.SetEx(refreshKey(user.ID), rt, s.cfg.Redis.RefreshTokenTTL); err != nil {
		s.logger.Warn("failed to store refresh token in redis", zap.String("user_id", user.ID), zap.Error(err))
	}

	expiresAt = time.Now().Add(s.cfg.Redis.AccessTokenTTL)
	return at, rt, expiresAt, nil
}

// ─── RefreshTokens ────────────────────────────────────────────────────────────

// RefreshTokens validates the refresh token, checks Redis, loads the user from
// DB to get fresh details, and issues a new token pair (token rotation).
func (s *Service) RefreshTokens(ctx context.Context, rawRefreshToken string) (accessToken, refreshToken string, expiresAt time.Time, err error) {
	// Verify signature + expiry
	userID, err := s.jwt.VerifyRefreshToken(rawRefreshToken)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("invalid refresh token")
	}

	// Check it matches what Redis has (not rotated away)
	stored, err := s.redis.Get(refreshKey(userID))
	if err != nil || stored != rawRefreshToken {
		return "", "", time.Time{}, fmt.Errorf("refresh token not recognised. Please sign in again")
	}

	// Load fresh user details from DB
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, "id = ? AND deleted_account = false", userID).Error; err != nil {
		return "", "", time.Time{}, fmt.Errorf("user not found or account deleted")
	}

	// Blacklist the old access token if it still exists
	if oldAt, _ := s.redis.Get(accessKey(userID)); oldAt != "" {
		ttl, _ := s.redis.TTL(accessKey(userID))
		if ttl > 0 {
			s.redis.SetEx(blacklistKey(oldAt), "1", ttl) //nolint:errcheck
		}
	}

	return s.IssueTokens(&user)
}

// ─── Logout ──────────────────────────────────────────────────────────────────

// Logout blacklists the current access token and deletes both Redis keys.
func (s *Service) Logout(userID, accessToken string) {
	// Add to blacklist for the remaining TTL so in-flight requests are rejected
	if ttl, err := s.redis.TTL(accessKey(userID)); err == nil && ttl > 0 {
		s.redis.SetEx(blacklistKey(accessToken), "1", ttl) //nolint:errcheck
	}
	s.redis.Del(accessKey(userID), refreshKey(userID)) //nolint:errcheck
}

// ─── SSO callback — find or verify user ──────────────────────────────────────

// FindUserByEmail looks up a user by email address.
// Only pre-existing users (invited via /profile/invite) can log in.
// No auto-creation — same pattern as the Node.js SSO implementation.
func (s *Service) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := s.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?) AND deleted_account = false", strings.TrimSpace(email)).
		First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("no account found for %s. Please contact your administrator", email)
	}
	return &user, err
}

// FindUserByID loads a user by primary key (used in token refresh).
func (s *Service) FindUserByID(ctx context.Context, userID string) (*models.User, error) {
	var user models.User
	err := s.db.WithContext(ctx).First(&user, "id = ? AND deleted_account = false", userID).Error
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return &user, nil
}

// FindFirstUser returns the first active user in the database.
// Used only by the dev-mode SSO bypass — signs you in as the seeded admin.
func (s *Service) FindFirstUser(ctx context.Context) (*models.User, error) {
	var user models.User
	err := s.db.WithContext(ctx).
		Where("deleted_account = false").
		Order("created_at ASC").
		First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("no active user found — ensure SEED_DATA=true is set and run migrations")
	}
	return &user, nil
}
