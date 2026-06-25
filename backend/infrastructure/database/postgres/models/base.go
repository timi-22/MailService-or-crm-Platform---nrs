// Package models holds the gorm-tagged persistence twins of the domain models.
// These structs know about table names, column types and the UUID hook; the
// pure domain models in business/_cores/models stay free of all of that.
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel is embedded by every table.
type BaseModel struct {
	ID        string    `gorm:"column:id;type:varchar(36);primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"      json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"      json:"updated_at"`
}

func (b *BaseModel) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return nil
}
