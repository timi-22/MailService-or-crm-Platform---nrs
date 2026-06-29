// Package contracts declares the users-management feature's OWNED port — the
// admin roster operations (list / add / promote-demote / remove), expressed in
// pure domain terms (business/_cores/models) with no persistence or transport
// types. The concrete adapter is the same UserRepo that backs the identity
// feature's UserRepo port; neither feature imports the other.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

var (
	// ErrUserNotFound is the boundary error returned when no roster row matches the
	// id. The adapter maps gorm.ErrRecordNotFound onto it; use-cases match it with
	// errors.Is to render a 404.
	ErrUserNotFound = errors.New("user not found")

	// ErrDuplicateUser is returned by Add when the email is already registered
	// (including a previously soft-deleted account, since the unique key persists).
	ErrDuplicateUser = errors.New("a user with this email already exists")
)

// Query pages and (optionally) searches the user roster. Search matches name,
// email, or IR number (case-insensitive); an empty Search lists everyone. Page is
// 1-based. Deleted accounts are included so an admin can see and re-add them.
type Query struct {
	Search string
	Page   int
	Limit  int
}

// Manager is the admin read+write port behind user management. The roster doubles
// as the SSO allow-list — only a registered email may sign in — so Add is what
// actually grants a new officer access.
type Manager interface {
	// List returns one page of the roster (newest-first) plus the unpaged total,
	// optionally narrowed by the search term.
	List(ctx context.Context, q Query) ([]models.User, int64, error)

	// Get loads one user by id (deleted or not). A miss returns ErrUserNotFound.
	Get(ctx context.Context, id string) (models.User, error)

	// Add registers a new user and returns it with the minted id/timestamps. A
	// duplicate email returns ErrDuplicateUser.
	Add(ctx context.Context, u models.User) (models.User, error)

	// SetSuperAdmin flips a user's admin flag and returns the updated row. A miss
	// returns ErrUserNotFound.
	SetSuperAdmin(ctx context.Context, id string, isSuperAdmin bool) (models.User, error)

	// Remove soft-deletes a user (the row stays for audit; the account can no longer
	// authenticate), stamping the confirmation message. A miss — including an
	// already-removed account — returns ErrUserNotFound.
	Remove(ctx context.Context, id, confirmationMessage string) error
}
