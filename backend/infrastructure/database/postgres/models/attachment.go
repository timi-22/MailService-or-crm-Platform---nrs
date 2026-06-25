package models

// Attachment is the gorm-tagged persistence twin of business/_cores/models.Attachment.
// Column types and defaults are copied verbatim from the legacy schema.
type Attachment struct {
	BaseModel   `gorm:"embedded"`
	CampaignID  string `gorm:"column:campaign_id;type:varchar(36);not null;index" json:"campaign_id"`
	UserID      string `gorm:"column:user_id;type:varchar(36);not null"           json:"user_id"`
	Bucket      string `gorm:"column:bucket;type:varchar(200);not null"           json:"bucket"`
	ObjectKey   string `gorm:"column:object_key;type:varchar(500);not null"       json:"object_key"`
	FileName    string `gorm:"column:file_name;type:varchar(500);not null"        json:"file_name"`
	FileSize    int64  `gorm:"column:file_size;not null"                          json:"file_size"`
	ContentType string `gorm:"column:content_type;type:varchar(200)"              json:"content_type"`
}

func (Attachment) TableName() string { return "attachments" }
