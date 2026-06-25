package contracts

import "context"

// RecentlyContactedRepo is the send feature's WRITE port for the recently_contacted
// aggregate. The dispatch use-case calls Touch once per recipient — right after it
// writes that recipient's email_logs row — so the aggregate tracks, per (user,
// recipient), the last contact time and a running count of emails sent. Touch is an
// upsert: it inserts a fresh row (count 1) or, on the (user_id, recipient_email)
// conflict, increments the count and bumps last_contacted_at. taxID is nil when the
// recipient has no TIN; a previously-known TIN is never overwritten with nil.
//
// officeID is the sending actor's office, stamped onto the aggregate so the
// coverage-scoped recently-contacted view can filter by office; a later touch
// carrying 0 (no office) never clears a previously-known office.
//
// This is a SEND-owned port, distinct from the recentlycontacted feature's read
// port of the same name: features never import one another, so the single
// RecentlyContactedRepo adapter satisfies both independently (mirroring how the
// SenderRepo / SmtpCredentialRepo pairing works).
type RecentlyContactedRepo interface {
	Touch(ctx context.Context, userID string, officeID int, recipientEmail string, taxID *string) error
}
