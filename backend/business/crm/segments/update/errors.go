package update

import "errors"

// ErrInvalidType is returned when type is supplied but is neither "dynamic" nor
// "static".
var ErrInvalidType = errors.New("type must be either dynamic or static")
