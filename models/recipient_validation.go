// models/recipient_validation.go
package models

import "time"

// RecipientValidation — persists every email validation result.
//
// The mock's /send-email/validate-recipients returns:
//   valid:   [{email}]
//   invalid: [{email, reason, code}]
//   codes:   550 (invalid format), 551 (non-deliverable), 553 (non-existing DNS)
//
// We keep a running tally of non_delivery_count and bounce_count so the
// system can warn before dispatching to a repeatedly failing address.
type RecipientValidation struct {
	BaseModel        `gorm:"embedded"`
	Email            string    `gorm:"column:email;type:varchar(200);not null;index"      json:"email"`
	IsValid          bool      `gorm:"column:is_valid;default:true;index"                 json:"is_valid"`
	Reason           string    `gorm:"column:reason;type:varchar(200)"                    json:"reason"`
	Code             int       `gorm:"column:code;default:0"                              json:"code"`
	ValidatedAt      time.Time `gorm:"column:validated_at;not null"                       json:"validated_at"`
	NonDeliveryCount int       `gorm:"column:non_delivery_count;default:0"                json:"non_delivery_count"`
	BounceCount      int       `gorm:"column:bounce_count;default:0"                      json:"bounce_count"`
}

func (RecipientValidation) TableName() string { return "recipient_validations" }
