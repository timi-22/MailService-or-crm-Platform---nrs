// Package audit_log is the write-side adapter for the audit trail: it satisfies
// the business-owned ports.AuditWriter by inserting one audit_logs row per
// recorded action. By contract the write is best-effort and fire-and-forget — a
// failure is swallowed so auditing can never break the action being audited. The
// read side lives in the audit feature slice + its repository; this package only
// writes.
package audit_log

import (
	"context"
	"time"

	"email-service-app/business/_cores/ports"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// Writer is the gorm-backed AuditWriter.
type Writer struct{ db *gorm.DB }

// New adopts a live gorm handle (reached through the wrapper's embedded DB at the
// composition root).
func New(db *gorm.DB) *Writer { return &Writer{db: db} }

// Compile-time proof the adapter satisfies the business-owned port.
var _ ports.AuditWriter = (*Writer)(nil)

// Write inserts one audit row. It never returns an error: a nil writer/db or a
// failed insert is silently ignored, honouring the port's fire-and-forget
// contract. `at` is stamped here (UTC) as the canonical event time.
func (w *Writer) Write(ctx context.Context, e ports.AuditEntry) {
	if w == nil || w.db == nil {
		return
	}
	tag := e.ActorTag
	if tag == "" {
		tag = "anonymous"
	}
	_ = w.db.WithContext(ctx).Create(&pmodels.AuditLog{
		ActorID:  e.ActorID,
		ActorIR:  e.ActorIR,
		ActorTag: tag,
		Action:   e.Action,
		Target:   e.Target,
		Meta:     e.Meta,
		IP:       e.IP,
		At:       time.Now().UTC(),
	}).Error
}
