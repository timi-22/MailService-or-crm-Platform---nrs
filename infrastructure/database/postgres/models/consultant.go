package models

import "time"

// Consultant is the gorm-tagged twin of business/_cores/models.Consultant — the
// CRM's locally-managed tax-consultant directory record (no external sync source,
// unlike taxpayer_details).
type Consultant struct {
	BaseModel `gorm:"embedded"`
	OwnerID   string `gorm:"column:owner_id;type:varchar(36);index"            json:"owner_id"`
	FullName  string `gorm:"column:full_name;type:varchar(200);not null;index" json:"full_name"`
	Email     string `gorm:"column:email;type:varchar(200);index"              json:"email"`
	Phone     string `gorm:"column:phone;type:varchar(40);index"               json:"phone"`
	TIN       string `gorm:"column:tin;type:varchar(40);index"                 json:"tin"`
	Firm      string `gorm:"column:firm;type:varchar(200)"                     json:"firm"`
	Title     string `gorm:"column:title;type:varchar(120)"                    json:"title"`
	TaxOffice string `gorm:"column:tax_office;type:varchar(160);index"         json:"tax_office"`
	State     string `gorm:"column:state;type:varchar(80);index"               json:"state"`
	Address   string `gorm:"column:address;type:varchar(300)"                  json:"address"`

	Status  string `gorm:"column:status;type:varchar(20);default:'active';index" json:"status"`
	Source  string `gorm:"column:source;type:varchar(20);default:'manual'"       json:"source"`
	Summary string `gorm:"column:summary;type:text"                             json:"summary"`

	LastContactedAt *time.Time `gorm:"column:last_contacted_at"            json:"last_contacted_at"`
	CreatedBy       string     `gorm:"column:created_by;type:varchar(200)" json:"created_by"`
}

func (Consultant) TableName() string { return "consultants" }
