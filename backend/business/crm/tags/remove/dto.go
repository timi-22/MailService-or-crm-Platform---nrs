package remove

// Input is the target tag ID to delete.
type Input struct {
	ID string
}

// Output echoes the deleted tag's ID.
type Output struct {
	ID string
}
