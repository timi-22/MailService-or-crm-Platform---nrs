// Package contracts declares the template feature's OWNED ports — the
// interfaces its use-cases depend on, expressed purely in domain terms
// (business/_cores/models) with no persistence, transport, or SDK types.
//
// These are feature-SPECIFIC contracts (a TemplateRepo / TemplateCache that
// speak EmailTemplate), so they live here rather than in business/_cores/ports.
// Per the dependency rule, business defines these abstractions and
// infrastructure provides the concrete adapters
// (infrastructure/database/postgres/repositories,
// infrastructure/internal_services/template_cache). Nothing in this package may
// import gorm, fiber, redis, or anything under infrastructure/.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrTemplateNotFound is the boundary error a TemplateRepo read returns when no
// row matches. It is part of the contract (not a GORM detail): the adapter maps
// gorm.ErrRecordNotFound onto it, and the use-cases match it with errors.Is.
// Its message is kept as "template not found" so any legacy string comparison on
// the surfaced error still holds.
var ErrTemplateNotFound = errors.New("template not found")

// TemplateRepo is the persistence port the template use-cases need. The
// concrete adapter maps these domain operations onto GORM + the persistence
// twin, hiding every Postgres/GORM detail behind this interface.
type TemplateRepo interface {
	// FindByID loads one template by primary key. A miss returns the zero
	// EmailTemplate and ErrTemplateNotFound.
	FindByID(ctx context.Context, id string) (models.EmailTemplate, error)

	// ListByScope returns templates filtered by scope:
	//   - "system"   → only system templates
	//   - "personal" → only this user's personal templates
	//   - "all" (default) → system templates + the user's personal templates
	// Ordered usage_count DESC, created_at DESC.
	ListByScope(ctx context.Context, userID, scope string) ([]models.EmailTemplate, error)

	// ListByScopeChannel returns templates filtered by scope (same semantics as
	// ListByScope) AND restricted to a single channel ("email" | "sms" | "rcs").
	// Same ordering (usage_count DESC, created_at DESC). Backs the channel-aware
	// GET /api/v1/templates/by-channel; the legacy ListByScope stays email-only.
	ListByScopeChannel(ctx context.Context, userID, scope, channel string) ([]models.EmailTemplate, error)

	// CountByScope returns how many templates carry the given scope (e.g.
	// "personal"). The create use-case calls it to enforce the global cap on
	// user-created templates before inserting another.
	CountByScope(ctx context.Context, scope string) (int64, error)

	// Create inserts a new template and writes the DB-assigned id + timestamps
	// back into t (the persistence twin mints the UUID in a BeforeCreate hook).
	Create(ctx context.Context, t *models.EmailTemplate) error

	// Update persists a full save of t and writes the refreshed timestamps back.
	Update(ctx context.Context, t *models.EmailTemplate) error

	// Delete permanently removes the template with this id.
	Delete(ctx context.Context, id string) error
}

// TemplateCache is the read-through cache port for single-template reads. The
// concrete adapter (infrastructure/internal_services/template_cache) owns the key
// derivation ("tpl:"+id), the 1-hour TTL, and the JSON (de)serialization. Every method is
// best-effort: a cache miss, a Redis blip, or a malformed entry is a silent
// no-op (Get reports !ok), never failing the caller — exactly as the original
// service treated its Redis calls.
type TemplateCache interface {
	// Get returns the cached template and true on a live hit; the zero value
	// and false on any miss/error.
	Get(ctx context.Context, id string) (models.EmailTemplate, bool)

	// Put stores t under its id with the cache TTL. Errors are swallowed.
	Put(ctx context.Context, t models.EmailTemplate)

	// Drop evicts the entry for id (called after update/delete). Errors are
	// swallowed.
	Drop(ctx context.Context, id string)
}
