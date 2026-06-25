package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// DropRecipients is a ONE-OFF, idempotent schema cleanup for the send
// consolidation: the recipient-autocomplete feature (the searchrecipients
// use-case and its backing recipients table of mock taxpayer rows) has been
// removed — dispatch now resolves its audience straight from the taxpayer cache
// (taxpayer_details), so the recipients table is no longer part of the
// steady-state schema. AutoMigrate only ADDS tables, so existing databases keep
// the orphaned table unless we drop it here.
//
// Pseudo-migration convention (see MEMORY): run it once per environment on boot,
// then DELETE this file and its call in migrations.Run(). The statement uses
// IF EXISTS, so reruns are no-ops — but it is not steady-state schema.
func DropRecipients(db *gorm.DB) error {
	stmts := []string{
		`DROP TABLE IF EXISTS recipients`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("drop recipients: %w\nSQL: %s", err, s)
		}
	}
	return nil
}
