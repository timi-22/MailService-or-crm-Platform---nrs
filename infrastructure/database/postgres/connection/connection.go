// Package postgres owns the raw *gorm.DB connection to PostgreSQL. It is the
// only place that dials the database; every other package receives the opened
// handle (usually wrapped by the sibling wrapper package).
package postgres

import (
	"fmt"
	"strings"
	"time"

	"email-service-app/infrastructure/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Pool-tuning defaults — the "performant db" recipe, mirroring the org-standard
// go-storage-config values. Used when the corresponding config value is unset.
const (
	defaultMaxOpenConns    = 30
	defaultMaxIdleConns    = 15
	defaultConnMaxLifetime = 40 * time.Minute
	defaultConnMaxIdleTime = 20 * time.Minute
)

// Open connects to PostgreSQL using the supplied configuration. It applies the
// "performant db" recipe: prepared-statement caching plus a fully-tuned
// connection pool, then pings to fail fast on an unreachable database.
func Open(cfg *config.Configuration) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName,
		cfg.Database.SSLMode, cfg.Database.TimeZone,
	)

	// GORM verbosity is config-driven (PG_LOG_LEVEL: silent|error|warn|info) so log
	// volume can be tuned without a rebuild. When unset, development defaults to
	// "warn" (slow-query + error lines, but NOT every statement) and other modes to
	// "silent". Set PG_LOG_LEVEL=info to restore full per-statement SQL logging.
	logLevel := resolveGormLogLevel(cfg.Database.LogLevel, cfg.App.Mode)

	// PrepareStmt makes GORM cache a prepared statement per connection and reuse
	// it across calls — the main "performant db" win (fewer parse/plan round-trips
	// to Postgres).
	// CAVEAT: if a transaction-pooling proxy (e.g. pgbouncer in "transaction"
	// mode) is ever placed in front of Postgres, set PrepareStmt to false —
	// server-side prepared statements do not survive connection multiplexing.
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:      logger.Default.LogMode(logLevel),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to access underlying sql.DB: %w", err)
	}

	// Connection-pool tuning (config-driven; falls back to the org-standard recipe).
	maxOpen := cfg.Database.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = defaultMaxOpenConns
	}
	maxIdle := cfg.Database.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = defaultMaxIdleConns
	}
	maxLifetime := cfg.Database.ConnMaxLifetime
	if maxLifetime <= 0 {
		maxLifetime = defaultConnMaxLifetime
	}
	maxIdleTime := cfg.Database.ConnMaxIdleTime
	if maxIdleTime <= 0 {
		maxIdleTime = defaultConnMaxIdleTime
	}
	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(maxLifetime)
	sqlDB.SetConnMaxIdleTime(maxIdleTime)

	// Fail fast if the database is unreachable.
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("postgres ping failed: %w", err)
	}

	return db, nil
}

// resolveGormLogLevel maps PG_LOG_LEVEL (silent|error|warn|info) onto a gorm logger
// level. An empty or unrecognised value falls back to the mode default: development
// → Warn (slow queries + errors, no per-statement spam), every other mode → Silent.
func resolveGormLogLevel(level, mode string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn", "warning":
		return logger.Warn
	case "info":
		return logger.Info
	}
	if mode == "development" {
		return logger.Warn
	}
	return logger.Silent
}
