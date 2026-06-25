package contracts

import (
	"context"

	"email-service-app/business/_cores/models"
)

// TaxpayerQuery is the audience-builder filter: any combination of an office
// multi-select, a single state, an exact TIN, and a free-text name/email/TIN search.
// A zero / empty field means "any". Limit / Offset page the result — the preview
// pulls a small page, a send pulls the whole audience.
type TaxpayerQuery struct {
	OfficeIDs []int  // office_id IN (...)   — "all taxpayers in these offices"
	StateID   int    // state_id = ?         — 0 means any
	TIN       string // exact (case-insensitive) TIN
	Search    string // ILIKE substring over name / email / TIN
	Limit     int
	Offset    int
}

// TaxpayerAudienceRepo is the read port behind the recipient audience-builder: the
// filtered taxpayer search (a page plus the full match total) and the office / state
// filter options. Satisfied by the local taxpayer-cache adapter, so resolving a
// recipient filter never crosses to the external firs_* sources.
type TaxpayerAudienceRepo interface {
	// Search returns a filtered, name-ordered page of taxpayers and the total
	// matching the filter (so the caller can offer "add all N" beyond the page).
	Search(ctx context.Context, q TaxpayerQuery) ([]models.Taxpayer, int64, error)

	// ListOffices / ListStates return the filter-dropdown options, name-ordered.
	ListOffices(ctx context.Context) ([]models.TaxpayerOffice, error)
	ListStates(ctx context.Context) ([]models.TaxpayerState, error)
}
