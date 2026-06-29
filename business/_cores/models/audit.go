package models

import "time"

// AuditLog is the domain twin of the audit_logs row — one recorded action a user
// (or the system) performed. This is a single-office service, so there is no org
// dimension: the actor is simply a user. JSON keys are the wire contract the
// audit view binds to.
//
//   - actor_id  → the user uuid that performed the action ("" for system).
//   - actor_ir  → the actor's IR number (the human id the audit view leads with).
//   - actor_tag → a human label (the user's name or email, or "system").
//   - action    → a dotted verb, e.g. "template.create", "send.dispatch".
//   - target    → the affected resource (an id, an email, or a path).
//   - meta      → free-form detail (method + URL, or a short note).
//   - at        → when the action happened (UTC), the canonical sort key.
type AuditLog struct {
	BaseModel
	ActorID  string    `json:"actor_id,omitempty"`
	ActorIR  string    `json:"actor_ir,omitempty"`
	ActorTag string    `json:"actor_tag"`
	Action   string    `json:"action"`
	Target   string    `json:"target"`
	Meta     string    `json:"meta,omitempty"`
	IP       string    `json:"ip,omitempty"`
	At       time.Time `json:"at"`
}
