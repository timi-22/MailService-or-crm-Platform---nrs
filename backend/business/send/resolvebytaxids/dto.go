package resolvebytaxids

import "email-service-app/business/_cores/models"

// Input is the by-tax-IDs resolve request: the pasted / uploaded tax IDs plus the
// caller's coverage. Reachable is the caller's office set (from the token); IsNational
// short-circuits the coverage prune (a national officer reaches every office, so no
// taxpayer is ever carved out as "outside your coverage"). The handler fills Reachable
// / IsNational from the claims so the use-case stays HTTP-free.
type Input struct {
	TaxIDs     []string
	Reachable  []int
	IsNational bool
}

// ExemptedTaxID is one requested tax ID that did NOT make the recipient list, with a
// machine reason (not_found / out_of_coverage) so the FE can group the message ("3 not
// found, 2 outside your coverage") and echo the offending IDs back to the user.
type ExemptedTaxID struct {
	TaxID  string `json:"taxid"`
	Reason string `json:"reason"`
}

// Output is the resolved audience: the included taxpayers (coverage-pruned, name-
// ordered), the exempted IDs with reasons, the count requested (post-dedupe), and a
// human message summarising the split. Requested lets the FE show "N of M resolved".
type Output struct {
	Taxpayers []models.Taxpayer
	Exempted  []ExemptedTaxID
	Requested int
	Message   string
}
