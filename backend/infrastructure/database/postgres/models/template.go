package models

import "time"

// EmailTemplate — scope is strictly "system" or "personal".
//
// system  → created_by="SYSTEM", user_id="" — visible to everyone, editable only by super admins.
// personal → created_by=user's name, user_id=owner uuid — visible only to that user.
type EmailTemplate struct {
	BaseModel `gorm:"embedded"`
	Name      string `gorm:"column:name;type:varchar(200);not null"                 json:"name"`
	Subject   string `gorm:"column:subject;type:varchar(500);not null"              json:"subject"`
	Scope     string `gorm:"column:scope;type:varchar(20);default:'personal';index" json:"scope"`
	// Channel defaults to email so existing templates read back identically. SMS
	// templates use Body as the text; RCS templates carry the structured payload in
	// RCSBody (a JSONB doc) and leave Subject/Body empty. Body is no longer NOT NULL
	// because an RCS template has no plain body — AutoMigrate widens the column.
	Channel    string      `gorm:"column:channel;type:varchar(16);default:'email';index"  json:"channel"`
	CreatedBy  string      `gorm:"column:created_by;type:varchar(200)"                    json:"created_by"`
	Body       string      `gorm:"column:body;type:text"                                  json:"body"`
	RCSBody    JSONDoc     `gorm:"column:rcs_body;type:jsonb"                             json:"-"`
	Tags       StringSlice `gorm:"column:tags;type:jsonb"                                 json:"tags"`
	UsageCount int         `gorm:"column:usage_count;default:0"                           json:"usage_count"`
	UserID     string      `gorm:"column:user_id;type:varchar(36);index"                  json:"user_id,omitempty"`
	LastUsedAt *time.Time  `gorm:"column:last_used_at"                                    json:"last_used_at,omitempty"`
}

func (EmailTemplate) TableName() string { return "email_templates" }
