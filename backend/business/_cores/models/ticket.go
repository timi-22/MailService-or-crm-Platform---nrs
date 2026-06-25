package models

import "time"

// Ticket is the customer-service case: a taxpayer enquiry/complaint the team
// tracks to resolution with an SLA clock. The lifecycle is adapted from the
// reference support-service (OPEN→IN_PROGRESS→ON_HOLD→RESOLVED→CLOSED with an
// auto-computed SLA due date and a human-readable reference number) but re-homed
// onto THIS service's identity model: assignment and authorship are by the IR
// number in the JWT, and a ticket links to a CRM Contact so the agent has the
// full relationship context (notes, past messages, tags) on one screen.
type Ticket struct {
	BaseModel
	ReferenceNo string `json:"reference_no"` // e.g. "NRS-T-7F3A21"

	// CRM linkage — the contact this case is about, with a denormalised snapshot so
	// the ticket list renders without a join even if the contact is later edited.
	ContactID    string `json:"contact_id,omitempty"`
	ContactName  string `json:"contact_name"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
	TIN          string `json:"tin"`
	TaxOffice    string `json:"tax_office"`

	Subject     string `json:"subject"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Status      string `json:"status"`   // OPEN|IN_PROGRESS|ON_HOLD|RESOLVED|CLOSED
	Priority    string `json:"priority"` // low|medium|high|urgent
	Channel     string `json:"channel"`  // how it arrived: email|sms|rcs|phone|walk_in|portal

	// Assignment (by IR number, mirroring how this codebase identifies staff).
	AssignedTo     string     `json:"assigned_to,omitempty"`
	AssignedToName string     `json:"assigned_to_name,omitempty"`
	AssignedBy     string     `json:"assigned_by,omitempty"`
	AssignedAt     *time.Time `json:"assigned_at,omitempty"`

	// Resolution / closure.
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy      string     `json:"resolved_by,omitempty"`
	ResolutionNotes string     `json:"resolution_notes,omitempty"`
	ClosedAt        *time.Time `json:"closed_at,omitempty"`

	// SLA clock.
	SLAStart time.Time `json:"sla_start"`
	SLADue   time.Time `json:"sla_due"`

	Rating *int `json:"rating,omitempty"` // 1–5, set by reporter on resolution

	CreatedBy     string `json:"created_by"`      // IR number of the raiser
	CreatedByName string `json:"created_by_name"` // human label
}

// Ticket status + priority vocabularies (string consts, matching support-service).
const (
	TicketStatusOpen       = "OPEN"
	TicketStatusInProgress = "IN_PROGRESS"
	TicketStatusOnHold     = "ON_HOLD"
	TicketStatusResolved   = "RESOLVED"
	TicketStatusClosed     = "CLOSED"

	TicketPriorityLow    = "low"
	TicketPriorityMedium = "medium"
	TicketPriorityHigh   = "high"
	TicketPriorityUrgent = "urgent"
)

// TicketComment is one entry in a ticket's conversation thread. Internal comments
// are staff-only notes (coordination); non-internal comments are the replies that
// would be shared with the taxpayer. Mirrors support-service's Comment, scoped to
// this service's staff identity.
type TicketComment struct {
	BaseModel
	TicketID   string `json:"ticket_id"`
	AuthorID   string `json:"author_id"` // IR number / user id
	AuthorName string `json:"author_name"`
	AuthorType string `json:"author_type"` // staff|system|contact
	Body       string `json:"body"`
	IsInternal bool   `json:"is_internal"`
}

// SLAHoursForPriority maps a priority to its resolution-time budget in hours. The
// create use-case stamps SLADue = SLAStart + this; a priority change recomputes it.
func SLAHoursForPriority(priority string) int {
	switch priority {
	case TicketPriorityUrgent:
		return 4
	case TicketPriorityHigh:
		return 24
	case TicketPriorityMedium:
		return 72
	default: // low (and unknown)
		return 120
	}
}
