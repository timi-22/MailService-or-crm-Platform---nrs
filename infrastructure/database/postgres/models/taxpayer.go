package models

import "time"

// TaxpayerDetail is a LOCAL cache of one taxpayer record. The authoritative row
// lives in the external firs_registration database; the every-2-hours sync upserts
// it here so the send/recipient flows can filter taxpayers (by office, state, or
// TIN) WITHOUT a cross-database lookup. office_name / state_name are denormalised
// from the cached_offices / cached_states tables at sync time (the names are
// stagnant; a nightly job refreshes them) so a list view never joins to IDM.
// tc_name (the tax controller's name) is likewise denormalised at sync time from
// the office's authoritative record, so it can be merged into a send (the @controller
// merge variable) without a lookup.
type TaxpayerDetail struct {
	// TaxpayerID is the external registration primary key (kept as text so any id
	// shape — int, uuid, composite string — round-trips unchanged).
	TaxpayerID string    `gorm:"column:taxpayer_id;primaryKey;type:varchar(64)" json:"taxpayer_id"`
	TIN        string    `gorm:"column:tin;type:varchar(40);index"             json:"tin"`
	Name       string    `gorm:"column:name;type:varchar(300)"                 json:"name"`
	Email      string    `gorm:"column:email;type:varchar(255)"                json:"email"`
	Phone      string    `gorm:"column:phone;type:varchar(40)"                 json:"phone,omitempty"`
	OfficeID   int       `gorm:"column:office_id;index"                        json:"office_id"`
	OfficeName string    `gorm:"column:office_name;type:varchar(200)"          json:"office_name,omitempty"`
	StateID    int       `gorm:"column:state_id;index"                         json:"state_id"`
	StateName  string    `gorm:"column:state_name;type:varchar(200)"           json:"state_name,omitempty"`
	TCName     string    `gorm:"column:tc_name;type:varchar(200)"              json:"tc_name,omitempty"`
	Address    string    `gorm:"column:address;type:varchar(400)"              json:"address,omitempty"`
	Status     string    `gorm:"column:status;type:varchar(40)"                json:"status,omitempty"`
	SyncedAt   time.Time `gorm:"column:synced_at"                              json:"synced_at"`
	CreatedAt  time.Time `gorm:"column:created_at"                             json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"                             json:"updated_at"`
}

func (TaxpayerDetail) TableName() string { return "taxpayer_details" }

// CachedOffice is the LOCAL cache of one office's authoritative name (from the
// external firs_idm "sys-idm-office" table). office_id is the natural primary key;
// state_id ties the office to its state so the taxpayer sync can backfill a missing
// state; tax_controller is the office's tax-controller NAME (a plain column on the
// IDM office row, "taxController") — cached here so the 2h taxpayer sync can
// denormalise it onto each taxpayer (tc_name) for the @controller send variable.
// Refreshed nightly — the data is effectively stagnant.
type CachedOffice struct {
	OfficeID      int       `gorm:"column:office_id;primaryKey"          json:"office_id"`
	Name          string    `gorm:"column:name;type:varchar(200)"        json:"name"`
	StateID       int       `gorm:"column:state_id;index"                json:"state_id"`
	TaxController string    `gorm:"column:tax_controller;type:varchar(200)" json:"tax_controller,omitempty"`
	SyncedAt      time.Time `gorm:"column:synced_at"                     json:"synced_at"`
	CreatedAt     time.Time `gorm:"column:created_at"                    json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"                    json:"updated_at"`
}

func (CachedOffice) TableName() string { return "cached_offices" }

// CachedState is the LOCAL cache of one state's authoritative name (from firs_idm).
// state_id is the natural primary key. Refreshed nightly alongside CachedOffice.
type CachedState struct {
	StateID   int       `gorm:"column:state_id;primaryKey"    json:"state_id"`
	Name      string    `gorm:"column:name;type:varchar(200)" json:"name"`
	SyncedAt  time.Time `gorm:"column:synced_at"              json:"synced_at"`
	CreatedAt time.Time `gorm:"column:created_at"             json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"             json:"updated_at"`
}

func (CachedState) TableName() string { return "cached_states" }
