package models

// Sender is the gorm-tagged persistence twin of business/_cores/models.Sender —
// the unified, office-scoped sender directory across email/SMS/RCS. The composite
// unique (channel, provider, address) keeps exactly one row per identity per
// transport; the (office_id, channel) read index that backs the scoped,
// channel-filtered list view is created in migrations.createIndexes.
type Sender struct {
	BaseModel    `gorm:"embedded"`
	UserID       string `gorm:"column:user_id;type:varchar(36);not null;index"                                                         json:"user_id"`
	OfficeID     int    `gorm:"column:office_id;not null;default:0"                                                                    json:"office_id"`
	Channel      string `gorm:"column:channel;type:varchar(16);not null;uniqueIndex:uniq_senders_channel_provider_address,priority:1"  json:"channel"`
	Provider     string `gorm:"column:provider;type:varchar(20);not null;uniqueIndex:uniq_senders_channel_provider_address,priority:2" json:"provider"`
	Address      string `gorm:"column:address;type:varchar(200);not null;uniqueIndex:uniq_senders_channel_provider_address,priority:3" json:"address"`
	DisplayName  string `gorm:"column:display_name;type:varchar(200);not null"  json:"display_name"`
	ReplyTo      string `gorm:"column:reply_to;type:varchar(200)"               json:"reply_to,omitempty"`
	CredentialID string `gorm:"column:credential_id;type:varchar(36);index"     json:"credential_id,omitempty"`
	IsDefault    bool   `gorm:"column:is_default;default:false"                 json:"is_default"`
	Status       string `gorm:"column:status;type:varchar(20);default:'active'" json:"status"`
	SentCount    int    `gorm:"column:sent_count;default:0"                     json:"sent_count"`
}

func (Sender) TableName() string { return "senders" }
