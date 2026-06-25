// Package contracts declares the support (customer-service ticketing) feature's
// OWNED ports — what its ticket create / list / get / update / comment use-cases
// depend on, in domain terms only. Infrastructure provides the GORM adapters.
package contracts

import (
	"context"
	"errors"

	"email-service-app/business/_cores/models"
)

// ErrTicketNotFound is the boundary miss error for the ticket aggregate.
var ErrTicketNotFound = errors.New("ticket not found")

// TicketQuery is the filter + pagination behind the ticket board / list.
type TicketQuery struct {
	Status     string
	Priority   string
	Category   string
	Channel    string
	AssignedTo string // IR number
	ContactID  string
	Search     string // reference / subject / contact-name substring
	Page       int
	Limit      int
}

// TicketStats is the queue-board header: how many tickets sit in each state.
type TicketStats struct {
	Open       int64 `json:"open"`
	InProgress int64 `json:"in_progress"`
	OnHold     int64 `json:"on_hold"`
	Resolved   int64 `json:"resolved"`
	Closed     int64 `json:"closed"`
	Overdue    int64 `json:"overdue"` // open/in-progress past SLA due
	Total      int64 `json:"total"`
}

// TicketRepo is the persistence port for the support-case aggregate.
type TicketRepo interface {
	Create(ctx context.Context, t *models.Ticket) error
	Update(ctx context.Context, t *models.Ticket) error
	FindByID(ctx context.Context, id string) (models.Ticket, error)
	List(ctx context.Context, q TicketQuery) ([]models.Ticket, int64, error)
	Stats(ctx context.Context) (TicketStats, error)

	// NextReference mints the next human-readable reference (e.g. NRS-T-100042).
	NextReference(ctx context.Context) (string, error)
}

// TicketCommentRepo is the persistence port for a ticket's conversation thread.
type TicketCommentRepo interface {
	Create(ctx context.Context, c *models.TicketComment) error
	// ListByTicket returns the thread oldest-first; when includeInternal is false
	// the staff-only internal notes are filtered out (taxpayer-facing view).
	ListByTicket(ctx context.Context, ticketID string, includeInternal bool) ([]models.TicketComment, error)
}
