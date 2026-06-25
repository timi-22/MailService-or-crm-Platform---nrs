package invite

import "errors"

var (
	// ErrAlreadyExists — a non-deleted user already owns this email, or the
	// insert hit a unique/duplicate violation. 409.
	ErrAlreadyExists = errors.New("a user with this email already exists")
	// ErrReactivateFailed — reactivating a soft-deleted row failed. 500.
	ErrReactivateFailed = errors.New("failed to reactivate user")
	// ErrCreateFailed — inserting the new user failed. 500.
	ErrCreateFailed = errors.New("failed to create user")
)
