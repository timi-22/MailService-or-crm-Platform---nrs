// internal/services/template/template.go
package template_service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	template_repo "email-service-app/internal/repositories/template"
	"email-service-app/models"
	"email-service-app/pkg/storage/redis"

	"go.uber.org/zap"
)

// Service handles business logic for email templates.
// Templates exactly mirror the mock's Template struct:
//   id, name, subject, scope, created_by, created_at, updated_at, body, tags[], usage_count
type Service struct {
	logger       *zap.Logger
	templateRepo *template_repo.Repository
	redis        *redis.Client
}

func New(logger *zap.Logger, repo *template_repo.Repository, redisClient *redis.Client) *Service {
	return &Service{logger: logger, templateRepo: repo, redis: redisClient}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

// ListByScope returns templates filtered by scope ("all", "system", "personal").
// System templates are global; personal templates belong to the requesting user.
func (s *Service) ListByScope(ctx context.Context, userID, scope string) ([]models.EmailTemplate, error) {
	return s.templateRepo.ListByScope(ctx, userID, scope)
}

// GetByID returns a template by primary key, using a 1-hour Redis cache.
func (s *Service) GetByID(ctx context.Context, id string) (*models.EmailTemplate, error) {
	key := "tpl:" + id
	if v, err := s.redis.Get(key); err == nil && v != "" {
		var t models.EmailTemplate
		if json.Unmarshal([]byte(v), &t) == nil {
			return &t, nil
		}
	}
	t, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d, jerr := json.Marshal(t); jerr == nil {
		s.redis.SetEx(key, string(d), time.Hour) //nolint:errcheck
	}
	return t, nil
}

// ─── Write ────────────────────────────────────────────────────────────────────

// Create inserts a new template matching the mock's create flow:
//   - scope "system"  → created_by = "SYSTEM" (super admin only)
//   - scope "personal" → created_by = userName
func (s *Service) Create(ctx context.Context, name, subject, body, scope string, tags []string, userID, userName string, isSuperAdmin bool) (*models.EmailTemplate, error) {
	if scope == "system" && !isSuperAdmin {
		return nil, errors.New("only super admins can create system templates")
	}
	createdBy := userName
	if scope == "system" {
		createdBy = "SYSTEM"
	}
	if tags == nil {
		tags = []string{}
	}
	t := &models.EmailTemplate{
		UserID:    userID,
		Name:      strings.TrimSpace(name),
		Subject:   strings.TrimSpace(subject),
		Body:      body,
		Scope:     scope,
		CreatedBy: createdBy,
		Tags:      models.StringSlice(tags),
	}
	return t, s.templateRepo.Create(ctx, t)
}

// Update modifies an existing template with permission checks:
//   - System templates require super admin to edit
//   - Cannot change scope to system without super admin
func (s *Service) Update(ctx context.Context, id, name, subject, body, scope string, tags []string, isSuperAdmin bool) (*models.EmailTemplate, error) {
	t, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("template not found")
	}
	// Check if existing template is system-scoped
	if t.Scope == "system" && !isSuperAdmin {
		return nil, errors.New("only super admins can edit system templates")
	}
	// Check if trying to set system scope
	if scope == "system" && !isSuperAdmin {
		return nil, errors.New("only super admins can set system scope")
	}

	if name != "" {
		t.Name = name
	}
	if subject != "" {
		t.Subject = subject
	}
	if body != "" {
		t.Body = body
	}
	if scope == "personal" || scope == "system" {
		t.Scope = scope
	}
	if tags != nil {
		t.Tags = models.StringSlice(tags)
	}

	if err := s.templateRepo.Update(ctx, t); err != nil {
		return nil, err
	}
	s.redis.Del("tpl:" + id) //nolint:errcheck
	return t, nil
}

// Delete removes a template with permission check.
func (s *Service) Delete(ctx context.Context, id string, isSuperAdmin bool) error {
	t, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return errors.New("template not found")
	}
	if t.Scope == "system" && !isSuperAdmin {
		return errors.New("only super admins can delete system templates")
	}
	s.redis.Del("tpl:" + id) //nolint:errcheck
	return s.templateRepo.Delete(ctx, id)
}

// IncrementUsage bumps usage_count when a template is used for a dispatch.
func (s *Service) IncrementUsage(ctx context.Context, id string) {
	s.templateRepo.IncrementUsage(ctx, id) //nolint:errcheck
	s.redis.Del("tpl:" + id)              //nolint:errcheck
}

// keep fmt imported for potential future use
var _ = fmt.Sprintf
