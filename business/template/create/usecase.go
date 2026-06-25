// Package create is the "create template" use-case. It consolidates the
// validation the original controller did inline (required fields, scope
// whitelist, the system-scope super-admin gate) with the service's create flow,
// returning typed errors the HTTP adapter maps to the original status codes.
// Scope is "system" (super-admin only) or "custom" (shared org-wide, capped);
// both are visible to everyone. "custom" is the default when scope is omitted.
package create

import (
	"context"
	"fmt"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/template/_shared/contracts"
)

type UseCase struct {
	Repo contracts.TemplateRepo
	// MaxUserTemplates is the global cap on shared custom templates, sourced from
	// config (TEMPLATE_USER_LIMIT, default 300). 0 disables the cap. System
	// templates are exempt.
	MaxUserTemplates int
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	channel := in.Channel
	if channel == "" {
		channel = "email"
	}

	name := strings.TrimSpace(in.Name)
	subject := strings.TrimSpace(in.Subject)
	// Per-channel required-field validation. The email path is byte-identical to
	// the original (name+subject+body all required); sms relaxes subject; rcs
	// relaxes subject+body but requires a valid typed payload.
	switch channel {
	case "sms":
		if name == "" || strings.TrimSpace(in.Body) == "" {
			return Output{}, ErrMissingFields
		}
	case "rcs":
		if name == "" {
			return Output{}, ErrMissingFields
		}
		if in.RCSBody == nil {
			return Output{}, ErrInvalidRCS
		}
		if reason := in.RCSBody.Validate(); reason != "" {
			return Output{}, fmt.Errorf("%w: %s", ErrInvalidRCS, reason)
		}
	default: // "email"
		if name == "" || subject == "" || strings.TrimSpace(in.Body) == "" {
			return Output{}, ErrMissingFields
		}
	}

	scope := in.Scope
	if scope == "" {
		scope = "custom"
	}
	if scope != "custom" && scope != "system" {
		return Output{}, ErrInvalidScope
	}
	if scope == "system" && !in.IsSuperAdmin {
		return Output{}, ErrSystemForbidden
	}

	// Enforce the global cap on the shared custom pool. System templates (the
	// seeded set plus any super-admin additions) are exempt — only the open
	// "custom" path is bounded so the shared pool can't be flooded.
	if scope == "custom" && uc.MaxUserTemplates > 0 {
		count, err := uc.Repo.CountByScope(ctx, "custom")
		if err != nil {
			return Output{}, err
		}
		if count >= int64(uc.MaxUserTemplates) {
			return Output{}, ErrLimitReached
		}
	}

	createdBy := in.UserName
	if scope == "system" {
		createdBy = "SYSTEM"
	}
	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}

	// Body is stored untrimmed (only validated trimmed), matching the original
	// service which trimmed name/subject but persisted body verbatim.
	t := models.EmailTemplate{
		Name:      name,
		Subject:   subject,
		Body:      in.Body,
		Scope:     scope,
		Channel:   channel,
		RCSBody:   in.RCSBody,
		CreatedBy: createdBy,
		Tags:      tags,
		UserID:    in.UserID,
	}
	if err := uc.Repo.Create(ctx, &t); err != nil {
		return Output{}, err
	}
	return Output{Template: t}, nil
}
