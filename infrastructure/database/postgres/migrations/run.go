package migrations

import (
	"fmt"

	"email-service-app/infrastructure/config"
	pgconn "email-service-app/infrastructure/database/postgres/connection"
	utils "email-service-app/infrastructure/helpers"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// Run is the on-boot schema entrypoint, called once from main.go. It opens Postgres,
// drops the tables/columns for the removed features (Cleanup), runs AutoMigrate over
// the model registry plus the hand-written indexes (Auto), and (when SEED_DATA is set)
// seeds the user roster. This is the single place schema DDL is applied — there is no
// separate migrator runtime; migration runs on boot and only on boot.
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

	logger.Info("running migrations…")
	if err := Auto(db); err != nil {
		logger.Fatal("migration failed", zap.Error(err))
	}
	logger.Info("migrations done")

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
