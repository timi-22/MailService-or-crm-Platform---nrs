package models

import "time"

// Activity is the gorm-tagged twin of business/_cores/models.Activity — the
// append-only CRM/ticket timeline event. Meta is free-form JSONB.
type Activity struct {
	BaseModel   `gorm:"embedded"`
	ContactID   string `gorm:"column:contact_id;type:varchar(36);index" json:"contact_id"`
	TicketID    string `gorm:"column:ticket_id;type:varchar(36);index"  json:"ticket_id"`
	Type        string `gorm:"column:type;type:varchar(40);index"       json:"type"`
	Title       string `gorm:"column:title;type:varchar(300)"           json:"title"`
	Description string `gorm:"column:description;type:text"             json:"description"`
	Channel     string `gorm:"column:channel;type:varchar(16)"          json:"channel"`

	ActorID  string `gorm:"column:actor_id;type:varchar(36)"  json:"actor_id"`
	ActorTag string `gorm:"column:actor_tag;type:varchar(200)" json:"actor_tag"`
	Meta     JSONB  `gorm:"column:meta;type:jsonb"            json:"meta"`

	OccurredAt time.Time `gorm:"column:occurred_at;index" json:"occurred_at"`
}

func (Activity) TableName() string { return "activities" }
