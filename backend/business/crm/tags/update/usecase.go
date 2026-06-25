package update

import (
	"context"
	"strings"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase updates an existing tag's name, colour, and description.
type UseCase struct {
	Repo contracts.TagRepo
}

// Execute loads the tag (ErrTagNotFound on a miss), applies the supplied fields,
// and persists it.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	tag, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}

	if name := strings.TrimSpace(in.Name); name != "" {
		tag.Name = name
	}
	if color := strings.TrimSpace(in.Color); color != "" {
		tag.Color = color
	}
	tag.Description = in.Description

	if err := uc.Repo.Update(ctx, &tag); err != nil {
		return Output{}, err
	}

	return Output{Tag: tag}, nil
}
