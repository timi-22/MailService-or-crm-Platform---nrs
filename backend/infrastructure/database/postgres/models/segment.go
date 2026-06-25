package models

// Segment is the gorm-tagged twin of business/_cores/models.Segment — a saved
// audience. The typed domain SegmentFilter is marshalled into the filter JSONB
// doc by the mapper; static membership lives in the member_ids JSONB array.
type Segment struct {
	BaseModel   `gorm:"embedded"`
	Name        string `gorm:"column:name;type:varchar(160);not null;index" json:"name"`
	Description string `gorm:"column:description;type:varchar(500)"         json:"description"`
	OwnerID     string `gorm:"column:owner_id;type:varchar(36);index"       json:"owner_id"`
	Type        string `gorm:"column:type;type:varchar(16);default:'dynamic'" json:"type"`

	Filter      JSONDoc     `gorm:"column:filter;type:jsonb"     json:"-"`
	MemberIDs   StringSlice `gorm:"column:member_ids;type:jsonb" json:"member_ids"`
	MemberCount int         `gorm:"column:member_count;default:0" json:"member_count"`
}

func (Segment) TableName() string { return "segments" }
