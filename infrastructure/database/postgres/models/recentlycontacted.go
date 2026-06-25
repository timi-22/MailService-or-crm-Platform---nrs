package models

import "time"

// RecentlyContacted is the gorm-tagged persistence twin of
// business/_cores/models.RecentlyContacted. (recipient_email, recipient_tax_id) is
// a GLOBAL composite unique key — the send/dispatch path upserts on it,
// incrementing sent_count and bumping last_contacted_at on conflict — so there is
// exactly one aggregate row per recipient/TIN pair across the whole service, not
// one per user. The list view is office-scoped (not per-user), so two officers
// contacting the same recipient fold into a single row whose sent_count is the
// combined tally. TIN is in the key because one email address can serve more than
// one taxpayer, so the same address under two TINs is two rows, not one collapsed
// aggregate. recipient_tax_id is "" (never NULL) when the recipient has no TIN — a
// non-null value keeps the ON CONFLICT well-defined for TIN-less rows. user_id and
// office_id are denormalised "last contacted by / from" attributes (refreshed to
// the latest toucher), no longer part of the identity.
//
// The tag intentionally omits NOT NULL on recipient_tax_id and the cross-user dedup
// it requires: both, plus the drop of the superseded user-scoped indexes, are done
// by the RescopeRecentlyContactedGlobal pseudo-migration, which runs BEFORE
// AutoMigrate so existing rows are folded down to one-per-(email,TIN) before
// AutoMigrate builds this unique index — a pre-existing cross-user duplicate would
// otherwise fail the CREATE UNIQUE INDEX. The (office_id, last_contacted_at) read
// index for the list view is created in migrations.createIndexes.
type RecentlyContacted struct {
	BaseModel `gorm:"embedded"`
	// UserID / OfficeID — denormalised "last contacted by / from" the most recent
	// toucher; neither is part of the unique key any more (the view is office-scoped,
	// not per-user). office_id carries the (office_id, last_contacted_at) read index
	// built in migrations.createIndexes.
	UserID          string    `gorm:"column:user_id;type:varchar(36);not null"                                                                    json:"user_id"`
	OfficeID        int       `gorm:"column:office_id;not null;default:0"                                                                         json:"office_id"`
	RecipientEmail  string    `gorm:"column:recipient_email;type:varchar(200);not null;uniqueIndex:uniq_recently_contacted_email_tin,priority:1"  json:"recipient_email"`
	RecipientTaxID  string    `gorm:"column:recipient_tax_id;type:varchar(50);default:'';uniqueIndex:uniq_recently_contacted_email_tin,priority:2" json:"recipient_tax_id"`
	LastContactedAt time.Time `gorm:"column:last_contacted_at;index"                                                                              json:"last_contacted_at"`
	SentCount       int       `gorm:"column:sent_count;not null;default:0"                                                                        json:"sent_count"`
}

func (RecentlyContacted) TableName() string { return "recently_contacted" }
