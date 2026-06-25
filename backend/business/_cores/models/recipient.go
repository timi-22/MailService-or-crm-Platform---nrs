package models

// Recipient — a taxpayer or entity that can receive emails. Params holds the
// positional merge fields (1stparam … 30thparam) as a free-form map so the
// schema never changes regardless of how many params a recipient has. The
// search use-case matches on email, params->>'1stparam' (name) and
// params->>'2ndparam' (TIN). This is the pure domain twin; the persistence form
// stores Params as PostgreSQL JSONB.
type Recipient struct {
	BaseModel
	Email  string                 `json:"email"`
	Params map[string]interface{} `json:"params"`
}
