package remove

// Input identifies the user to remove. ActorID is the acting admin (blocks
// self-removal); Message is the optional reason stored on the row.
type Input struct {
	ActorID string
	UserID  string
	Message string
}
