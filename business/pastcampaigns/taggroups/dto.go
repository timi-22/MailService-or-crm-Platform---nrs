package taggroups

import (
	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// Input is the group-by-tag top-level request. It carries no fields — the tag
// groups are global — but is kept so the use-case signature stays uniform.
type Input struct{}

// Output is the distinct tag groups (≤1000), newest group first.
type Output struct {
	Groups []contracts.TagGroup
}
