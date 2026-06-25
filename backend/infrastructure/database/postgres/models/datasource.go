package models

import "time"

// ConfigDataSource is one row of report_data_sources: a registry entry naming an
// external Postgres database the taxpayer sync reads from. It mirrors debt-mgt-
// service's report_data_sources convention — the external DB lives on the SAME
// server with the SAME credentials as the main DB; only the database name is
// swapped (no DSN string, no at-rest encryption). Key is the natural primary key
// (e.g. "registration", "idm"); the table is the persistent, admin-visible mirror
// of the DATASOURCE_* env, Ensured at boot exactly like config_allowed_officeids.
type ConfigDataSource struct {
	Key       string    `gorm:"column:key;primaryKey;type:varchar(40)"  json:"key"`
	DBName    string    `gorm:"column:db_name;type:varchar(120);not null" json:"db_name"`
	Label     string    `gorm:"column:label;type:varchar(200)"          json:"label,omitempty"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true"    json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at"                       json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"                       json:"updated_at"`
}

func (ConfigDataSource) TableName() string { return "report_data_sources" }
