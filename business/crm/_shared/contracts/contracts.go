// Package contracts declares the CRM bounded context's OWNED ports — the
// interfaces its contact / note / timeline use-cases depend on,
// expressed purely in domain terms (business/_cores/models). Per the dependency
// rule, business defines these abstractions and infrastructure provides the GORM
// adapters (infrastructure/database/postgres/repositories).
package contracts

import (
	"context"
	"errors"
	"time"

	"email-service-app/business/_cores/models"
)

// Boundary errors the adapters return on a miss, so use-cases never see GORM.
var (
	ErrContactNotFound    = errors.New("contact not found")
	ErrConsultantNotFound = errors.New("consultant not found")
)

// ContactQuery is the filter + pagination behind the contacts list. All set
// fields are AND-combined.
type ContactQuery struct {
	OwnerID     string // scope to one owner; "" = all (super admin / org view)
	Search      string // name / email / company / TIN substring (case-insensitive)
	Status      string
	ContactType string
	State       string
	TaxOffice   string
	Page        int
	Limit       int
}

// ContactRepo is the persistence port for the CRM's contact aggregate.
type ContactRepo interface {
	Create(ctx context.Context, c *models.Contact) error
	Update(ctx context.Context, c *models.Contact) error
	FindByID(ctx context.Context, id string) (models.Contact, error)
	List(ctx context.Context, q ContactQuery) ([]models.Contact, int64, error)
	Delete(ctx context.Context, id string) error

	// BulkCreate inserts many contacts (CSV import), returning the inserted count.
	BulkCreate(ctx context.Context, cs []models.Contact) (int, error)
	// FindByIDs loads a set of contacts (static-segment expansion / bulk targeting).
	FindByIDs(ctx context.Context, ids []string) ([]models.Contact, error)
	// Touch stamps last_contacted_at after a contact is messaged.
	Touch(ctx context.Context, id string, at time.Time) error
}

// ConsultantQuery is the filter + pagination behind the consultants list. All set
// fields are AND-combined. There is no ContactType — every row is a consultant.
type ConsultantQuery struct {
	OwnerID   string // scope to one owner; "" = all (super admin / org view)
	Search    string // name / email / firm / TIN substring (case-insensitive)
	Status    string
	State     string
	TaxOffice string
	Page      int
	Limit     int
}

// ConsultantRepo is the persistence port for the CRM's locally-managed consultant
// directory — the same shape as ContactRepo so the two sources read uniformly.
type ConsultantRepo interface {
	Create(ctx context.Context, c *models.Consultant) error
	Update(ctx context.Context, c *models.Consultant) error
	FindByID(ctx context.Context, id string) (models.Consultant, error)
	List(ctx context.Context, q ConsultantQuery) ([]models.Consultant, int64, error)
	Delete(ctx context.Context, id string) error

	// BulkCreate inserts many consultants (CSV import), returning the inserted count.
	BulkCreate(ctx context.Context, cs []models.Consultant) (int, error)
	// FindByIDs loads a set of consultants (bulk targeting / directory expansion).
	FindByIDs(ctx context.Context, ids []string) ([]models.Consultant, error)
	// Touch stamps last_contacted_at after a consultant is messaged.
	Touch(ctx context.Context, id string, at time.Time) error
}

// DirectoryQuery filters the unified contacts directory (taxpayer_details ∪
// consultants). All set fields are AND-combined; Type narrows to one source.
type DirectoryQuery struct {
	Search    string // name / email / tin substring (case-insensitive)
	Type      string // "" = both sources, or "taxpayer" | "consultant"
	Status    string
	State     string
	TaxOffice string
	Page      int
	Limit     int
}

// DirectoryRepo is the READ port for the unified contacts directory — the synced
// taxpayer roll plus the curated consultant table, projected into DirectoryEntry.
type DirectoryRepo interface {
	List(ctx context.Context, q DirectoryQuery) ([]models.DirectoryEntry, int64, error)
}

// NoteRepo is the persistence port for contact notes.
type NoteRepo interface {
	Create(ctx context.Context, n *models.Note) error
	FindByID(ctx context.Context, id string) (models.Note, error)
	ListByContact(ctx context.Context, contactID string) ([]models.Note, error)
	Delete(ctx context.Context, id string) error
}

// ActivityReader is the read side of the timeline (the write side is the
// cross-cutting ports.ActivityRecorder). One adapter satisfies both.
type ActivityReader interface {
	ListByContact(ctx context.Context, contactID string, limit int) ([]models.Activity, error)
	ListByTicket(ctx context.Context, ticketID string, limit int) ([]models.Activity, error)
}
