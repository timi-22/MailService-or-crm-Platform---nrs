package migrations

import (
	"context"
	"fmt"

	"email-service-app/infrastructure/config"
	pgconn "email-service-app/infrastructure/database/postgres/connection"
	"email-service-app/infrastructure/database/postgres/repositories"
	utils "email-service-app/infrastructure/helpers"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// Run is the on-boot schema entrypoint, called once from main.go. It opens Postgres,
// runs AutoMigrate over the model registry plus the hand-written indexes, applies the
// one-off office-scope backfill, ensures the config-driven gates (allowed offices +
// the external data-source registry), and (when SEED_DATA is set) seeds the super
// admin and the system templates. This is the single
// place schema DDL is applied — there is no separate migrator runtime; migration runs
// on boot and only on boot.
//
// Run is one-shot and self-contained (loads ./.env, builds its own logger, opens its
// own connection). It calls logger.Fatal on any hard failure, aborting startup before
// the worker/API boot against a half-built schema.
func Run() {
	_ = godotenv.Load()

	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	defer appLogger.Sync() //nolint:errcheck
	logger := appLogger.Logger

	config.Setup(logger)
	cfg := config.GetConfig()

	db, err := pgconn.Open(cfg)
	if err != nil {
		logger.Fatal("postgres connect failed", zap.Error(err))
	}

	// ── ONE-OFF pseudo-migration, runs BEFORE Auto (DELETE after one run per env) ──
	// Folds EXISTING recently_contacted rows onto the new GLOBAL (recipient_email,
	// recipient_tax_id) uniqueness BEFORE AutoMigrate builds that unique index from
	// the struct tags — a pre-existing cross-user duplicate on (email, TIN) would
	// otherwise fail the CREATE UNIQUE INDEX. Table-guarded, so a fresh database is a
	// no-op (AutoMigrate then creates the table + index cleanly). This is the only
	// pseudo-migration that must precede Auto; once every environment has run it,
	// delete RescopeRecentlyContactedGlobal and this call.
	if err := RescopeRecentlyContactedGlobal(db); err != nil {
		logger.Fatal("rescope recently_contacted global failed", zap.Error(err))
	}
	logger.Info("rescope recently_contacted global done")

	logger.Info("running migrations…")
	if err := Auto(db); err != nil {
		logger.Fatal("migration failed", zap.Error(err))
	}
	logger.Info("migrations done")

	// ── ONE-OFF pseudo-migration (DELETE after running once per env) ──────────
	// Lifts EXISTING databases onto the coverage-scope schema: stamps office_id
	// onto the pre-existing view rows (from each row's owning user) and seeds the
	// unified senders directory from the legacy smtp_credentials. Every statement
	// is guarded (office_id = 0 only; NOT-EXISTS for senders) so reruns are
	// no-ops. Once every environment has run this, delete BackfillOfficeScope and
	// this call — new writes stamp office_id themselves and the credential-create
	// path mirrors into senders, so it is not steady-state schema.
	if err := BackfillOfficeScope(db); err != nil {
		logger.Fatal("backfill office scope failed", zap.Error(err))
	}
	logger.Info("backfill office scope done")

	// ── ONE-OFF pseudo-migration (DELETE after running once per env) ──────────
	// Drops the contacts.tags / contacts.preferred_channel columns and the legacy
	// tags table from EXISTING databases — AutoMigrate never drops, so this is the
	// only place the removed CRM tag/channel artefacts get cleaned up. Every
	// statement is IF EXISTS so reruns are no-ops. Once every environment has run
	// this, delete DropContactTagsAndChannel and this call.
	if err := DropContactTagsAndChannel(db); err != nil {
		logger.Fatal("drop contact tags/channel failed", zap.Error(err))
	}
	logger.Info("drop contact tags/channel done")

	// ── ONE-OFF pseudo-migration (DELETE after running once per env) ──────────
	// Drops the segments table from EXISTING databases — the saved-audiences
	// (segments) feature has been removed and AutoMigrate never drops, so this is
	// the only place the orphaned table gets cleaned up. The statement is IF EXISTS
	// so reruns are no-ops. Once every environment has run this, delete DropSegments
	// and this call.
	if err := DropSegments(db); err != nil {
		logger.Fatal("drop segments failed", zap.Error(err))
	}
	logger.Info("drop segments done")

	// ── ONE-OFF pseudo-migration (DELETE after running once per env) ──────────
	// Drops the recipients table from EXISTING databases — the recipient
	// autocomplete (searchrecipients) feature has been removed and AutoMigrate
	// never drops, so this is the only place the orphaned table gets cleaned up.
	// The statement is IF EXISTS so reruns are no-ops. Once every environment has
	// run this, delete DropRecipients and this call.
	if err := DropRecipients(db); err != nil {
		logger.Fatal("drop recipients failed", zap.Error(err))
	}
	logger.Info("drop recipients done")

	// ── ONE-OFF pseudo-migration (DELETE after running once per env) ──────────
	// Lifts EXISTING databases onto the renamed template scope ("personal" →
	// "custom") and converges the seeded system templates onto the current customer-
	// service outreach set: prunes the removed transactional letters (Assessment
	// Notice / Payment Confirmation / Tax Clearance Certificate — now owned by the
	// notification-service), refreshes the survivors in place, and inserts the new
	// outreach letters. The scope rename always runs (idempotent); the content
	// convergence only fires when the DB was already seeded — a fresh DB is left to
	// Seed(). Once every environment has run this, delete RescopeAndRefreshTemplates
	// and this call.
	if err := RescopeAndRefreshTemplates(db); err != nil {
		logger.Fatal("rescope/refresh templates failed", zap.Error(err))
	}
	logger.Info("rescope/refresh templates done")

	// Ensure the configured office-id gate exists (idempotent upsert). This is
	// config-driven, not seed-gated: the allowed-office set must be present in
	// every environment regardless of SEED_DATA, since the auth middleware gates
	// access on it. The Gate is fail-open when empty, so a transient failure here
	// degrades to "allow all" rather than locking everyone out.
	allowed := repositories.NewAllowedOfficeRepo(db)
	if err := allowed.Ensure(context.Background(), cfg.Claims.AllowedOffices); err != nil {
		logger.Warn("ensure allowed offices failed", zap.Error(err))
	} else {
		logger.Info("allowed offices ensured", zap.Int("count", len(cfg.Claims.AllowedOffices)))
	}

	// Mirror the DATASOURCE_* env into report_data_sources (admin-visible registry
	// of the external firs_registration / firs_idm databases the taxpayer sync
	// reads). Config remains authoritative — this table is the persistent mirror,
	// Ensured the same idempotent way as the allowed-office gate above.
	dataSources := repositories.NewDataSourceRepo(db)
	if err := dataSources.Ensure(context.Background(), []repositories.DataSourceSpec{
		{Key: pgconn.DataSourceRegistration, DBName: cfg.DataSource.RegistrationDB, Label: "Taxpayer registration records"},
		{Key: pgconn.DataSourceIDM, DBName: cfg.DataSource.IDMDB, Label: "Office & state authoritative names (IDM)"},
	}); err != nil {
		logger.Warn("ensure data sources failed", zap.Error(err))
	} else {
		logger.Info("data sources ensured")
	}

	// Seeding is gated on SEED_DATA so it can be enabled per environment (the
	// seed itself also no-ops once the users table is populated, so reruns are
	// safe regardless).
	if cfg.App.SeedData {
		if err := Seed(db); err != nil {
			logger.Fatal("seed failed", zap.Error(err))
		}
		logger.Info("seed done")
	}
}
