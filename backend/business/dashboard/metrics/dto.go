package metrics

// Input is the parsed request for the dashboard metrics view. UserID comes from
// the authenticated identity; Days is the clamped look-back window.
type Input struct {
	UserID string
	Days   int
}

// Output is the metrics payload, serialised byte-identically to the legacy stats
// service: { summary, rates, time_period }.
type Output struct {
	Summary    Summary `json:"summary"`
	Rates      Rates   `json:"rates"`
	TimePeriod int     `json:"time_period"`
}

// Summary counts each delivery outcome over the window. Complained and
// Unsubscribed are carried for shape parity even though no source currently
// increments them.
type Summary struct {
	Sent         int `json:"sent"`
	Delivered    int `json:"delivered"`
	Bounced      int `json:"bounced"`
	Failed       int `json:"failed"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Complained   int `json:"complained"`
	Unsubscribed int `json:"unsubscribed"`
}

// Rates are the percentage ratios derived from Summary (two-decimal rounded).
type Rates struct {
	DeliveryRate  float64 `json:"delivery_rate"`
	OpenRate      float64 `json:"open_rate"`
	ClickRate     float64 `json:"click_rate"`
	BounceRate    float64 `json:"bounce_rate"`
	ComplaintRate float64 `json:"complaint_rate"`
}
