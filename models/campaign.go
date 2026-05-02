// models/campaign.go
package models

import "time"

// Campaign — one "Send" button click. Created by /send-email/dispatch.
//
// Mock dispatch request fields:
//   sender_id, sender_address, reply_to, subject, body, mode, job_id, total, recipients[]
//
// Mock dispatch response fields:
//   job_id, total, sse_url → status tracked via SSE stream
//
// Status values match the mock SSE stream: queued → sending → done | failed
type Campaign struct {
	BaseModel     `gorm:"embedded"`
	UserID        string     `gorm:"column:user_id;type:varchar(36);not null;index"        json:"user_id"`
	SenderID      string     `gorm:"column:sender_id;type:varchar(36);index"               json:"sender_id"`
	SenderAddress string     `gorm:"column:sender_address;type:varchar(200);not null"      json:"sender_address"`
	ReplyTo       string     `gorm:"column:reply_to;type:varchar(200)"                     json:"reply_to"`
	Subject       string     `gorm:"column:subject;type:varchar(500);not null"             json:"subject"`
	Body          string     `gorm:"column:body;type:text;not null"                        json:"body"`
	Mode          string     `gorm:"column:mode;type:varchar(20);default:'single'"         json:"mode"`   // "single" | "bulk"
	JobID         string     `gorm:"column:job_id;type:varchar(200);uniqueIndex"           json:"job_id"` // returned in dispatch response + used in SSE URL
	Total         int        `gorm:"column:total;default:0"                                json:"total"`
	SentCount     int        `gorm:"column:sent_count;default:0"                           json:"sent_count"`
	Status        string     `gorm:"column:status;type:varchar(20);default:'queued';index" json:"status"`
	HasAttachment bool       `gorm:"column:has_attachment;default:false"                   json:"has_attachment"`
	QueuedAt      *time.Time `gorm:"column:queued_at"                                      json:"queued_at"`
	CompletedAt   *time.Time `gorm:"column:completed_at"                                   json:"completed_at"`
}

func (Campaign) TableName() string { return "campaigns" }
