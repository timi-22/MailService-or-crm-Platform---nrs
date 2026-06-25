package models

// DirectoryEntry is one row of the unified contacts directory — a person the
// customer-service team browses and messages, sourced from EITHER the synced
// taxpayer roll (taxpayer_details) OR the locally-managed consultants table. It is
// a read-only projection (no persistence twin): the directory list query UNION-ALLs
// the two tables into this shape.
//
// Type tags which source / id-space ID lives in (RecipientTaxpayer |
// RecipientConsultant), so the same directory row can later seed the send-path
// recipient picker. Firm is consultant-only; Office/State carry the taxpayer's
// denormalised office_name/state_name or the consultant's tax_office/state.
type DirectoryEntry struct {
	Type    string `json:"type"` // taxpayer | consultant
	ID      string `json:"id"`   // taxpayer_id | consultant uuid
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	TIN     string `json:"tin"`
	Office  string `json:"office"`
	State   string `json:"state"`
	Address string `json:"address"`
	Status  string `json:"status"`
	Firm    string `json:"firm"`
}
