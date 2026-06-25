package models

import "time"

// ConfigAllowedOffice is one row of config_allowed_officeids: an office whose
// access tokens may use the service, tagged with its coverage (NATIONAL | OFFICE).
// It is the persistent, admin-visible record of the office-id gate; the gate is
// built from these rows at boot (seeded from the ALLOWED_OFFICE_IDS env). office_id
// is the natural primary key — one row per office.
type ConfigAllowedOffice struct {
	OfficeID  int       `gorm:"column:office_id;primaryKey"                       json:"office_id"`
	Coverage  string    `gorm:"column:coverage;type:varchar(20);not null;default:'OFFICE'" json:"coverage"`
	Label     string    `gorm:"column:label;type:varchar(200)"                   json:"label,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at"                                 json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"                                 json:"updated_at"`
}

func (ConfigAllowedOffice) TableName() string { return "config_allowed_officeids" }
