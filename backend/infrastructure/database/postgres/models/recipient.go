package models

// Recipient is the gorm-tagged persistence twin of business/_cores/models.Recipient.
// Params is stored as PostgreSQL JSONB (see the JSONB type in types.go).
type Recipient struct {
	BaseModel `gorm:"embedded"`
	Email     string `gorm:"column:email;type:varchar(200);not null;uniqueIndex" json:"email"`
	Params    JSONB  `gorm:"column:params;type:jsonb"                            json:"params"`
}

func (Recipient) TableName() string { return "recipients" }
