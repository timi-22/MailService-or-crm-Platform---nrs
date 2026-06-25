package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// DropSegments is a ONE-OFF, idempotent schema cleanup for the CRM
// simplification: the saved-audiences (segments) feature has been removed, so the
// segments table is no longer part of the steady-state schema. AutoMigrate only
// ADDS tables, so existing databases keep the orphaned table unless we drop it here.
//
// Pseudo-migration convention (see MEMORY): run it once per environment on boot,
// then DELETE this file and its call in migrations.Run(). The statement uses
// IF EXISTS, so reruns are no-ops — but it is not steady-state schema.
func DropSegments(db *gorm.DB) error {
	stmts := []string{
		`DROP TABLE IF EXISTS segments`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("drop segments: %w\nSQL: %s", err, s)
		}
	}
	return nil
}
