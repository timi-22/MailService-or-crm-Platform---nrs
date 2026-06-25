package eventlogs

// Input is the parsed request for the event-logs panel.
type Input struct {
	UserID string
	Limit  int
}

// Output carries the recent delivery events, newest first.
type Output struct {
	Events []EventLog
}

// EventLog is one row in the dashboard activity panel — the legacy shape verbatim
// (timestamp is "2006-01-02 15:04:05"; details prefers the error reason).
type EventLog struct {
	Timestamp string `json:"timestamp"`
	Recipient string `json:"recipient"`
	Event     string `json:"event"`
	Details   string `json:"details"`
}
