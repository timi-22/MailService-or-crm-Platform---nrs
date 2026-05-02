// models/recipient.go
package models

// Recipient — a taxpayer or entity that can receive emails.
//
// The mock's dummyRecipients use positional params: 1stparam (company name),
// 2ndparam (taxpayer ID / TIN), 3rdparam (tax office), 4thparam (address),
// 5thparam (assessment period) — and the template system supports up to 30thparam.
//
// We store params as JSONB so the schema never changes regardless of how many
// params a recipient has. Example stored value:
//   { "1stparam": "JOHN DOE ENTERPRISES LTD", "2ndparam": "12345678-0001", ... }
//
// Search: by email, params->>'1stparam' (name), params->>'2ndparam' (TIN).
type Recipient struct {
	BaseModel `gorm:"embedded"`
	Email     string `gorm:"column:email;type:varchar(200);not null;uniqueIndex" json:"email"`
	Params    JSONB  `gorm:"column:params;type:jsonb"                            json:"params"`
}

func (Recipient) TableName() string { return "recipients" }
