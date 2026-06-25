package stats

import "email-service-app/business/support/_shared/contracts"

// Input carries no parameters — the stats are computed over the whole queue.
type Input struct{}

// Output is the per-state count board (json keys live on TicketStats).
type Output struct {
	Stats contracts.TicketStats
}
