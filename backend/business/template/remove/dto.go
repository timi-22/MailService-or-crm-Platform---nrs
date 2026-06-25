package remove

// Input is the delete request boundary. The action is named "remove" (not
// "delete") to avoid shadowing Go's builtin delete in importing packages.
// Deletion no longer depends on the caller's role (system templates are
// undeletable by everyone), so only the target id is carried.
type Input struct {
	ID string
}
