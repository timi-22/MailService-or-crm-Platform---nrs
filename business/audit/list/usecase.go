// Package list is the "list audit logs" use-case. usecase.go holds the pure
// application logic: it depends only on the audit feature contracts and knows
// nothing about fiber or gorm. The HTTP transport lives in list/http; the
// concrete repo adapter is constructed in the runtime composition root.
package list

import (
	"context"

	"email-service-app/business/audit/_shared/contracts"
)

// UseCase wires the read port the list flow needs. Constructed once at boot and
// reused per request (holds no per-request state).
type UseCase struct {
	Repo contracts.AuditRepo
}

// Execute returns the audit page matching the filter.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	logs, err := uc.Repo.List(ctx, contracts.AuditQuery{
		Action:   in.Action,
		Actor:    in.Actor,
		Limit:    in.Limit,
		BeforeAt: in.BeforeAt,
		BeforeID: in.BeforeID,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Logs: logs}, nil
}
