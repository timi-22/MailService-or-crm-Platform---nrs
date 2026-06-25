// Package contracts declares the CRM bounded context's OWNED ports — the
// interfaces its contact / tag / segment / note / timeline use-cases depend on,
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
	ErrContactNotFound = errors.New("contact not found")
	ErrTagNotFound     = errors.New("tag not found")
	ErrSegmentNotFound = errors.New("segment not found")
)

// ContactQuery is the filter + pagination behind the contacts list. All set
// fields are AND-combined; Tags match ANY (a contact carrying any listed tag).
type ContactQuery struct {
	OwnerID     string // scope to one owner; "" = all (super admin / org view)
	Search      string // name / email / company / TIN substring (case-insensitive)
	Status      string
	ContactType string
	State       string
	TaxOffice   string
	Channel     string // preferred_channel
	Tags        []string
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

// TagRepo is the persistence port for the colour-coded tag catalogue.
type TagRepo interface {
	Create(ctx context.Context, t *models.Tag) error
	Update(ctx context.Context, t *models.Tag) error
	FindByID(ctx context.Context, id string) (models.Tag, error)
	List(ctx context.Context, ownerID string) ([]models.Tag, error)
	Delete(ctx context.Context, id string) error
}

// SegmentRepo is the persistence port for saved audiences.
type SegmentRepo interface {
	Create(ctx context.Context, s *models.Segment) error
	Update(ctx context.Context, s *models.Segment) error
	FindByID(ctx context.Context, id string) (models.Segment, error)
	List(ctx context.Context, ownerID string) ([]models.Segment, error)
	Delete(ctx context.Context, id string) error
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
