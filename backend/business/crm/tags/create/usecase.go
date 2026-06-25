package create

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// defaultColor is the slate swatch applied when a tag is created without a colour.
const defaultColor = "#64748b"

// UseCase creates a new tag in the colour-coded catalogue.
type UseCase struct {
	Repo contracts.TagRepo
}

// Execute validates and persists the tag, defaulting the colour when blank.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Output{}, ErrMissingName
	}

	color := strings.TrimSpace(in.Color)
	if color == "" {
		color = defaultColor
	}

	tag := models.Tag{
		Name:        name,
		Color:       color,
		Description: in.Description,
		OwnerID:     in.OwnerID,
	}

	if err := uc.Repo.Create(ctx, &tag); err != nil {
		return Output{}, err
	}

	return Output{Tag: tag}, nil
}
