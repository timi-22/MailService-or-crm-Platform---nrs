// Package dnsresolver is the infrastructure adapter behind the send feature's
// Resolver port. It answers domain-existence questions for the address-validation
// use-case by querying a PUBLIC resolver (Google 8.8.8.8) directly rather than the
// host's /etc/resolv.conf, so results are consistent across machines/deployments.
// Both methods collapse the legacy "lookup errored OR returned nothing" rule into
// a single bool, which is exactly the shape the business slice depends on — and
// keeps net out of business.
package dnsresolver

import (
	"context"
	"net"
	"time"

	"email-service-app/business/send/_shared/contracts"
)

// Service is the public-resolver-backed implementation of contracts.Resolver.
type Service struct {
	resolver *net.Resolver
}

var _ contracts.Resolver = (*Service)(nil)

// New builds a resolver that dials Google's public DNS (8.8.8.8:53) with a 5s
// per-dial timeout, in pure-Go mode so it never consults local DNS settings.
func New() *Service {
	return &Service{
		resolver: &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: 5 * time.Second}
				return d.DialContext(ctx, network, "8.8.8.8:53")
			},
		},
	}
}

// HasHost reports whether host resolves to at least one A/AAAA record.
func (s *Service) HasHost(ctx context.Context, host string) bool {
	addrs, err := s.resolver.LookupHost(ctx, host)
	return err == nil && len(addrs) > 0
}

// HasMX reports whether domain advertises at least one MX record.
func (s *Service) HasMX(ctx context.Context, domain string) bool {
	mx, err := s.resolver.LookupMX(ctx, domain)
	return err == nil && len(mx) > 0
}
