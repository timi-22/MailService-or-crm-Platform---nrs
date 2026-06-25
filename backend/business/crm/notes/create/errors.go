package create

import "errors"

// ErrEmptyBody is returned when the note body is blank.
var ErrEmptyBody = errors.New("note body is required")
