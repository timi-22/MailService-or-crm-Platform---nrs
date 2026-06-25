package models

import "time"

// Contact is the heart of the mini-CRM: a real, first-class taxpayer/correspondent
// record the customer-service team owns, segments, messages and raises tickets
// against. It deliberately supersedes the thin legacy Recipient (email + opaque
// merge params) — Recipient stays for the existing autocomplete, while Contact is
// the durable identity that accrues tags, notes, activity and a multi-channel
// reach (email AND phone, so the same person can be emailed, SMSed or RCSed).
type Contact struct {
	BaseModel
	// OwnerID scopes the contact to the staff member who created it; "" means an
	// org-wide contact visible to the whole team (super admins see all).
	OwnerID   string `json:"owner_id,omitempty"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"` // E.164, used by SMS + RCS
	TIN       string `json:"tin"`   // taxpayer identification number
	Company   string `json:"company"`
	Title     string `json:"title"` // role / designation
	TaxOffice string `json:"tax_office"`
	State     string `json:"state"`
	Address   string `json:"address"`

	// ContactType segments the book of business; Status drives lifecycle filters.
	ContactType string `json:"contact_type"` // taxpayer|business|agent|individual
	Status      string `json:"status"`       // active|inactive|prospect|archived
	// PreferredChannel records how this contact would rather be reached; the
	// compose flow defaults to it.
	PreferredChannel string   `json:"preferred_channel"` // email|sms|rcs
	Tags             []string `json:"tags"`
	Source           string   `json:"source"` // manual|import|api|ticket
	Summary          string   `json:"summary"`

	LastContactedAt *time.Time `json:"last_contacted_at,omitempty"`
	CreatedBy       string     `json:"created_by"` // actor tag (name/email)
}

// Contact lifecycle + classification constants.
const (
	ContactStatusActive   = "active"
	ContactStatusInactive = "inactive"
	ContactStatusProspect = "prospect"
	ContactStatusArchived = "archived"

	ContactTypeTaxpayer   = "taxpayer"
	ContactTypeBusiness   = "business"
	ContactTypeAgent      = "agent"
	ContactTypeIndividual = "individual"
)
