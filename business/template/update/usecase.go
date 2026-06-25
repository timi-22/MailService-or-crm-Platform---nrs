// Package update is the "update template" use-case — a partial update gated by
// the same permission rules as the original service (system templates require
// super admin; promoting to system scope requires super admin), invalidating
// the read-through cache on success.
package update

import (
	"context"

	"email-service-app/business/template/_shared/contracts"
)

type UseCase struct {
	Repo  contracts.TemplateRepo
	Cache contracts.TemplateCache
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	t, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, ErrNotFound
	}
	if t.Scope == "system" && !in.IsSuperAdmin {
		return Output{}, ErrForbiddenEdit
	}
	if in.Scope == "system" && !in.IsSuperAdmin {
		return Output{}, ErrForbiddenSystemScope
	}

	if in.Name != "" {
		t.Name = in.Name
	}
	if in.Subject != "" {
		t.Subject = in.Subject
	}
	if in.Body != "" {
		t.Body = in.Body
	}
	if in.Scope == "personal" || in.Scope == "system" {
		t.Scope = in.Scope
	}
	if in.Tags != nil {
		t.Tags = in.Tags
	}

	if err := uc.Repo.Update(ctx, &t); err != nil {
		return Output{}, err
	}
	uc.Cache.Drop(ctx, in.ID)
	return Output{Template: t}, nil
}
