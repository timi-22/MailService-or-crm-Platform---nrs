package repositories

import (
	"context"

	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DataSourceSpec is the config-shaped input to DataSourceRepo.Ensure: one external
// database the taxpayer sync reads from. Built from config.DataSource at boot.
type DataSourceSpec struct {
	Key    string
	DBName string
	Label  string
}

// DataSourceRepo is the GORM-backed adapter for report_data_sources — the
// persistent, admin-visible mirror of the DATASOURCE_* env. The boot path Ensures
// the configured set exists (idempotent upsert); List reads it back for an admin
// view. The sync worker itself opens its handles from config (the authoritative
// source), so this table is a registry/audit surface, not the dial path.
type DataSourceRepo struct {
	db *gorm.DB
}

// NewDataSourceRepo adopts a live gorm handle.
func NewDataSourceRepo(db *gorm.DB) *DataSourceRepo {
	return &DataSourceRepo{db: db}
}

// Ensure upserts the configured data sources by key (idempotent): a fresh key is
// inserted (enabled), an existing one has its db_name/label refreshed. The enabled
// flag is intentionally NOT overwritten on conflict, so an admin who disabled a
// source keeps it disabled across reboots. Safe to run on every boot.
func (r *DataSourceRepo) Ensure(ctx context.Context, specs []DataSourceSpec) error {
	rows := make([]pmodels.ConfigDataSource, 0, len(specs))
	for _, s := range specs {
		if s.Key == "" || s.DBName == "" {
			continue
		}
		rows = append(rows, pmodels.ConfigDataSource{Key: s.Key, DBName: s.DBName, Label: s.Label, Enabled: true})
	}
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "key"}},
			DoUpdates: clause.AssignmentColumns([]string{"db_name", "label", "updated_at"}),
		}).
		Create(&rows).Error
}
