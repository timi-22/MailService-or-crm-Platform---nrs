package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// RescopeRecentlyContactedGlobal is a ONE-OFF, idempotent schema cleanup that lifts
// EXISTING databases onto the GLOBAL (recipient_email, recipient_tax_id) uniqueness
// for recently_contacted. The aggregate used to be keyed per (user_id, …); it is now
// keyed only by recipient + TIN, because the list view is office-scoped (not
// per-user), so two officers contacting the same recipient must fold into a single
// row whose sent_count is the combined tally.
//
// Unlike the other pseudo-migrations this runs BEFORE Auto(db): AutoMigrate builds
// the new uniqueIndex (uniq_recently_contacted_email_tin) straight from the struct
// tags, and a pre-existing cross-user duplicate on (email, TIN) would fail that
// CREATE UNIQUE INDEX. So the rows must be folded down to one-per-(email,TIN) first.
// It is fully guarded: a fresh database (no recently_contacted table yet) is a no-op,
// and AutoMigrate then creates the table + unique index cleanly. Steady-state lives
// in the struct tags, so once every environment has run this, delete this file and
// its call in migrations.Run() — fresh databases need nothing further.
//
// Every statement is idempotent (ADD/DROP … IF [NOT] EXISTS, and the dedup collapses
// to a no-op once each (email, TIN) group is a single row), so reruns are safe.
func RescopeRecentlyContactedGlobal(db *gorm.DB) error {
	// Fresh database: AutoMigrate will create the table and its unique index with no
	// rows to dedup — nothing to lift.
	var exists bool
	if err := db.Raw(`SELECT to_regclass('public.recently_contacted') IS NOT NULL`).Scan(&exists).Error; err != nil {
		return fmt.Errorf("rescope recently_contacted: probe table: %w", err)
	}
	if !exists {
		return nil
	}

	stmts := []string{
		// Ensure the key column exists and is non-null '' so the (email, TIN) grouping
		// and the ON CONFLICT are well-defined. ADD … IF NOT EXISTS covers databases
		// predating the TIN column; the UPDATE normalises any legacy NULLs.
		`ALTER TABLE recently_contacted ADD COLUMN IF NOT EXISTS recipient_tax_id varchar(50) DEFAULT ''`,
		`UPDATE recently_contacted SET recipient_tax_id = '' WHERE recipient_tax_id IS NULL`,

		// Fold cross-user duplicates: give each (email, TIN) group's combined sent_count
		// to its most-recent row (the survivor), then delete the rest. The SUM window is
		// computed over all rows BEFORE any deletion, so the survivor inherits the full
		// tally. Each (user_id, recipient_email) held one row under the old key, so a
		// group's size is the number of users who contacted that (email, TIN) — folding
		// them is exactly the intended global aggregation. The survivor keeps its own
		// user_id/office_id, which is the "last contacted by / from".
		`WITH grp AS (
		    SELECT id,
		           ROW_NUMBER() OVER (PARTITION BY recipient_email, recipient_tax_id
		                              ORDER BY last_contacted_at DESC, id DESC) AS rn,
		           SUM(sent_count) OVER (PARTITION BY recipient_email, recipient_tax_id) AS total_sent
		      FROM recently_contacted
		 )
		 UPDATE recently_contacted rc
		    SET sent_count = grp.total_sent
		   FROM grp
		  WHERE rc.id = grp.id AND grp.rn = 1`,
		`DELETE FROM recently_contacted rc
		 USING (
		    SELECT id,
		           ROW_NUMBER() OVER (PARTITION BY recipient_email, recipient_tax_id
		                              ORDER BY last_contacted_at DESC, id DESC) AS rn
		      FROM recently_contacted
		 ) d
		 WHERE rc.id = d.id AND d.rn > 1`,

		// Rows are now one-per-(email, TIN): assert the column shape the struct tag
		// omits (it omits NOT NULL so a pre-backfill boot can't fail on legacy NULLs).
		`ALTER TABLE recently_contacted ALTER COLUMN recipient_tax_id SET DEFAULT ''`,
		`ALTER TABLE recently_contacted ALTER COLUMN recipient_tax_id SET NOT NULL`,

		// Drop every superseded index: the original 2-column unique key, the prior
		// 3-column (user, email, TIN) unique key, the standalone TIN index, and the
		// now-dead (user_id, last_contacted_at) list index (the list is office-scoped).
		// AutoMigrate then builds the new (email, TIN) unique index from the tags.
		`DROP INDEX IF EXISTS uniq_recently_contacted_user_email`,
		`DROP INDEX IF EXISTS uniq_recently_contacted_user_email_tin`,
		`DROP INDEX IF EXISTS idx_recently_contacted_recipient_tax_id`,
		`DROP INDEX IF EXISTS idx_recently_contacted_user_last`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("rescope recently_contacted: %w\nSQL: %s", err, s)
		}
	}
	return nil
}
