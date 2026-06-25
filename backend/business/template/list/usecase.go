// Package list is the "list templates by scope" use-case. usecase.go holds the
// pure application logic: it depends only on the template feature contracts and
// knows nothing about fiber, gorm, or redis. The HTTP transport lives in
// list/http; the concrete repo adapter is constructed in the runtime composition
// root.
package list

import (
	"context"

	"email-service-app/business/template/_shared/contracts"
)

// UseCase wires the ports the list flow needs. Constructed once at boot and
// reused per request (it holds no per-request state).
type UseCase struct {
	Repo contracts.TemplateRepo
}

// Execute returns the templates visible for the (user, scope) pair.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	ts, err := uc.Repo.ListByScope(ctx, in.UserID, in.Scope)
	if err != nil {
		return Output{}, err
	}
	return Output{Templates: ts}, nil
}
