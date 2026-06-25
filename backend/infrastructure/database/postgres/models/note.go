package models

// Note is the gorm-tagged twin of business/_cores/models.Note — a staff-authored
// annotation on a contact.
type Note struct {
	BaseModel `gorm:"embedded"`
	ContactID string `gorm:"column:contact_id;type:varchar(36);not null;index" json:"contact_id"`
	AuthorID  string `gorm:"column:author_id;type:varchar(36);index"           json:"author_id"`
	AuthorTag string `gorm:"column:author_tag;type:varchar(200)"               json:"author_tag"`
	Body      string `gorm:"column:body;type:text;not null"                    json:"body"`
	Pinned    bool   `gorm:"column:pinned;default:false"                       json:"pinned"`
}

func (Note) TableName() string { return "contact_notes" }
