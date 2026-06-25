package models

import "time"

// Recipient-type tags for the deliverability ledger and the per-recipient send log.
// All three id spaces are strings (a taxpayer id, a staff id, a consultant id), so
// the type tag is what disambiguates which id space recipient_id lives in.
const (
	RecipientTaxpayer   = "taxpayer"
	RecipientStaff      = "staff"
	RecipientConsultant = "consultant"
)

// DeliverabilitySuppressThreshold is the failure_count value an address must EXCEED
// (count > threshold) before the worker suppresses it. With the threshold at 3 an
// address is sent to on its 1st–3rd recorded failures and only suppressed once a
// 4th failure has pushed the stored count to 4.
const DeliverabilitySuppressThreshold = 3

// DeliverabilityEntry is the domain twin of one email_deliverability ledger row — the
// read shape the Email Deliverability admin page lists. RecipientID / RecipientType
// carry who the address last belonged to (a taxpayer / staff / consultant id, all
// strings), so the page can be searched by either the email OR that id.
type DeliverabilityEntry struct {
	EmailAddress  string
	RecipientID   string
	RecipientType string
	FailureCount  int
	LastReason    string
	LastFailedAt  time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Suppressed reports whether this address has EXCEEDED the failure threshold — the same
// rule the worker's pre-send gate applies — and is therefore no longer sent to. The FE
// badges a suppressed row so the operator can see at a glance which addresses are dead.
func (e DeliverabilityEntry) Suppressed() bool {
	return e.FailureCount > DeliverabilitySuppressThreshold
}
