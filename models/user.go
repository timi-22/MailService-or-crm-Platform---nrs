// models/user.go
package models

import "time"

// User — one table. Two access levels only: is_superadmin=true or false.
//
// "Delete account" is NOT a real delete. The row stays.
// We set deleted_account=true, store the typed confirmation as deletion_message,
// and stamp deleted_at. The user can no longer authenticate.
//
// created_by holds the ID of the user who sent the invite (null for seeded users).
type User struct {
	BaseModel       `gorm:"embedded"`
	Name            string     `gorm:"column:name;type:varchar(200);not null"              json:"name"`
	Email           string     `gorm:"column:email;type:varchar(200);not null;uniqueIndex" json:"email"`
	IRNumber        string     `gorm:"column:ir_no;type:varchar(50)"                       json:"ir_no"`
	Rank            string     `gorm:"column:rank;type:varchar(100)"                       json:"rank"`
	IsHead          string     `gorm:"column:is_head;type:varchar(5);default:'NO'"         json:"is_head"`        // "YES" | "NO"
	Unit            string     `gorm:"column:unit;type:varchar(200)"                       json:"unit"`
	TaxOffice       string     `gorm:"column:tax_office;type:varchar(200)"                 json:"tax_office"`
	IsSuperAdmin    bool       `gorm:"column:is_superadmin;default:false;index"            json:"is_superadmin"`
	// Soft-delete fields — lives on the same row, never moves anywhere
	DeletedAccount  bool       `gorm:"column:deleted_account;default:false;index"          json:"deleted_account"`
	DeletionMessage string     `gorm:"column:deletion_message;type:text"                   json:"deletion_message,omitempty"`
	DeletedAt       *time.Time `gorm:"column:deleted_at"                                   json:"deleted_at,omitempty"`
	// Invite audit
	CreatedBy       string     `gorm:"column:created_by;type:varchar(36)"                  json:"created_by,omitempty"`
}

func (User) TableName() string { return "users" }
