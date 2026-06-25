package logout

// Input carries the authenticated user's id (from the auth locals) and the raw
// access token to revoke (from the Authorization header).
type Input struct {
	UserID      string
	AccessToken string
}
