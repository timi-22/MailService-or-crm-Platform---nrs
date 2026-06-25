package contracts

import "context"

// RecentlyContactedRepo is the send feature's WRITE port for the recently_contacted
// aggregate. The dispatch use-case calls Touch once per recipient — right after it
// writes that recipient's email_logs row — so the aggregate tracks, per (recipient
// email, recipient TIN), the last contact time and a running count of emails sent.
// The key is GLOBAL, not per-user: the count is the service-wide tally and a second
// officer contacting the same recipient bumps the same row (the list view is
// office-scoped, not per-user). Touch is an upsert: it inserts a fresh row (count 1)
// or, on the (recipient_email, recipient_tax_id) conflict, increments the count and
// bumps last_contacted_at. taxID is "" when the recipient has no TIN; because TIN is
// part of the upsert key, the same email under a different TIN is a new row rather
// than a bump of the existing one.
//
// userID and officeID are the sending actor's id and office, stamped onto the
// aggregate as the "last contacted by / from" attributes (refreshed to the latest
// toucher) so the coverage-scoped recently-contacted view can filter by office; a
// later touch carrying officeID 0 (no office) never clears a previously-known office.
//
// This is a SEND-owned port, distinct from the recentlycontacted feature's read
// port of the same name: features never import one another, so the single
// RecentlyContactedRepo adapter satisfies both independently (mirroring how the
// SenderRepo / SmtpCredentialRepo pairing works).
type RecentlyContactedRepo interface {
	Touch(ctx context.Context, userID string, officeID int, recipientEmail string, taxID string) error
}
