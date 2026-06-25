package get

import "errors"

// ErrNotFound — no template matched the id (or the read failed). The HTTP
// adapter maps it to a 404, matching the original handler which 404'd on any
// GetByID error.
var ErrNotFound = errors.New("template not found")
