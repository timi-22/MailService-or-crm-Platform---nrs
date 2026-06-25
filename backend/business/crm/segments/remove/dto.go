package remove

// Input is the target segment ID to delete.
type Input struct {
	ID string
}

// Output echoes the deleted segment's ID.
type Output struct {
	ID string
}
