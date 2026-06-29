package options

import (
	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// Input is the option-lists request boundary. It carries no fields — the option
// lists are global — but is kept so the use-case signature stays uniform.
type Input struct{}

// Output carries the distinct tag / actor / sender option-lists.
type Output struct {
	Options contracts.Options
}
