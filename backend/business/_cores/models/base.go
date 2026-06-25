// Package models holds the business DOMAIN entities — plain Go structs that
// express business truths with NO persistence concerns. They carry json tags
// (the API/frontend contract binds to these keys) but deliberately NO gorm tags
// and NO TableName methods: business code must never learn that Postgres/GORM
// exists. The gorm-TAGGED persistence twins live in
// infrastructure/database/postgres/models, and the mappers in
// infrastructure/database/postgres/mappers convert between the two halves.
//
// Everything here imports only the stdlib.
package models

import "time"

// BaseModel is embedded by every entity that has a surrogate key plus
// created/updated timestamps. The persistence twin tags ID as the primary key
// (a 36-char UUID) and lets GORM auto-manage the timestamps; this domain form
// is pure data.
type BaseModel struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
