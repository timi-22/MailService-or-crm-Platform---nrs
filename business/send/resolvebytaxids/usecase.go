// Package resolvebytaxids is the paste/upload resolve use-case behind
// POST /api/v1/send-email/taxpayers/by-taxids. The FE parses a CSV/TXT (≤1000 IDs)
// and posts the raw tax IDs; this turns them into the matching taxpayers, then PRUNES
// them against the caller's coverage so a non-national officer can only send to
// taxpayers in their reachable offices. Every requested ID that did not make the list
// comes back in Exempted with a reason (not_found vs out_of_coverage) plus a one-line
// Message — so the UI can tell the user exactly which IDs were dropped and why.
//
// The repo lookup (ByTaxIDs) is deliberately coverage-BLIND: it returns whatever
// matches, and this use-case does the partition itself, so "I don't have that tax ID"
// is distinguishable from "that tax ID is outside your offices".
package resolvebytaxids

import (
	"context"
	"fmt"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

// Exemption reasons (the ExemptedTaxID.Reason values).
const (
	ReasonNotFound      = "not_found"       // no cached taxpayer carries this tax ID
	ReasonOutOfCoverage = "out_of_coverage" // found, but its office is outside the caller's reach
)

type UseCase struct {
	Taxpayers contracts.TaxpayerAudienceRepo
}

// Execute dedupes the requested tax IDs, looks them up in the local cache, then
// partitions the result into the included recipients (national, or office ∈ reachable)
// and the exempted IDs (not found, or out of coverage). The included list preserves the
// repo's name ordering; the exempted list preserves the caller's request order so the
// echoed-back IDs read in the order they were pasted.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	requested := dedupeTaxIDs(in.TaxIDs)
	if len(requested) == 0 {
		return Output{
			Taxpayers: []models.Taxpayer{},
			Exempted:  []ExemptedTaxID{},
			Requested: 0,
			Message:   "No tax IDs supplied.",
		}, nil
	}

	found, err := uc.Taxpayers.ByTaxIDs(ctx, requested)
	if err != nil {
		return Output{}, err
	}

	// Index the matches by tax ID for an O(1) "found?" test during the partition.
	byID := make(map[string]models.Taxpayer, len(found))
	for _, t := range found {
		byID[t.TaxpayerID] = t
	}

	// Coverage set — only consulted for a non-national caller.
	reach := make(map[int]struct{}, len(in.Reachable))
	for _, id := range in.Reachable {
		reach[id] = struct{}{}
	}

	included := make([]models.Taxpayer, 0, len(requested))
	exempted := make([]ExemptedTaxID, 0)
	var notFound, outOfCoverage int

	for _, id := range requested {
		t, ok := byID[id]
		if !ok {
			exempted = append(exempted, ExemptedTaxID{TaxID: id, Reason: ReasonNotFound})
			notFound++
			continue
		}
		if !in.IsNational {
			if _, reachable := reach[t.OfficeID]; !reachable {
				exempted = append(exempted, ExemptedTaxID{TaxID: id, Reason: ReasonOutOfCoverage})
				outOfCoverage++
				continue
			}
		}
		included = append(included, t)
	}

	return Output{
		Taxpayers: included,
		Exempted:  exempted,
		Requested: len(requested),
		Message:   buildMessage(len(requested), len(included), notFound, outOfCoverage),
	}, nil
}

// dedupeTaxIDs trims each ID, drops blanks, and keeps the first occurrence of each in
// request order. Tax IDs are opaque identifiers, so they are NOT lowercased (unlike the
// email-deliverability key) — the cache stores them verbatim.
func dedupeTaxIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// buildMessage summarises the partition for the UI. The all-resolved case reads clean;
// the mixed case spells out the split so the user knows what to fix.
func buildMessage(requested, included, notFound, outOfCoverage int) string {
	if included == requested {
		return fmt.Sprintf("All %d tax IDs resolved to taxpayers.", requested)
	}
	return fmt.Sprintf(
		"%d of %d tax IDs resolved; %d exempted (%d not found, %d outside your coverage).",
		included, requested, requested-included, notFound, outOfCoverage,
	)
}
