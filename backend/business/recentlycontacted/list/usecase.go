// Package list is the "list recently contacted" use-case. usecase.go holds the
// pure application logic: it depends only on the recentlycontacted feature
// contracts and knows nothing about fiber or gorm. The HTTP transport lives in
// list/http; the concrete repo adapter is constructed in the runtime composition
// root.
package list

import (
	"context"

	"email-service-app/business/recentlycontacted/_shared/contracts"
)

// UseCase wires the read port the list flow needs. Constructed once at boot and
// reused per request (holds no per-request state).
type UseCase struct {
	Repo contracts.RecentlyContactedRepo
}

// Execute returns the recently-contacted page within the caller's office scope.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	rows, err := uc.Repo.List(ctx, contracts.RecentlyContactedQuery{
		Scope:  in.Scope,
		Limit:  in.Limit,
		Offset: in.Offset,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Contacts: rows}, nil
}
