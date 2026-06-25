package migrations

import (
	"errors"
	"fmt"
	"time"

	"email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// RescopeAndRefreshTemplates is a ONE-OFF, idempotent pseudo-migration that lifts
// EXISTING databases onto the renamed template scope and the refreshed system-template
// content:
//
//  1. Renames the stored scope value "personal" → "custom" on every template (the
//     product dropped the "personal" label for "custom"). Always runs; once no row
//     carries "personal" it touches zero rows, so reruns are no-ops.
//  2. When the database was previously seeded (at least one scope="system" template
//     exists), CONVERGES the system set onto systemTemplates() — the current customer-
//     service outreach set: it first PRUNES any scope='system' row whose name is no
//     longer in the desired set (the removed Assessment Notice / Payment Confirmation /
//     Tax Clearance Certificate letters, now owned by the notification-service), then
//     rewrites the surviving letters IN PLACE (preserving their ids + created_at) and
//     inserts the newly-added ones (CIT Filing Reminder, Tax Law Update, New System
//     Announcement, Season's Greetings). Everything is scoped to (name, scope='system'),
//     so a user's custom template that happens to share a name is never touched. A
//     fresh/unseeded database has no system rows, so this step is skipped and Seed()
//     (which runs later in Run) plants the full set.
//
// Pseudo-migration convention (see MEMORY): run once per environment on boot, then
// DELETE this file and its call in migrations.Run(). It is NOT steady-state schema —
// new writes already use "custom", and Seed owns the system set on fresh databases.
func RescopeAndRefreshTemplates(db *gorm.DB) error {
	// 1) Rename the scope value on existing rows. Idempotent.
	if err := db.Exec(`UPDATE email_templates SET scope = 'custom' WHERE scope = 'personal'`).Error; err != nil {
		return fmt.Errorf("rescope templates personal→custom: %w", err)
	}

	// 2) Only refresh system content on an already-seeded database; a fresh DB has no
	// system rows and is left to Seed().
	var sysCount int64
	if err := db.Model(&models.EmailTemplate{}).Where("scope = 'system'").Count(&sysCount).Error; err != nil {
		return fmt.Errorf("count system templates: %w", err)
	}
	if sysCount == 0 {
		return nil
	}

	desired := systemTemplates(time.Now())

	// Prune any scope='system' template that is NO LONGER in the desired set — the
	// Assessment Notice / Payment Confirmation / Tax Clearance Certificate letters
	// were removed (the notification-service owns those transactional notices). Scoped
	// to scope='system' so a user's "custom" template is never touched, even if it
	// shares a name. The model has no DeletedAt, so this is a hard delete.
	keep := make([]string, len(desired))
	for i := range desired {
		keep[i] = desired[i].Name
	}
	if err := db.Where("scope = 'system' AND name NOT IN ?", keep).
		Delete(&models.EmailTemplate{}).Error; err != nil {
		return fmt.Errorf("prune removed system templates: %w", err)
	}

	for _, bt := range desired {
		var existing models.EmailTemplate
		err := db.Where("name = ? AND scope = 'system'", bt.Name).First(&existing).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			// A system template that did not exist before (the new outreach letters):
			// insert it as built, with its own id + created_at offset.
			if err := db.Create(&bt).Error; err != nil {
				return fmt.Errorf("insert system template %q: %w", bt.Name, err)
			}
		case err != nil:
			return fmt.Errorf("load system template %q: %w", bt.Name, err)
		default:
			// Refresh the mutable content in place, preserving the row's id and
			// created_at so links/caches keyed on the id stay valid.
			existing.Subject = bt.Subject
			existing.Body = bt.Body
			existing.Channel = bt.Channel
			existing.CreatedBy = bt.CreatedBy
			existing.RCSBody = bt.RCSBody
			existing.Tags = bt.Tags
			if err := db.Save(&existing).Error; err != nil {
				return fmt.Errorf("refresh system template %q: %w", bt.Name, err)
			}
		}
	}

	return nil
}
