package ssocallback

import (
	"time"

	domain "email-service-app/business/_cores/models"
)

// Input carries the query parameters WSO2 hands back on the callback.
type Input struct {
	Code  string
	State string
}

// Output carries everything the transport needs to build the
// /login?token=…&refresh=…&… redirect.
type Output struct {
	User      domain.User
	Access    string
	Refresh   string
	ExpiresAt time.Time
}
