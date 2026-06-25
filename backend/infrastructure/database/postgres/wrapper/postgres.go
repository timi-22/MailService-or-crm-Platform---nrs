// Package postgres provides a thin wrapper over *gorm.DB. Repositories depend on
// *DB rather than the raw handle so we have one seam to add cross-cutting
// behaviour (tracing, metrics, helpers) without touching call sites.
package postgres

import "gorm.io/gorm"

// DB embeds *gorm.DB, promoting all of its methods.
type DB struct {
	*gorm.DB
}

// Wrap adopts an already-opened *gorm.DB.
func Wrap(g *gorm.DB) *DB {
	return &DB{DB: g}
}
