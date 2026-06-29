package models

import "time"

// MessageLog is the gorm-tagged twin of business/_cores/models.MessageLog — the
// SMS/RCS per-recipient delivery record (email keeps its own email_logs table).
type MessageLog struct {
	BaseModel  `gorm:"embedded"`
	CampaignID string `gorm:"column:campaign_id;type:varchar(36);not null;index" json:"campaign_id"`
	UserID     string `gorm:"column:user_id;type:varchar(36);not null;index"     json:"user_id"`
	Channel    string `gorm:"column:channel;type:varchar(16);not null;index"     json:"channel"`
	Provider   string `gorm:"column:provider;type:varchar(20)"                   json:"provider"`
	// Tag — denormalised campaign tag (see EmailLog.Tag) for the grouped message view.
	Tag       string `gorm:"column:campaign_tag;type:varchar(200);index"        json:"campaign_tag"`
	ToAddress string `gorm:"column:to_address;type:varchar(40);not null;index"  json:"to_address"`
	// SerialNumber — denormalised recipient serial for the Past Campaigns search.
	SerialNumber string `gorm:"column:serial_number;type:varchar(100);index" json:"serial_number"`
	Sender       string `gorm:"column:sender;type:varchar(40)"                     json:"sender"`
	ContentType  string `gorm:"column:content_type;type:varchar(20)"               json:"content_type"`
	Preview      string `gorm:"column:preview;type:text"                           json:"preview"`

	Status            string     `gorm:"column:status;type:varchar(20);default:'queued';index" json:"status"`
	ProviderMessageID string     `gorm:"column:provider_message_id;type:varchar(120)"          json:"provider_message_id"`
	Segments          int        `gorm:"column:segments;default:1"                             json:"segments"`
	SentAt            *time.Time `gorm:"column:sent_at;index"                                  json:"sent_at"`
	DeliveredAt       *time.Time `gorm:"column:delivered_at"                                   json:"delivered_at"`
	ReadAt            *time.Time `gorm:"column:read_at"                                        json:"read_at"`
	Failed            bool       `gorm:"column:failed;default:false"                          json:"failed"`
	ErrorReason       string     `gorm:"column:error_reason;type:text"                         json:"error_reason"`
}

func (MessageLog) TableName() string { return "message_logs" }
