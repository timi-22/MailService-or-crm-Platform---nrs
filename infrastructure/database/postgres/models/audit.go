package models

import "time"

// AuditLog is the gorm-tagged persistence twin of business/_cores/models.AuditLog
// — one row per recorded user action. actor_id is the user uuid ("" for
// system/anonymous); actor_ir is the actor's IR number and actor_tag the human
// label. `at` is the canonical event timestamp (indexed) and the column the audit
// list keyset-paginates on; created_at from BaseModel is row bookkeeping.
type AuditLog struct {
	BaseModel `gorm:"embedded"`
	ActorID   string    `gorm:"column:actor_id;type:varchar(36);index" json:"actor_id,omitempty"`
	ActorIR   string    `gorm:"column:actor_ir;type:varchar(40)" json:"actor_ir,omitempty"`
	ActorTag  string    `gorm:"column:actor_tag;type:varchar(200)"     json:"actor_tag"`
	Action    string    `gorm:"column:action;type:varchar(80);index"   json:"action"`
	Target    string    `gorm:"column:target;type:varchar(300)"        json:"target"`
	Meta      string    `gorm:"column:meta;type:text"                  json:"meta,omitempty"`
	IP        string    `gorm:"column:ip;type:varchar(50)"             json:"ip,omitempty"`
	At        time.Time `gorm:"column:at;index"                        json:"at"`
}

func (AuditLog) TableName() string { return "audit_logs" }
