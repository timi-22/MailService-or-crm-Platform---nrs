package models

import "time"

// Campaign is the gorm-tagged persistence twin of business/_cores/models.Campaign.
// Column types and defaults are copied verbatim from the legacy schema so
// AutoMigrate produces an identical table.
type Campaign struct {
	BaseModel `gorm:"embedded"`
	UserID    string `gorm:"column:user_id;type:varchar(36);not null;index"        json:"user_id"`
	// Channel/Provider default to email/smtp so AutoMigrate backfills every
	// pre-existing row with the legacy values — the email pipeline is unchanged.
	Channel       string `gorm:"column:channel;type:varchar(16);default:'email';index" json:"channel"`
	Provider      string `gorm:"column:provider;type:varchar(20);default:'smtp'"       json:"provider"`
	SenderID      string `gorm:"column:sender_id;type:varchar(36);index"               json:"sender_id"`
	SenderAddress string `gorm:"column:sender_address;type:varchar(200);not null"      json:"sender_address"`
	ReplyTo       string `gorm:"column:reply_to;type:varchar(200)"                     json:"reply_to"`
	// Tag is the free-text campaign tag/title from the wizard's first step; it groups
	// campaigns in the Past Campaigns view. Denormalised onto email_logs/message_logs.
	Tag           string     `gorm:"column:campaign_tag;type:varchar(200);index"           json:"campaign_tag"`
	Subject       string     `gorm:"column:subject;type:varchar(500);not null"             json:"subject"`
	Body          string     `gorm:"column:body;type:text;not null"                        json:"body"`
	Mode          string     `gorm:"column:mode;type:varchar(20);default:'single'"         json:"mode"`
	JobID         string     `gorm:"column:job_id;type:varchar(200);uniqueIndex"           json:"job_id"`
	Total         int        `gorm:"column:total;default:0"                                json:"total"`
	SentCount     int        `gorm:"column:sent_count;default:0"                           json:"sent_count"`
	Status        string     `gorm:"column:status;type:varchar(20);default:'queued';index" json:"status"`
	HasAttachment bool       `gorm:"column:has_attachment;default:false"                   json:"has_attachment"`
	QueuedAt      *time.Time `gorm:"column:queued_at"                                      json:"queued_at"`
	// ScheduledAt — the future instant a scheduled send was deferred to (the dispatch
	// published its jobs with a broker delay). Nil for an immediate send. Nullable so
	// AutoMigrate backfills every pre-existing row with NULL.
	ScheduledAt *time.Time `gorm:"column:scheduled_at"                                   json:"scheduled_at"`
	CompletedAt *time.Time `gorm:"column:completed_at"                                   json:"completed_at"`
}

func (Campaign) TableName() string { return "campaigns" }
