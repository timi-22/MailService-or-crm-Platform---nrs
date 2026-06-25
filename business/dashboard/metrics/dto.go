package metrics

// Input is the parsed request for the dashboard summary view — just the
// authenticated user. The summary is all-time (no look-back window): the
// date-range toggle was removed in favour of lifetime totals.
type Input struct {
	UserID string
}

// Output is the summary payload behind GET /api/v1/dashboard/metrics:
// { summary, rates }. Lean by design — only the volume + success/failure figures
// the dashboard cards render.
type Output struct {
	Summary Summary `json:"summary"`
	Rates   Rates   `json:"rates"`
}

// Summary is one user's all-time volume + outcome counts. Sent / Delivered /
// Bounced / Failed are email outcomes; SMSSent is the non-email (sms/rcs) send
// volume.
type Summary struct {
	Sent      int `json:"sent"`
	SMSSent   int `json:"sms_sent"`
	Delivered int `json:"delivered"`
	Bounced   int `json:"bounced"`
	Failed    int `json:"failed"`
}

// Rates are the percentage ratios derived from Summary (two-decimal rounded).
type Rates struct {
	DeliveryRate float64 `json:"delivery_rate"`
	BounceRate   float64 `json:"bounce_rate"`
}
