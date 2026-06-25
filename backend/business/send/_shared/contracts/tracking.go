package contracts

// Tracker rewrites an outgoing HTML body to embed open/click tracking — a styled
// NRS footer link routed through the click endpoint and a 1×1 open pixel before
// </html>. It is a pure transform keyed by the recipient's email-log id; the
// concrete adapter holds only the app's public base URL, never touching I/O.
// The dispatch use-case depends on this port so the tracking URLs (an infra/
// deployment concern) stay out of the business slice.
type Tracker interface {
	InjectTracking(body, emailLogID string) string
}
