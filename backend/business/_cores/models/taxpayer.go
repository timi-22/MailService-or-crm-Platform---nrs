package models

// Taxpayer is the domain twin of one cached taxpayer record — the recipient shape
// the audience-builder turns a filter into. office_name / state_name / tc_name are
// already denormalised onto the cache row (joined from firs_idm at sync time), so
// this carries them without any lookup. Email/Name/TIN are the merge fields the send
// path needs; the rest are display context for the recipient preview and the named
// send-variables (@office, @state, @controller …).
type Taxpayer struct {
	TaxpayerID string `json:"taxpayer_id"`
	TIN        string `json:"tin"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone,omitempty"`
	OfficeID   int    `json:"office_id"`
	OfficeName string `json:"office_name,omitempty"`
	StateID    int    `json:"state_id"`
	StateName  string `json:"state_name,omitempty"`
	TCName     string `json:"tc_name,omitempty"`
	Address    string `json:"address,omitempty"`
	Status     string `json:"status,omitempty"`
}

// TaxpayerOffice / TaxpayerState are the audience-builder's filter-dropdown options:
// the office multi-select and the state select on the send page. Sourced from the
// nightly-refreshed cached_offices / cached_states name tables.
type TaxpayerOffice struct {
	OfficeID int    `json:"office_id"`
	Name     string `json:"name"`
	StateID  int    `json:"state_id"`
}

type TaxpayerState struct {
	StateID int    `json:"state_id"`
	Name    string `json:"name"`
}
