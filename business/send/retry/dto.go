// Package retry is the use-case behind POST /api/v1/past-campaigns/retry — it
// re-queues a single FAILED per-recipient log row so the worker reprocesses it,
// flipping that row back to "queued" in place. Only failed rows are eligible.
package retry

// Input identifies the one failed log row to re-send. Channel selects which table
// LogID lives in (email → email_logs, sms/rcs → message_logs); LogID is that row's
// primary key.
type Input struct {
	Channel string
	LogID   string
}
