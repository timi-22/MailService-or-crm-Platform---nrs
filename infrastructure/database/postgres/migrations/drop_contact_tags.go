package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// DropContactTagsAndChannel is a ONE-OFF, idempotent schema cleanup for the CRM
// simplification: contacts no longer carry tags or a preferred channel, and the
// standalone tag catalogue is gone entirely. AutoMigrate only ADDS columns/tables,
// so existing databases keep the dropped artefacts unless we remove them here.
//
// Pseudo-migration convention (see MEMORY): run it once per environment on boot,
// then DELETE this file and its call in migrations.Run(). Every statement uses
// IF EXISTS, so reruns are no-ops — but it is not steady-state schema.
func DropContactTagsAndChannel(db *gorm.DB) error {
	stmts := []string{
		`ALTER TABLE contacts DROP COLUMN IF EXISTS tags`,
		`ALTER TABLE contacts DROP COLUMN IF EXISTS preferred_channel`,
		`DROP INDEX IF EXISTS idx_contacts_tags_gin`,
		`DROP INDEX IF EXISTS idx_tags_owner_name`,
		`DROP TABLE IF EXISTS tags`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("drop contact tags/channel: %w\nSQL: %s", err, s)
		}
	}
	return nil
}
