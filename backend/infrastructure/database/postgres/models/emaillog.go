package models

import "time"

// EmailLog is the gorm-tagged persistence twin of business/_cores/models.EmailLog.
// Column types and defaults are copied verbatim from the legacy schema.
type EmailLog struct {
	BaseModel  `gorm:"embedded"`
	CampaignID string `gorm:"column:campaign_id;type:varchar(36);not null;index"    json:"campaign_id"`
	UserID     string `gorm:"column:user_id;type:varchar(36);not null;index"        json:"user_id"`
	// OfficeID — denormalised sender office for the view scope. default 0 so
	// AutoMigrate backfills legacy rows; the composite (office_id, sent_at) read
	// index is created in migrations.createIndexes.
	OfficeID int `gorm:"column:office_id;not null;default:0" json:"office_id"`
	// Channel/Provider default to email/smtp; the email path never changes them, so
	// existing rows + the wire contract are unchanged. They let a unified messages
	// view union email_logs with message_logs without forking the read model.
	Channel     string `gorm:"column:channel;type:varchar(16);default:'email';index" json:"channel"`
	Provider    string `gorm:"column:provider;type:varchar(20);default:'smtp'"       json:"provider"`
	FromAddress string `gorm:"column:from_address;type:varchar(200);not null;index"  json:"from_address"`
	ReplyTo     string `gorm:"column:reply_to;type:varchar(200)"                     json:"reply_to"`
	ToAddress   string `gorm:"column:to_address;type:varchar(200);not null;index"    json:"to_address"`
	Subject     string `gorm:"column:subject;type:varchar(500)"                      json:"subject"`
	// Body — the actual personalised email sent to this recipient (template after the
	// taxpayer merge). text, nullable so AutoMigrate backfills legacy rows with NULL.
	Body          string     `gorm:"column:body;type:text"                                 json:"body"`
	HasAttachment bool       `gorm:"column:has_attachment;default:false"                   json:"has_attachment"`
	SentAt        *time.Time `gorm:"column:sent_at;index"                                  json:"sent_at"`
	DeliveredAt   *time.Time `gorm:"column:delivered_at"                                   json:"delivered_at"`
	ViewedAt      *time.Time `gorm:"column:viewed_at"                                      json:"viewed_at"`
	ClickedAt     *time.Time `gorm:"column:clicked_at"                                     json:"clicked_at"`
	Status        string     `gorm:"column:status;type:varchar(20);default:'sent';index"   json:"status"`
	Delivered     bool       `gorm:"column:delivered;default:false"                        json:"delivered"`
	Bounced       bool       `gorm:"column:bounced;default:false"                          json:"bounced"`
	Failed        bool       `gorm:"column:failed;default:false"                           json:"failed"`
	Viewed        bool       `gorm:"column:viewed;default:false"                           json:"viewed"`
	Clicked       bool       `gorm:"column:clicked;default:false"                          json:"clicked"`
	ErrorReason   string     `gorm:"column:error_reason;type:text"                         json:"error_reason"`
	SMTPCode      int        `gorm:"column:smtp_code;default:0"                            json:"smtp_code"`
}

func (EmailLog) TableName() string { return "email_logs" }
