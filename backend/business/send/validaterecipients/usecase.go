// Package validaterecipients is the address-validation use-case behind
// POST /api/v1/send-email/validate-recipients. For each submitted address it
// runs four checks — RFC-flavoured format, prior non-delivery history, DNS
// A/AAAA existence and MX presence — concurrently (capped at 20 in-flight) while
// preserving input order, and partitions the addresses into valid / invalid.
//
// DNS lives behind the Resolver port (HasHost / HasMX) so this slice never
// imports net; the non-delivery history comes from EmailLogRepo.CountNonDelivered.
package validaterecipients

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"email-service-app/business/send/_shared/contracts"
)

// nonDeliveryThreshold is the number of prior bounced/failed sends after which
// an address is flagged as not deliverable.
const nonDeliveryThreshold int64 = 3

// maxConcurrent caps the in-flight DNS lookups; 20 goroutines is plenty.
const maxConcurrent = 20

type UseCase struct {
	EmailLogs contracts.EmailLogRepo
	Resolver  contracts.Resolver
}

// result is the per-address outcome carried back from each goroutine; the index
// is implicit in its slot in the results slice so input order is preserved.
type result struct {
	email  string
	ok     bool
	reason string
	code   int
}

func (uc UseCase) Execute(ctx context.Context, in Input) Output {
	sem := make(chan struct{}, maxConcurrent)
	results := make([]result, len(in.Emails))
	var wg sync.WaitGroup

	for i, raw := range in.Emails {
		wg.Add(1)
		go func(idx int, raw string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			email := strings.TrimSpace(strings.ToLower(raw))
			results[idx] = uc.validateOne(ctx, email)
		}(i, raw)
	}
	wg.Wait()

	var out Output
	for _, r := range results {
		if r.ok {
			out.Valid = append(out.Valid, ValidEmail{Email: r.email})
		} else {
			out.Invalid = append(out.Invalid, InvalidEmail{Email: r.email, Reason: r.reason, Code: r.code})
		}
	}
	return out
}

// validateOne runs the four checks in order, short-circuiting on the first
// failure with the legacy reason/code pairing.
func (uc UseCase) validateOne(ctx context.Context, email string) result {
	// 1. Format.
	if reason, ok := checkFormat(email); !ok {
		return result{email: email, ok: false, reason: reason, code: 550}
	}

	// Extract domain (format check guarantees an interior @).
	at := strings.LastIndex(email, "@")
	domain := email[at+1:]

	// 2. DB history (non-delivery count).
	if uc.EmailLogs != nil {
		count, err := uc.EmailLogs.CountNonDelivered(ctx, email)
		if err == nil && count >= nonDeliveryThreshold {
			return result{email: email, ok: false, reason: fmt.Sprintf("not deliverable (%d)", count), code: 551}
		}
	}

	// 3. DNS A/AAAA existence.
	if !uc.Resolver.HasHost(ctx, domain) {
		return result{email: email, ok: false, reason: "dns doesn't exist", code: 553}
	}

	// 4. MX record presence.
	if !uc.Resolver.HasMX(ctx, domain) {
		return result{email: email, ok: false, reason: "mxrecord doesn't exist", code: 553}
	}

	return result{email: email, ok: true}
}

// checkFormat validates email format:
//   - total length 6–254 characters (RFC 5321 §4.5.3)
//   - no whitespace anywhere
//   - exactly one @ that is neither first nor last character
//   - local part 1–64 characters
//   - domain has at least one dot, TLD ≥ 2 chars, no consecutive dots
func checkFormat(email string) (reason string, ok bool) {
	if len(email) < 6 || len(email) > 254 {
		return "invalid format", false
	}
	if strings.ContainsAny(email, " \t\r\n") {
		return "invalid format", false
	}

	at := strings.LastIndex(email, "@")
	if at < 1 || at == len(email)-1 {
		return "invalid format", false
	}

	local := email[:at]
	domain := email[at+1:]

	if len(local) == 0 || len(local) > 64 {
		return "invalid format", false
	}
	if len(domain) == 0 {
		return "invalid format", false
	}

	dotIdx := strings.LastIndex(domain, ".")
	if dotIdx < 1 {
		return "invalid format", false
	}
	tld := domain[dotIdx+1:]
	if len(tld) < 2 {
		return "invalid format", false
	}

	if strings.Contains(domain, "..") {
		return "invalid format", false
	}

	return "", true
}
