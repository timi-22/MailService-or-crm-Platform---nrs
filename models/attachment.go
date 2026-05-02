// models/attachment.go
package models

// Attachment — a file stored in MinIO, linked to a campaign.
// Every recipient in that campaign receives the same attachment(s).
// The SMTP worker fetches the actual bytes from MinIO and sends them
// inline — not as links. Total per-message limit is 5.5 MB.
type Attachment struct {
	BaseModel   `gorm:"embedded"`
	CampaignID  string `gorm:"column:campaign_id;type:varchar(36);not null;index" json:"campaign_id"`
	UserID      string `gorm:"column:user_id;type:varchar(36);not null"           json:"user_id"`
	Bucket      string `gorm:"column:bucket;type:varchar(200);not null"           json:"bucket"`
	ObjectKey   string `gorm:"column:object_key;type:varchar(500);not null"       json:"object_key"`
	FileName    string `gorm:"column:file_name;type:varchar(500);not null"        json:"file_name"`
	FileSize    int64  `gorm:"column:file_size;not null"                          json:"file_size"` // bytes
	ContentType string `gorm:"column:content_type;type:varchar(200)"              json:"content_type"`
}

func (Attachment) TableName() string { return "attachments" }
