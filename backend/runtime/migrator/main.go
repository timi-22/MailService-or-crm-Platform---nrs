// Command migrator is the one-shot schema runtime: it opens Postgres, runs
// AutoMigrate over the model registry plus the hand-written indexes, and (when
// SEED_DATA is set) seeds the super admin, the three system templates, and the
// seed recipients. It is a THIRD composition root alongside runtime/api and
// runtime/worker — the single place schema DDL is applied, mirroring the
// report-service / socialmediabucket migrator binary. Run it before booting the
// api/worker (e.g. `make migrate` / `make seed`).
package main

import (
	"context"
	"fmt"

	"email-service-app/infrastructure/config"
	pgconn "email-service-app/infrastructure/database/postgres/connection"
	"email-service-app/infrastructure/database/postgres/migrations"
	"email-service-app/infrastructure/database/postgres/repositories"
	utils "email-service-app/infrastructure/helpers"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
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

	logger.Info("running migrations…")
	if err := migrations.Auto(db); err != nil {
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
	if err := migrations.BackfillOfficeScope(db); err != nil {
		logger.Fatal("backfill office scope failed", zap.Error(err))
	}
	logger.Info("backfill office scope done")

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
		if err := migrations.Seed(db); err != nil {
			logger.Fatal("seed failed", zap.Error(err))
		}
		logger.Info("seed done")
	}
}
