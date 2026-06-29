package list

import (
	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// Input is the list-tab request boundary: the whitelisted filter/search/sort/page
// selection. The HTTP transport fills Filter from the query string.
type Input struct {
	Filter contracts.Filter
}

// Output is one page of unified logs plus the total matching row count (for the
// pagination envelope).
type Output struct {
	Logs  []contracts.UnifiedLog
	Total int64
}
