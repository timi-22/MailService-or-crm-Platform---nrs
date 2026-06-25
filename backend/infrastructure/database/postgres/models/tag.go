package models

// Tag is the gorm-tagged twin of business/_cores/models.Tag — the colour-coded
// label catalogue powering contact segmentation.
type Tag struct {
	BaseModel   `gorm:"embedded"`
	Name        string `gorm:"column:name;type:varchar(80);not null;index"  json:"name"`
	Color       string `gorm:"column:color;type:varchar(16);default:'#b91c1c'" json:"color"`
	Description string `gorm:"column:description;type:varchar(300)"         json:"description"`
	OwnerID     string `gorm:"column:owner_id;type:varchar(36);index"       json:"owner_id"`
	UsageCount  int    `gorm:"column:usage_count;default:0"                 json:"usage_count"`
}

func (Tag) TableName() string { return "tags" }
