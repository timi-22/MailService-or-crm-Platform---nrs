// Package profileupdate is the "update my profile" use-case. Only rank, unit,
// tax_office and is_head are editable, and only non-empty values are applied
// (is_head only when "YES"/"NO") — the repo enforces that partial-update rule.
package profileupdate

import (
	"context"

	"email-service-app/business/identity/_shared/contracts"
)

type UseCase struct {
	Users contracts.UserRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	return uc.Users.UpdateProfile(ctx, in.UserID, in.Rank, in.Unit, in.TaxOffice, in.IsHead)
}
