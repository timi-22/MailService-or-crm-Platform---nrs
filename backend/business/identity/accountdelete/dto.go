package accountdelete

// Input carries the authenticated user's id, the access token to revoke, and the
// typed confirmation statement.
type Input struct {
	UserID       string
	AccessToken  string
	Confirmation string
}
