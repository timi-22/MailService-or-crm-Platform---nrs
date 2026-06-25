package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// TaxpayerQuery is the audience-builder filter: the positive selectors ("all
// taxpayers in these offices / these states", an exact TIN, a free-text name search)
// minus the "except" exclusions (offices / states / specific tax IDs). A zero / empty
// field means "no constraint". Limit / Offset page the result — the preview pulls a
// small page, a send pulls the whole audience.
type TaxpayerQuery struct {
	OfficeIDs       []int    // office_id IN (...)       — "all taxpayers in these offices"
	StateIDs        []int    // state_id IN (...)        — "all taxpayers in these states"
	TIN             string   // exact (case-insensitive) TIN
	Search          string   // ILIKE substring over name / email / TIN
	ExceptOfficeIDs []int    // office_id NOT IN (...)   — "…except these offices"
	ExceptStateIDs  []int    // state_id NOT IN (...)    — "…except these states"
	ExceptTaxIDs    []string // taxpayer_id NOT IN (...) — "…except these tax IDs"
	Limit           int
	Offset          int
}

// TaxpayerAudienceRepo is the read port behind the recipient audience-builder: the
// filtered taxpayer search (a page plus the full match total), the by-tax-ID lookup
// (the paste/upload flow), and the office / state filter options. Satisfied by the
// local taxpayer-cache adapter, so resolving a recipient filter never crosses to the
// external firs_* sources.
type TaxpayerAudienceRepo interface {
	// Search returns a filtered, name-ordered page of taxpayers and the total
	// matching the filter (so the caller can offer "add all N" beyond the page).
	Search(ctx context.Context, q TaxpayerQuery) ([]models.Taxpayer, int64, error)

	// ByTaxIDs returns the cached taxpayers whose taxpayer_id is in the given set
	// (name-ordered), WITHOUT coverage filtering — the by-tax-IDs resolve use-case
	// partitions the result against the caller's reachable offices itself, so it can
	// report which requested IDs were not found vs. outside coverage.
	ByTaxIDs(ctx context.Context, taxids []string) ([]models.Taxpayer, error)

	// ListOffices / ListStates return the filter-dropdown options, name-ordered.
	ListOffices(ctx context.Context) ([]models.TaxpayerOffice, error)
	ListStates(ctx context.Context) ([]models.TaxpayerState, error)
}
