// models/email_log.go
package models

import "time"

// EmailLog — one row per individual email sent.
//
// Every field name is taken verbatim from the mock's pastEmailLogs map keys:
//   from_address, reply_to, to_address, subject, has_attachment,
//   sent_at, delivered_at, viewed_at, clicked_at, status,
//   delivered, bounced, failed, viewed, clicked,
//   error_reason, smtp_code
//
// Written by the SMTP worker as it processes each recipient in a campaign.
// The SSE stream reads job progress from here.
type EmailLog struct {
	BaseModel     `gorm:"embedded"`
	CampaignID    string     `gorm:"column:campaign_id;type:varchar(36);not null;index"    json:"campaign_id"`
	UserID        string     `gorm:"column:user_id;type:varchar(36);not null;index"        json:"user_id"`
	// Exact mock field names
	FromAddress   string     `gorm:"column:from_address;type:varchar(200);not null;index"  json:"from_address"`
	ReplyTo       string     `gorm:"column:reply_to;type:varchar(200)"                     json:"reply_to"`
	ToAddress     string     `gorm:"column:to_address;type:varchar(200);not null;index"    json:"to_address"`
	Subject       string     `gorm:"column:subject;type:varchar(500)"                      json:"subject"`
	HasAttachment bool       `gorm:"column:has_attachment;default:false"                   json:"has_attachment"`
	SentAt        *time.Time `gorm:"column:sent_at;index"                                  json:"sent_at"`
	DeliveredAt   *time.Time `gorm:"column:delivered_at"                                   json:"delivered_at"`
	ViewedAt      *time.Time `gorm:"column:viewed_at"                                      json:"viewed_at"`
	ClickedAt     *time.Time `gorm:"column:clicked_at"                                     json:"clicked_at"`
	// Status string — exactly as mock: sent|delivered|viewed|clicked|bounced|failed|deferred
	Status        string     `gorm:"column:status;type:varchar(20);default:'sent';index"   json:"status"`
	// Boolean flags — exact mock field names
	Delivered     bool       `gorm:"column:delivered;default:false"                        json:"delivered"`
	Bounced       bool       `gorm:"column:bounced;default:false"                          json:"bounced"`
	Failed        bool       `gorm:"column:failed;default:false"                           json:"failed"`
	Viewed        bool       `gorm:"column:viewed;default:false"                           json:"viewed"`
	Clicked       bool       `gorm:"column:clicked;default:false"                          json:"clicked"`
	ErrorReason   string     `gorm:"column:error_reason;type:text"                         json:"error_reason"`
	SMTPCode      int        `gorm:"column:smtp_code;default:0"                            json:"smtp_code"`
}

func (EmailLog) TableName() string { return "email_logs" }
