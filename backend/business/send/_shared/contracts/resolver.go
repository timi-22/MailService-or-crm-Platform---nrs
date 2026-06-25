package contracts

import "context"

// Resolver is the DNS-existence port the validate-recipients use-case depends on.
// It collapses the legacy "lookup errored OR returned nothing" rule into a single
// bool so the business slice never imports net: HasHost is false when the domain
// resolves to no A/AAAA record, HasMX false when it advertises no mail exchanger.
// The concrete adapter dials a public resolver (8.8.8.8) to bypass local DNS.
type Resolver interface {
	HasHost(ctx context.Context, host string) bool
	HasMX(ctx context.Context, domain string) bool
}
