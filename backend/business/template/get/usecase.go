// Package get is the "get one template by id" use-case, with a read-through
// cache. The ordering (cache hit → return; miss → repo → populate cache) is
// preserved verbatim from the original service.
package get

import (
	"context"

	"email-service-app/business/template/_shared/contracts"
)

type UseCase struct {
	Repo  contracts.TemplateRepo
	Cache contracts.TemplateCache
}

// Execute returns the template, serving from cache when warm and populating it
// on a miss. Any repo failure collapses to ErrNotFound, exactly as the original
// handler 404'd on any read error.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if t, ok := uc.Cache.Get(ctx, in.ID); ok {
		return Output{Template: t}, nil
	}
	t, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, ErrNotFound
	}
	uc.Cache.Put(ctx, t)
	return Output{Template: t}, nil
}
