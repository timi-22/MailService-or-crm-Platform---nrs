// Package contracts declares the identity feature's OWNED ports — the
// interfaces its use-cases depend on, expressed purely in domain terms
// (business/_cores/models) with no persistence, transport, or SDK types.
//
// These are feature-SPECIFIC contracts (a UserRepo / SSO / Sessions that speak
// the User entity and identity values), so they live here rather than in
// business/_cores/ports. Per the dependency rule, business defines these
// abstractions and infrastructure provides the concrete adapters
// (infrastructure/database/postgres/repositories,
// infrastructure/internal_services/sso, infrastructure/internal_services/session).
// Nothing in this package may import gorm, fiber, redis, the WSO2 client, or
// anything under infrastructure/.
package contracts

import (
	"context"
	"errors"
	"time"

	"email-service-app/business/_cores/models"
)

// ErrUserNotFound is the boundary error a UserRepo read returns when no row
// matches. The adapter maps gorm.ErrRecordNotFound onto it; use-cases match it
// with errors.Is.
var ErrUserNotFound = errors.New("user not found")

// SSOIdentity is the normalised slice of a WSO2 userinfo response the callback
// use-case needs. The SSO adapter owns the claim-variation normalisation and
// hands back this domain value — the use-case never sees an HTTP body.
type SSOIdentity struct {
	Email      string
	Name       string
	EmployeeID string
}

// UserRepo is the persistence port the identity use-cases need. The concrete
// adapter maps these domain operations onto GORM + the persistence twin, hiding
// every Postgres/GORM detail behind this interface.
type UserRepo interface {
	// FindByID loads one non-deleted user by primary key. A miss returns the
	// zero User and ErrUserNotFound.
	FindByID(ctx context.Context, id string) (models.User, error)

	// FindByEmail loads one non-deleted user by email (case-insensitive). A miss
	// returns the zero User and ErrUserNotFound.
	FindByEmail(ctx context.Context, email string) (models.User, error)

	// FindByEmailIncludingDeleted loads a user regardless of deleted status —
	// the invite flow uses it to detect and reactivate previously deleted rows.
	FindByEmailIncludingDeleted(ctx context.Context, email string) (models.User, error)

	// FindFirst returns the earliest-created non-deleted user. Used only by the
	// dev-mode SSO bypass (signs in as the seeded admin).
	FindFirst(ctx context.Context) (models.User, error)

	// Create inserts a new user and writes the minted id + timestamps back into u
	// (the persistence twin mints the UUID in a BeforeCreate hook).
	Create(ctx context.Context, u *models.User) error

	// UpdateProfile updates only the editable, non-empty profile fields (is_head
	// is applied only when it is "YES" or "NO").
	UpdateProfile(ctx context.Context, id, rank, unit, taxOffice, isHead string) error

	// SoftDelete flips deleted_account=true, stores the typed confirmation, and
	// stamps deleted_at. The row stays for audit.
	SoftDelete(ctx context.Context, id, confirmationMessage string) error

	// Reactivate reverses a soft-delete (used when a deleted user is re-invited).
	Reactivate(ctx context.Context, id string) error
}

// SSO is the WSO2/OIDC port the SSO flows need. The concrete adapter owns PKCE,
// the HTTP calls to the authorize/token/userinfo endpoints, and the claim
// normalisation — the use-cases see only domain values.
type SSO interface {
	// GeneratePKCE returns a fresh code_verifier and its S256 code_challenge.
	GeneratePKCE() (verifier, challenge string, err error)

	// GenerateState returns a random, URL-safe state string.
	GenerateState() string

	// BuildAuthURL constructs the WSO2 authorisation URL with PKCE parameters.
	BuildAuthURL(state, challenge string) string

	// ExchangeCode swaps an auth code (+ PKCE verifier) for the WSO2 access token.
	ExchangeCode(ctx context.Context, code, verifier string) (accessToken string, err error)

	// GetUserInfo calls the userinfo endpoint and returns the normalised identity.
	GetUserInfo(ctx context.Context, accessToken string) (SSOIdentity, error)
}

// Sessions is the JWT + Redis session port the auth flows need. The concrete
// adapter wraps the JWT service and the Redis client, owning every token key
// format (token:access:<id>, token:refresh:<id>, token:blacklist:<token>), the
// one-time SSO state keys (sso:state:<state>), the soft-delete flag
// (user:deleted:<id>), and the configured TTLs.
type Sessions interface {
	// Issue mints a new access+refresh pair for the user, persists both in Redis
	// with their TTLs, and returns when the access token expires.
	Issue(ctx context.Context, user models.User) (access, refresh string, expiresAt time.Time, err error)

	// VerifyRefresh validates a refresh token's signature/expiry and returns the
	// embedded userID.
	VerifyRefresh(rawRefresh string) (userID string, err error)

	// MatchRefresh reports whether rawRefresh equals the refresh token currently
	// stored for the user (i.e. it has not been rotated away).
	MatchRefresh(ctx context.Context, userID, rawRefresh string) bool

	// RotateAccess blacklists the user's currently-stored access token for its
	// remaining TTL (called before issuing a replacement on refresh).
	RotateAccess(ctx context.Context, userID string)

	// Logout blacklists the given access token for its remaining TTL and deletes
	// the user's access + refresh keys.
	Logout(ctx context.Context, userID, accessToken string)

	// SaveState stores a one-time SSO state→verifier mapping (5-minute TTL).
	SaveState(ctx context.Context, state, verifier string) error

	// ConsumeState returns the verifier for state and deletes it (one-time use);
	// ok is false on a miss or expiry.
	ConsumeState(ctx context.Context, state string) (verifier string, ok bool)

	// MarkDeleted sets the user:deleted flag (no expiry) and blacklists the given
	// access token so the current session ends immediately.
	MarkDeleted(ctx context.Context, userID, accessToken string)

	// ClearDeleted removes the user:deleted flag (called when a deleted user is
	// re-invited).
	ClearDeleted(ctx context.Context, userID string)
}
