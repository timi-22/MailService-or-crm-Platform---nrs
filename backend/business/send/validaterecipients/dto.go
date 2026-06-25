package validaterecipients

type Input struct {
	Emails []string
}

type Output struct {
	Valid   []ValidEmail
	Invalid []InvalidEmail
}

// ValidEmail is one address that passed every check. Serialised as {"email": …}
// to match the legacy validate-recipients contract the frontend binds to.
type ValidEmail struct {
	Email string `json:"email"`
}

// InvalidEmail is one address that failed a check, carrying the human reason and
// the legacy numeric code (550 format, 551 non-delivery history, 553 DNS/MX).
type InvalidEmail struct {
	Email  string `json:"email"`
	Reason string `json:"reason"`
	Code   int    `json:"code"`
}
