package setrole

import "errors"

// ErrCannotDemoteSelf blocks an admin from removing their own admin rights, which
// could orphan the roster — the acting admin would lose the very access needed to
// fix it. Demoting OTHER admins is allowed.
var ErrCannotDemoteSelf = errors.New("you cannot remove your own admin access")
