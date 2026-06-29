package utils

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// Page-size bounds shared by every keyset-paginated list. README caps a single
// fetch at 1,000 rows; a request that omits or under-asks falls back to the
// default.
const (
	MaxPageSize     = 1000
	DefaultPageSize = 50
)

// ClampPageSize coerces a requested page size into [1, MaxPageSize], substituting
// DefaultPageSize when n <= 0. Both the HTTP layer (to size the "more" probe) and
// the repo (defence in depth) run requests through it.
func ClampPageSize(n int) int {
	switch {
	case n <= 0:
		return DefaultPageSize
	case n > MaxPageSize:
		return MaxPageSize
	default:
		return n
	}
}

// EncodeCursor packs a keyset position — the (at, id) of the last row on a page —
// into an opaque base64url token the client echoes back to fetch the next page.
// id is the tiebreaker for rows sharing an `at`, so the cursor is unambiguous.
func EncodeCursor(at time.Time, id string) string {
	raw := strconv.FormatInt(at.UTC().UnixNano(), 10) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor reverses EncodeCursor. ok is false for an empty or malformed token,
// in which case the caller treats the request as a first page (no cursor predicate)
// rather than erroring — a stale/garbage cursor degrades to "from the top".
func DecodeCursor(token string) (at time.Time, id string, ok bool) {
	if token == "" {
		return time.Time{}, "", false
	}
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return time.Time{}, "", false
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, "", false
	}
	ns, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return time.Time{}, "", false
	}
	return time.Unix(0, ns).UTC(), parts[1], true
}
