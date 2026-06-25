package models

import "time"

// Activity is the generic, append-only timeline event powering the CRM's "what
// happened" feed on a contact (and, when TicketID is set, a ticket). It is the
// reusable spine the support-service Timeline taught us to build: one row per
// notable occurrence — contact created, message sent, tag applied, note added,
// ticket raised, status changed — so the UI can render a single chronological
// stream stitched from every subsystem. Best-effort and never on the hot path.
type Activity struct {
	BaseModel
	// One of ContactID / TicketID anchors the event (both may be set when an event
	// relates to a ticket about a contact). Empty == an org-level event.
	ContactID string `json:"contact_id,omitempty"`
	TicketID  string `json:"ticket_id,omitempty"`

	Type        string `json:"type"`        // see ActivityType* constants
	Title       string `json:"title"`       // short headline
	Description string `json:"description"` // optional detail
	Channel     string `json:"channel,omitempty"`

	ActorID  string                 `json:"actor_id"`
	ActorTag string                 `json:"actor_tag"`
	Meta     map[string]interface{} `json:"meta,omitempty"`

	OccurredAt time.Time `json:"occurred_at"`
}

// Activity event types — a curated, extensible vocabulary the timeline renders
// with per-type icons/colours on the frontend.
const (
	ActivityContactCreated = "contact_created"
	ActivityContactUpdated = "contact_updated"
	ActivityNoteAdded      = "note_added"
	ActivityTagAdded       = "tag_added"
	ActivityTagRemoved     = "tag_removed"
	ActivityEmailSent      = "email_sent"
	ActivitySMSSent        = "sms_sent"
	ActivityRCSSent        = "rcs_sent"
	ActivityStatusChanged  = "status_changed"
	ActivityTicketRaised   = "ticket_raised"
	ActivityTicketUpdated  = "ticket_updated"
	ActivityTicketResolved = "ticket_resolved"
)
