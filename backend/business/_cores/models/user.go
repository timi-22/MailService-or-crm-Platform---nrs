package models

import "time"

// User is the domain twin of the users row. Two access levels only:
// is_superadmin=true or false. The JSON keys are byte-identical to the original
// persistence model so the wire contract the frontend binds to is unchanged
// (the invite flow serialises a User straight into its "data" field).
//
// "Delete account" is NOT a real delete: the row stays, DeletedAccount flips to
// true, the typed confirmation is stored in DeletionMessage, and DeletedAt is
// stamped. A deleted user can no longer authenticate.
//
// CreatedBy holds the id of the user who sent the invite (empty for seeded users).
type User struct {
	BaseModel
	Name      string `json:"name"`
	Email     string `json:"email"`
	IRNumber  string `json:"ir_no"`
	Rank      string `json:"rank"`
	IsHead    string `json:"is_head"` // "YES" | "NO"
	Unit      string `json:"unit"`
	TaxOffice string `json:"tax_office"`
	// Office identity — the numeric office_id gates access (see infrastructure/claims.Gate)
	// and, with Coverage (NATIONAL | OFFICE), scopes which taxpayers the user may
	// target. These ride into the JWT so every request carries them.
	OfficeID       int    `json:"office_id"`
	OfficeName     string `json:"office_name,omitempty"`
	OfficeCoverage string `json:"coverage,omitempty"`
	// RegionalOffices is the office set a REGIONAL user may reach. It is an
	// in-memory/claims field (not a persisted column yet — the production source is
	// the WSO2/SSO payload); the dev-login bypass injects it to simulate REGIONAL
	// coverage. session.Issue stamps it onto the access token's claims.
	RegionalOffices []int      `json:"regional_offices,omitempty"`
	IsSuperAdmin    bool       `json:"is_superadmin"` // true or false — nothing in between
	DeletedAccount  bool       `json:"deleted_account"`
	DeletionMessage string     `json:"deletion_message,omitempty"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
	CreatedBy       string     `json:"created_by,omitempty"`
}
