package models

import "time"

// Ticket is the gorm-tagged twin of business/_cores/models.Ticket — the
// customer-service case with an SLA clock and a CRM-contact link.
type Ticket struct {
	BaseModel   `gorm:"embedded"`
	ReferenceNo string `gorm:"column:reference_no;type:varchar(40);uniqueIndex" json:"reference_no"`

	ContactID    string `gorm:"column:contact_id;type:varchar(36);index"   json:"contact_id"`
	ContactName  string `gorm:"column:contact_name;type:varchar(200)"      json:"contact_name"`
	ContactEmail string `gorm:"column:contact_email;type:varchar(200)"     json:"contact_email"`
	ContactPhone string `gorm:"column:contact_phone;type:varchar(40)"      json:"contact_phone"`
	TIN          string `gorm:"column:tin;type:varchar(40);index"          json:"tin"`
	TaxOffice    string `gorm:"column:tax_office;type:varchar(160);index"  json:"tax_office"`

	Subject     string `gorm:"column:subject;type:varchar(300);not null"            json:"subject"`
	Description string `gorm:"column:description;type:text"                        json:"description"`
	Category    string `gorm:"column:category;type:varchar(80);index"              json:"category"`
	Status      string `gorm:"column:status;type:varchar(20);default:'OPEN';index" json:"status"`
	Priority    string `gorm:"column:priority;type:varchar(16);default:'medium';index" json:"priority"`
	Channel     string `gorm:"column:channel;type:varchar(16);default:'portal'"    json:"channel"`

	AssignedTo     string     `gorm:"column:assigned_to;type:varchar(40);index" json:"assigned_to"`
	AssignedToName string     `gorm:"column:assigned_to_name;type:varchar(200)" json:"assigned_to_name"`
	AssignedBy     string     `gorm:"column:assigned_by;type:varchar(40)"       json:"assigned_by"`
	AssignedAt     *time.Time `gorm:"column:assigned_at"                        json:"assigned_at"`

	ResolvedAt      *time.Time `gorm:"column:resolved_at"                json:"resolved_at"`
	ResolvedBy      string     `gorm:"column:resolved_by;type:varchar(40)" json:"resolved_by"`
	ResolutionNotes string     `gorm:"column:resolution_notes;type:text" json:"resolution_notes"`
	ClosedAt        *time.Time `gorm:"column:closed_at"                  json:"closed_at"`

	SLAStart time.Time `gorm:"column:sla_start"       json:"sla_start"`
	SLADue   time.Time `gorm:"column:sla_due;index"   json:"sla_due"`

	Rating *int `gorm:"column:rating" json:"rating"`

	CreatedBy     string `gorm:"column:created_by;type:varchar(40);index" json:"created_by"`
	CreatedByName string `gorm:"column:created_by_name;type:varchar(200)" json:"created_by_name"`
}

func (Ticket) TableName() string { return "tickets" }

// TicketComment is the gorm-tagged twin of business/_cores/models.TicketComment.
type TicketComment struct {
	BaseModel  `gorm:"embedded"`
	TicketID   string `gorm:"column:ticket_id;type:varchar(36);not null;index" json:"ticket_id"`
	AuthorID   string `gorm:"column:author_id;type:varchar(40)"                json:"author_id"`
	AuthorName string `gorm:"column:author_name;type:varchar(200)"             json:"author_name"`
	AuthorType string `gorm:"column:author_type;type:varchar(20);default:'staff'" json:"author_type"`
	Body       string `gorm:"column:body;type:text;not null"                   json:"body"`
	IsInternal bool   `gorm:"column:is_internal;default:false"                 json:"is_internal"`
}

func (TicketComment) TableName() string { return "ticket_comments" }
