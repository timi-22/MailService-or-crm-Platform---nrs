// models/template.go
package models

import "time"

// EmailTemplate — scope is strictly "system" or "personal".
//
// system  → created_by="SYSTEM", user_id="" — visible to everyone, editable only by super admins.
// personal → created_by=user's name, user_id=owner uuid — visible only to that user.
type EmailTemplate struct {
	BaseModel  `gorm:"embedded"`
	Name       string      `gorm:"column:name;type:varchar(200);not null"                 json:"name"`
	Subject    string      `gorm:"column:subject;type:varchar(500);not null"              json:"subject"`
	Scope      string      `gorm:"column:scope;type:varchar(20);default:'personal';index" json:"scope"`
	CreatedBy  string      `gorm:"column:created_by;type:varchar(200)"                    json:"created_by"`
	Body       string      `gorm:"column:body;type:text;not null"                         json:"body"`
	Tags       StringSlice `gorm:"column:tags;type:jsonb"                                 json:"tags"`
	UsageCount int         `gorm:"column:usage_count;default:0"                           json:"usage_count"`
	UserID     string      `gorm:"column:user_id;type:varchar(36);index"                  json:"user_id,omitempty"`
	LastUsedAt *time.Time  `gorm:"column:last_used_at"                                    json:"last_used_at,omitempty"`
}

func (EmailTemplate) TableName() string { return "email_templates" }
