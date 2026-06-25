// Package remove is the "delete template" use-case — the 3 seeded system
// templates (and any system-scoped template) are permanently undeletable; only
// user-created (personal) templates can be removed, evicting the read-through
// cache before the row is deleted.
package remove

import (
	"context"

	"email-service-app/business/template/_shared/contracts"
)

type UseCase struct {
	Repo  contracts.TemplateRepo
	Cache contracts.TemplateCache
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	t, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return ErrNotFound
	}
	// System templates are protected: they can never be deleted, by anyone. Only
	// user-created (personal) templates are removable.
	if t.Scope == "system" {
		return ErrForbidden
	}
	uc.Cache.Drop(ctx, in.ID)
	return uc.Repo.Delete(ctx, in.ID)
}
