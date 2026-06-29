// Package ports declares CROSS-CUTTING technical ports that any business feature
// may depend on — abstractions not owned by a single feature (contrast with the
// feature-specific ports in each feature's _shared/contracts). The concrete
// adapters live under infrastructure/. Nothing here may import gorm, fiber,
// redis, or anything under infrastructure/.
package ports

import "context"

// AuditEntry is one action to record. It is cross-cutting: any feature can emit
// one to leave a trail of who did what.
type AuditEntry struct {
	ActorID  string // user uuid that performed the action ("" = system/anon)
	ActorIR  string // actor's IR number (the human identifier the audit view leads with)
	ActorTag string // human label: user name/email, or "system"/"anonymous"
	Action   string // dotted verb, e.g. "template.create"
	Target   string // affected resource (id / email / path)
	Meta     string // free-form detail (e.g. "POST /api/v1/templates")
	IP       string // client IP
}

// AuditWriter records audit entries. It is best-effort and fire-and-forget: a
// write failure must NEVER block or fail the caller's request, so Write returns
// nothing. Use-cases (and the router's per-action wrapper) depend on this port;
// the infrastructure adapter (internal_services/audit_log) provides it.
type AuditWriter interface {
	Write(ctx context.Context, e AuditEntry)
}
