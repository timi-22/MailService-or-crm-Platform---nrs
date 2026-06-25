package models

import "time"

// Consultant is a tax consultant / agent the customer-service team corresponds
// with — a first-class, LOCALLY-managed directory record. Unlike taxpayers (synced
// read-only from firs_registration into taxpayer_details) there is no external
// consultant source, so this table is curated in-app (manual create / CSV import).
//
// Alongside the synced taxpayer roll, consultants form the unified contacts
// directory the team segments, messages and sends to. A consultant's surrogate id
// is the recipient-id the send path stamps under RecipientConsultant (the
// previously-stubbed third id-space), so a dead address records that it belonged to
// a consultant on the deliverability ledger.
type Consultant struct {
	BaseModel
	// OwnerID scopes the consultant to the staff member who created it; "" means an
	// org-wide record visible to the whole team (super admins see all).
	OwnerID   string `json:"owner_id,omitempty"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"` // E.164, used by SMS + RCS
	TIN       string `json:"tin"`   // the consultant's own practitioner TIN
	Firm      string `json:"firm"`  // practice / company the consultant works under
	Title     string `json:"title"` // role / designation
	TaxOffice string `json:"tax_office"`
	State     string `json:"state"`
	Address   string `json:"address"`

	// Status drives lifecycle filters; Source records how the row entered the book.
	Status  string `json:"status"` // active|inactive
	Source  string `json:"source"` // manual|import
	Summary string `json:"summary"`

	LastContactedAt *time.Time `json:"last_contacted_at,omitempty"`
	CreatedBy       string     `json:"created_by"` // actor tag (name/email)
}

// Consultant lifecycle + source constants.
const (
	ConsultantStatusActive   = "active"
	ConsultantStatusInactive = "inactive"

	ConsultantSourceManual = "manual"
	ConsultantSourceImport = "import"
)
