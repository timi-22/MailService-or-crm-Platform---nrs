package create

import "errors"

// ErrMissingFields is returned when full_name is blank or neither email nor
// phone is supplied.
var ErrMissingFields = errors.New("full_name and at least one of email/phone are required")
