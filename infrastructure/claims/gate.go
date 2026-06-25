package claims

import "sync"

// AllowedOffice is one row of the config_allowed_officeids table: an office whose
// tokens may access the service, tagged with the coverage (NATIONAL | OFFICE) that
// office operates at. Seeded from the ALLOWED_OFFICE_IDS env (e.g. "2:NATIONAL,
// 79:OFFICE") and read back into the Gate at boot.
type AllowedOffice struct {
	OfficeID int
	Coverage string
	Label    string
}

// Gate authorises a request by the caller's office_id against the allowed set. It
// is built once at boot from config_allowed_officeids and is safe for concurrent
// reads (an admin edit can Replace the set atomically).
//
// Fail-open-when-empty: a Gate with no offices loaded allows everyone, so a
// service booted against a not-yet-seeded table does not lock every user out. The
// moment any office is loaded it becomes fail-closed — only listed offices pass.
// The auth middleware additionally honours an explicit enable flag, so production
// can force the gate on even if the table read transiently returns empty.
type Gate struct {
	mu       sync.RWMutex
	coverage map[int]string
}

// NewGate builds a Gate from the given allowed offices.
func NewGate(offices []AllowedOffice) *Gate {
	g := &Gate{coverage: map[int]string{}}
	g.Replace(offices)
	return g
}

// Replace swaps the allowed set atomically.
func (g *Gate) Replace(offices []AllowedOffice) {
	m := make(map[int]string, len(offices))
	for _, o := range offices {
		if o.OfficeID != 0 {
			m[o.OfficeID] = o.Coverage
		}
	}
	g.mu.Lock()
	g.coverage = m
	g.mu.Unlock()
}

// Allow reports whether a token bearing officeID may access the service. An empty
// gate allows all (fail-open until seeded); a non-empty gate allows only members.
func (g *Gate) Allow(officeID int) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if len(g.coverage) == 0 {
		return true
	}
	_, ok := g.coverage[officeID]
	return ok
}
