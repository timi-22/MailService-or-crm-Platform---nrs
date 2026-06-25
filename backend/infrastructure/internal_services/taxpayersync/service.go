// Package taxpayersync owns the LOCAL taxpayer-cache refresh. It reads the
// authoritative office/state names from firs_idm and the taxpayer roll from
// firs_registration (via the connection.Registry handles) and upserts them into the
// main DB's cached_offices / cached_states / taxpayer_details tables. Two entry
// points map to the two worker schedules:
//
//   - SyncOfficeNames  — nightly  (IDM_NAMES_CRON):   firs_idm → cached_{offices,states}
//   - SyncTaxpayers     — every 2h (TAXPAYER_SYNC_CRON): firs_registration → taxpayer_details
//
// The taxpayer sync denormalises office_name / state_name / tc_name (the tax
// controller) from the freshly-cached name tables (an in-memory map join, never a
// cross-DB query) so the recipient audience-builder reads names without ever touching
// firs_idm. Both entry points are best-effort and idempotent: a source that did not
// open is logged and skipped, not fatal — the worker keeps running.
package taxpayersync

import (
	"context"
	"fmt"
	"time"

	pgconn "email-service-app/infrastructure/database/postgres/connection"
	"email-service-app/infrastructure/database/postgres/repositories"

	"go.uber.org/zap"
)

// Service wires the external read sources (resolved from the registry per run) to the
// local cache repo. Built once at worker boot.
type Service struct {
	registry *pgconn.Registry
	cache    *repositories.TaxpayerRepo
	logger   *zap.Logger
}

// New builds the sync service over an opened registry and the local cache repo.
func New(registry *pgconn.Registry, cache *repositories.TaxpayerRepo, logger *zap.Logger) *Service {
	return &Service{registry: registry, cache: cache, logger: logger}
}

// SyncOfficeNames refreshes cached_offices + cached_states from firs_idm. States are
// upserted before offices so an office's state_id always resolves to a known state.
// No-op (with a warning) when the IDM source did not open in this environment.
func (s *Service) SyncOfficeNames(ctx context.Context) error {
	idmDB, ok := s.registry.IDM()
	if !ok {
		s.logger.Warn("idm source not available — skipping office/state name sync")
		return nil
	}
	src := repositories.NewIDMSource(idmDB)
	now := time.Now().UTC()

	states, err := src.States(ctx)
	if err != nil {
		return fmt.Errorf("read idm states: %w", err)
	}
	for i := range states {
		states[i].SyncedAt = now
	}
	nStates, err := s.cache.UpsertStates(ctx, states)
	if err != nil {
		return fmt.Errorf("upsert states: %w", err)
	}

	offices, err := src.Offices(ctx)
	if err != nil {
		return fmt.Errorf("read idm offices: %w", err)
	}
	for i := range offices {
		offices[i].SyncedAt = now
	}
	nOffices, err := s.cache.UpsertOffices(ctx, offices)
	if err != nil {
		return fmt.Errorf("upsert offices: %w", err)
	}

	s.logger.Info("idm name sync complete",
		zap.Int("states", nStates), zap.Int("offices", nOffices))
	return nil
}

// SyncTaxpayers refreshes taxpayer_details from firs_registration, denormalising the
// office_name / state_name from the local cache maps (an in-memory join, no cross-DB
// lookup). A taxpayer row carrying only an office inherits that office's state. No-op
// (with a warning) when the registration source did not open.
func (s *Service) SyncTaxpayers(ctx context.Context) error {
	regDB, ok := s.registry.Registration()
	if !ok {
		s.logger.Warn("registration source not available — skipping taxpayer sync")
		return nil
	}
	src := repositories.NewRegistrationSource(regDB)

	// Local name maps for the denormalised join (read once from the small caches).
	officeNames, officeStates, officeControllers, err := s.cache.OfficeMaps(ctx)
	if err != nil {
		return fmt.Errorf("load office maps: %w", err)
	}
	stateNames, err := s.cache.StateNames(ctx)
	if err != nil {
		return fmt.Errorf("load state names: %w", err)
	}

	rows, err := src.Taxpayers(ctx)
	if err != nil {
		return fmt.Errorf("read registration taxpayers: %w", err)
	}

	now := time.Now().UTC()
	for i := range rows {
		// Backfill the state from the office's state — the registration record carries
		// only the office ("taxOffice"); state is an attribute of the office in IDM.
		if rows[i].StateID == 0 {
			if sid, ok := officeStates[rows[i].OfficeID]; ok {
				rows[i].StateID = sid
			}
		}
		rows[i].OfficeName = officeNames[rows[i].OfficeID]
		rows[i].TCName = officeControllers[rows[i].OfficeID]
		rows[i].StateName = stateNames[rows[i].StateID]
		rows[i].SyncedAt = now
	}

	n, err := s.cache.UpsertTaxpayers(ctx, rows)
	if err != nil {
		return fmt.Errorf("upsert taxpayers: %w", err)
	}
	s.logger.Info("taxpayer sync complete",
		zap.Int("read", len(rows)), zap.Int("upserted", n))
	return nil
}
