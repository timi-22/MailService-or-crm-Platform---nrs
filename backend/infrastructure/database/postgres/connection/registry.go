package postgres

import (
	"fmt"
	"time"

	"email-service-app/infrastructure/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Logical keys for the external data sources (mirrors the report_data_sources
// registry rows and the DATASOURCE_* env). The taxpayer sync reads taxpayer
// records from the registration DB and the authoritative office/state names from
// the IDM DB.
const (
	DataSourceRegistration = "registration"
	DataSourceIDM          = "idm"
)

// External read-source pool — deliberately tiny. These databases are hit by the
// periodic sync jobs (every 2h / nightly), not the request hot path, so a couple
// of connections is plenty and keeps the footprint on the shared server low.
const (
	namedMaxOpenConns    = 5
	namedMaxIdleConns    = 2
	namedConnMaxLifetime = 30 * time.Minute
	namedConnMaxIdleTime = 10 * time.Minute
)

// OpenNamed opens a *gorm.DB to a database on the SAME Postgres server as the main
// DB, reusing every connection parameter except the database name (debt-mgt's
// report_data_sources convention: swap only the DBName, reuse the main
// credentials — no separate DSN, no encryption). It pings to fail fast on an
// unreachable / non-existent database.
func OpenNamed(cfg *config.Configuration, dbName string) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, dbName,
		cfg.Database.SSLMode, cfg.Database.TimeZone,
	)

	logLevel := logger.Silent
	if cfg.App.Mode == "development" {
		logLevel = logger.Warn
	}

	// PrepareStmt off here: these handles are used by short, periodic batch reads,
	// not a long-lived hot path, so statement caching buys little and keeps us safe
	// behind a transaction-pooling proxy if one is ever placed in front.
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:      logger.Default.LogMode(logLevel),
		PrepareStmt: false,
	})
	if err != nil {
		return nil, fmt.Errorf("connect to %q: %w", dbName, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("access sql.DB for %q: %w", dbName, err)
	}
	sqlDB.SetMaxOpenConns(namedMaxOpenConns)
	sqlDB.SetMaxIdleConns(namedMaxIdleConns)
	sqlDB.SetConnMaxLifetime(namedConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(namedConnMaxIdleTime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping %q: %w", dbName, err)
	}
	return db, nil
}

// Registry holds one opened handle per external data source, keyed by its logical
// name. Built once at worker boot from config.DataSource.
type Registry struct {
	handles map[string]*gorm.DB
}

// OpenRegistry opens a handle for each configured external data source on the main
// Postgres server. It is best-effort: a source that fails to open (e.g. the DB
// does not exist in this environment) is skipped and reported in errs rather than
// failing the whole worker — the sync job simply no-ops for a missing source. The
// returned Registry is always non-nil.
func OpenRegistry(cfg *config.Configuration) (reg *Registry, errs map[string]error) {
	reg = &Registry{handles: make(map[string]*gorm.DB)}
	errs = make(map[string]error)

	specs := map[string]string{
		DataSourceRegistration: cfg.DataSource.RegistrationDB,
		DataSourceIDM:          cfg.DataSource.IDMDB,
	}
	for key, dbName := range specs {
		if dbName == "" {
			continue
		}
		h, err := OpenNamed(cfg, dbName)
		if err != nil {
			errs[key] = err
			continue
		}
		reg.handles[key] = h
	}
	return reg, errs
}

// Get returns the handle for a logical key (false if that source did not open).
func (r *Registry) Get(key string) (*gorm.DB, bool) {
	if r == nil {
		return nil, false
	}
	h, ok := r.handles[key]
	return h, ok
}

// Registration / IDM are typed conveniences over Get for the two known sources.
func (r *Registry) Registration() (*gorm.DB, bool) { return r.Get(DataSourceRegistration) }
func (r *Registry) IDM() (*gorm.DB, bool)          { return r.Get(DataSourceIDM) }

// Close closes every opened handle (best-effort), for graceful worker shutdown.
func (r *Registry) Close() {
	if r == nil {
		return
	}
	for _, h := range r.handles {
		if sqlDB, err := h.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
}
