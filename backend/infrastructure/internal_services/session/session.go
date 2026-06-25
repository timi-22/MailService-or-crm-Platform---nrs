// Package session is the JWT + Redis adapter for the identity feature's Sessions
// port (business/identity/_shared/contracts.Sessions). It is an "internal
// service": it wraps the JWT service and the Redis wrapper, owning every key
// format and TTL the auth flows rely on:
//
//	token:access:<userID>          → raw access token (one live session per user)
//	token:refresh:<userID>         → raw refresh token
//	token:blacklist:<accessToken>  → revoked marker (logout / rotate / delete)
//	sso:state:<state>              → PKCE verifier (one-time, 5-minute TTL)
//	user:deleted:<userID>          → soft-delete flag (no expiry)
//
// These are the exact keys the auth middleware reads, so the two stay in lock-step.
package session

import (
	"context"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/identity/_shared/contracts"
	rwrap "email-service-app/infrastructure/cache/redis/wrapper"
	"email-service-app/infrastructure/internal_services/jwt_service"
	"email-service-app/infrastructure/claims"

	"go.uber.org/zap"
)

// stateTTL is the one-time SSO state lifetime, mirroring the original controller.
const stateTTL = 5 * time.Minute

// Manager satisfies contracts.Sessions over the JWT service and Redis wrapper.
type Manager struct {
	jwt        *jwt_service.Service
	cache      *rwrap.Cache
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     *zap.Logger
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.Sessions = (*Manager)(nil)

// New builds the session manager. A nil logger is tolerated (swapped for a no-op).
func New(jwt *jwt_service.Service, cache *rwrap.Cache, accessTTL, refreshTTL time.Duration, logger *zap.Logger) *Manager {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Manager{jwt: jwt, cache: cache, accessTTL: accessTTL, refreshTTL: refreshTTL, logger: logger}
}

// ─── key helpers ──────────────────────────────────────────────────────────────

func accessKey(userID string) string   { return "token:access:" + userID }
func refreshKey(userID string) string  { return "token:refresh:" + userID }
func blacklistKey(token string) string { return "token:blacklist:" + token }
func stateKey(state string) string     { return "sso:state:" + state }
func deletedKey(userID string) string  { return "user:deleted:" + userID }

// ─── token issuance ──────────────────────────────────────────────────────────

// Issue mints a new pair, stores both in Redis (best-effort, matching the
// original service which warned but never failed on a store error), and returns
// when the access token expires.
func (m *Manager) Issue(ctx context.Context, user domain.User) (access, refresh string, expiresAt time.Time, err error) {
	at, rt, err := m.jwt.GenerateTokenPair(claims.Claims{
		UserID:          user.ID,
		Name:            user.Name,
		Email:           user.Email,
		IRNumber:        user.IRNumber,
		Rank:            user.Rank,
		IsHead:          user.IsHead,
		Unit:            user.Unit,
		TaxOffice:       user.TaxOffice,
		OfficeID:        user.OfficeID,
		OfficeName:      user.OfficeName,
		Coverage:        user.OfficeCoverage,
		RegionalOffices: user.RegionalOffices,
		IsSuperAdmin:    user.IsSuperAdmin,
	})
	if err != nil {
		return "", "", time.Time{}, err
	}

	// Any new login replaces the previous session.
	if e := m.cache.PutWithTTL(ctx, accessKey(user.ID), at, m.accessTTL); e != nil {
		m.logger.Warn("failed to store access token in redis", zap.String("user_id", user.ID), zap.Error(e))
	}
	if e := m.cache.PutWithTTL(ctx, refreshKey(user.ID), rt, m.refreshTTL); e != nil {
		m.logger.Warn("failed to store refresh token in redis", zap.String("user_id", user.ID), zap.Error(e))
	}

	expiresAt = time.Now().Add(m.accessTTL)
	return at, rt, expiresAt, nil
}

// VerifyRefresh validates the refresh token and returns the embedded userID.
func (m *Manager) VerifyRefresh(rawRefresh string) (string, error) {
	return m.jwt.VerifyRefreshToken(rawRefresh)
}

// MatchRefresh reports whether rawRefresh equals the stored refresh token.
func (m *Manager) MatchRefresh(ctx context.Context, userID, rawRefresh string) bool {
	stored, err := m.cache.Read(ctx, refreshKey(userID))
	return err == nil && stored != "" && stored == rawRefresh
}

// RotateAccess blacklists the user's currently-stored access token for its
// remaining TTL (called before issuing a replacement on refresh).
func (m *Manager) RotateAccess(ctx context.Context, userID string) {
	oldAt, _ := m.cache.Read(ctx, accessKey(userID))
	if oldAt == "" {
		return
	}
	if ttl, err := m.cache.TTL(ctx, accessKey(userID)).Result(); err == nil && ttl > 0 {
		_ = m.cache.PutWithTTL(ctx, blacklistKey(oldAt), "1", ttl)
	}
}

// Logout blacklists the given access token for its remaining TTL and deletes the
// user's access + refresh keys.
func (m *Manager) Logout(ctx context.Context, userID, accessToken string) {
	if ttl, err := m.cache.TTL(ctx, accessKey(userID)).Result(); err == nil && ttl > 0 {
		_ = m.cache.PutWithTTL(ctx, blacklistKey(accessToken), "1", ttl)
	}
	_ = m.cache.Drop(ctx, accessKey(userID), refreshKey(userID))
}

// ─── SSO state ───────────────────────────────────────────────────────────────

// SaveState stores a one-time SSO state→verifier mapping (5-minute TTL).
func (m *Manager) SaveState(ctx context.Context, state, verifier string) error {
	return m.cache.PutWithTTL(ctx, stateKey(state), verifier, stateTTL)
}

// ConsumeState returns the verifier for state and deletes it (one-time use).
func (m *Manager) ConsumeState(ctx context.Context, state string) (string, bool) {
	v, err := m.cache.Read(ctx, stateKey(state))
	if err != nil || v == "" {
		return "", false
	}
	_ = m.cache.Drop(ctx, stateKey(state))
	return v, true
}

// ─── soft-delete flag ────────────────────────────────────────────────────────

// MarkDeleted sets the user:deleted flag (no expiry) and blacklists the given
// access token so the current session ends immediately.
func (m *Manager) MarkDeleted(ctx context.Context, userID, accessToken string) {
	_ = m.cache.PutWithTTL(ctx, deletedKey(userID), "true", 0) // 0 = no expiry
	if accessToken == "" {
		return
	}
	ttl, err := m.cache.TTL(ctx, accessKey(userID)).Result()
	if err != nil || ttl <= 0 {
		ttl = m.accessTTL
	}
	_ = m.cache.PutWithTTL(ctx, blacklistKey(accessToken), "deleted", ttl)
}

// ClearDeleted removes the user:deleted flag (called when a deleted user is
// re-invited).
func (m *Manager) ClearDeleted(ctx context.Context, userID string) {
	_ = m.cache.Drop(ctx, deletedKey(userID))
}
