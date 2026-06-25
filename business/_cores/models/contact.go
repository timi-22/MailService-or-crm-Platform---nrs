package models

import "time"

// Contact is the heart of the mini-CRM: a real, first-class taxpayer/correspondent
// record the customer-service team owns, segments, messages and raises tickets
// against. It deliberately supersedes the thin legacy Recipient (email + opaque
// merge params) — Recipient stays for the existing autocomplete, while Contact is
// the durable identity that accrues notes, activity and tickets. Email AND phone
// are both retained as plain contact details.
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
	Source      string `json:"source"`       // manual|import|api|ticket
	Summary     string `json:"summary"`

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
