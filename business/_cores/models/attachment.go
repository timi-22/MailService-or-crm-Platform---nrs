package models

// Attachment — a file stored in object storage (MinIO), linked to a campaign.
// Every recipient in that campaign receives the same attachment(s); the worker
// fetches the bytes by ObjectKey and sends them inline. This is the pure domain
// twin (json tags only).
type Attachment struct {
	BaseModel
	CampaignID  string `json:"campaign_id"`
	UserID      string `json:"user_id"`
	Bucket      string `json:"bucket"`
	ObjectKey   string `json:"object_key"`
	FileName    string `json:"file_name"`
	FileSize    int64  `json:"file_size"`
	ContentType string `json:"content_type"`
}
