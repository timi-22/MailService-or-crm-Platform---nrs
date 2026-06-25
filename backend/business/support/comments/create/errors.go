package create

import "errors"

// ErrMissingBody is returned when a comment is posted with an empty body — there
// is nothing to add to the thread.
var ErrMissingBody = errors.New("comment body is required")
