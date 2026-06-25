package create

import "errors"

// ErrMissingSubject is returned when a ticket is raised without a subject line —
// the one field the queue board cannot render a row without.
var ErrMissingSubject = errors.New("subject is required")
