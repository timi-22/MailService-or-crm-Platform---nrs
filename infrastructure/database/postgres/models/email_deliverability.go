package models

import "time"

// EmailDeliverability is the LOCAL suppression ledger keyed by email address: one
// row per address that has ever failed to deliver. The worker consults it BEFORE
// every send — when failure_count rises ABOVE the suppress threshold the address is
// skipped and its log row marked FAILED ("undeliverable count > N"); every fresh
// failure upserts here (count +1) so a flaky address eventually suppresses itself.
// recipient_id / recipient_type carry WHO the address last belonged to (a taxpayer,
// staff, or consultant id — all strings) so the FE deliverability page can be
// searched by either the email OR that id.
type EmailDeliverability struct {
	// EmailAddress is the natural primary key — normalised to lower-cased / trimmed
	// before write so the gate and the upsert agree on one canonical form.
	EmailAddress  string    `gorm:"column:email_address;primaryKey;type:varchar(255)" json:"email_address"`
	RecipientID   string    `gorm:"column:recipient_id;type:varchar(64);index"        json:"recipient_id,omitempty"`
	RecipientType string    `gorm:"column:recipient_type;type:varchar(20)"            json:"recipient_type,omitempty"`
	FailureCount  int       `gorm:"column:failure_count;not null;default:0"           json:"failure_count"`
	LastReason    string    `gorm:"column:last_reason;type:varchar(500)"              json:"last_reason,omitempty"`
	LastFailedAt  time.Time `gorm:"column:last_failed_at"                             json:"last_failed_at,omitempty"`
	CreatedAt     time.Time `gorm:"column:created_at"                                 json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"                                 json:"updated_at"`
}

func (EmailDeliverability) TableName() string { return "email_deliverability" }
