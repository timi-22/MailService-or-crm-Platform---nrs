package update

import "errors"

// ErrMissingFields is returned when an update would leave full_name blank.
var ErrMissingFields = errors.New("full_name is required")
