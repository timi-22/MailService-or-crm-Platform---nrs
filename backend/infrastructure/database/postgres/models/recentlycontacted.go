package models

import "time"

// RecentlyContacted is the gorm-tagged persistence twin of
// business/_cores/models.RecentlyContacted. (user_id, recipient_email) is a
// composite unique key — the send/dispatch path upserts on it, incrementing
// sent_count and bumping last_contacted_at on conflict — so there is exactly one
// aggregate row per user/recipient pair. recipient_tax_id is nullable (a
// recipient may have no TIN). The (user_id, last_contacted_at) read index for the
// list view is created in migrations.createIndexes.
type RecentlyContacted struct {
	BaseModel `gorm:"embedded"`
	UserID    string `gorm:"column:user_id;type:varchar(36);not null;uniqueIndex:uniq_recently_contacted_user_email,priority:1"        json:"user_id"`
	// OfficeID — denormalised initiator office for the view scope (composite
	// (office_id, last_contacted_at) read index lives in migrations.createIndexes).
	OfficeID        int       `gorm:"column:office_id;not null;default:0"                                                                       json:"office_id"`
	RecipientEmail  string    `gorm:"column:recipient_email;type:varchar(200);not null;uniqueIndex:uniq_recently_contacted_user_email,priority:2" json:"recipient_email"`
	RecipientTaxID  *string   `gorm:"column:recipient_tax_id;type:varchar(50);index"                                                            json:"recipient_tax_id,omitempty"`
	LastContactedAt time.Time `gorm:"column:last_contacted_at;index"                                                                            json:"last_contacted_at"`
	SentCount       int       `gorm:"column:sent_count;not null;default:0"                                                                      json:"sent_count"`
}

func (RecentlyContacted) TableName() string { return "recently_contacted" }
