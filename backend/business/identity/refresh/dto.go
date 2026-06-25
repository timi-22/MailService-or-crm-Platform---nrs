package refresh

import "time"

// Input carries the raw refresh token from the request body.
type Input struct {
	RefreshToken string
}

// Output carries the rotated pair and the new access-token expiry.
type Output struct {
	Access    string
	Refresh   string
	ExpiresAt time.Time
}
