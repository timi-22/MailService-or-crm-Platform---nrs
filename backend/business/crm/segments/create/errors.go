package create

import "errors"

var (
	// ErrMissingName is returned when the segment name is blank.
	ErrMissingName = errors.New("name is required")
	// ErrInvalidType is returned when type is neither "dynamic" nor "static".
	ErrInvalidType = errors.New("type must be either dynamic or static")
)
