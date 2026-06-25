package models

import "time"

// Contact is the gorm-tagged twin of business/_cores/models.Contact — the CRM's
// durable taxpayer/correspondent identity.
type Contact struct {
	BaseModel `gorm:"embedded"`
	OwnerID   string `gorm:"column:owner_id;type:varchar(36);index"   json:"owner_id"`
	FullName  string `gorm:"column:full_name;type:varchar(200);not null;index" json:"full_name"`
	Email     string `gorm:"column:email;type:varchar(200);index"     json:"email"`
	Phone     string `gorm:"column:phone;type:varchar(40);index"      json:"phone"`
	TIN       string `gorm:"column:tin;type:varchar(40);index"        json:"tin"`
	Company   string `gorm:"column:company;type:varchar(200)"         json:"company"`
	Title     string `gorm:"column:title;type:varchar(120)"           json:"title"`
	TaxOffice string `gorm:"column:tax_office;type:varchar(160);index" json:"tax_office"`
	State     string `gorm:"column:state;type:varchar(80);index"      json:"state"`
	Address   string `gorm:"column:address;type:varchar(300)"         json:"address"`

	ContactType      string      `gorm:"column:contact_type;type:varchar(20);default:'taxpayer';index" json:"contact_type"`
	Status           string      `gorm:"column:status;type:varchar(20);default:'active';index"        json:"status"`
	PreferredChannel string      `gorm:"column:preferred_channel;type:varchar(16);default:'email'"     json:"preferred_channel"`
	Tags             StringSlice `gorm:"column:tags;type:jsonb"                                        json:"tags"`
	Source           string      `gorm:"column:source;type:varchar(20);default:'manual'"              json:"source"`
	Summary          string      `gorm:"column:summary;type:text"                                     json:"summary"`

	LastContactedAt *time.Time `gorm:"column:last_contacted_at" json:"last_contacted_at"`
	CreatedBy       string     `gorm:"column:created_by;type:varchar(200)" json:"created_by"`
}

func (Contact) TableName() string { return "contacts" }
