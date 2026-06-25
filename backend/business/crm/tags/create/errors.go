package create

import "errors"

// ErrMissingName is returned when the tag name is blank.
var ErrMissingName = errors.New("name is required")
