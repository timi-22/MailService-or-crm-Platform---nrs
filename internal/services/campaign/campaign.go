// internal/services/campaign/campaign.go
package campaign_service

import (
	"context"
	"errors"

	campaign_repo   "email-service-app/internal/repositories/campaign"
	email_log_repo  "email-service-app/internal/repositories/email_log"
	"email-service-app/models"

	"go.uber.org/zap"
)

type Service struct {
	logger       *zap.Logger
	campaignRepo *campaign_repo.Repository
	emailLogRepo *email_log_repo.Repository
}

func New(logger *zap.Logger, cr *campaign_repo.Repository, lr *email_log_repo.Repository) *Service {
	return &Service{logger: logger, campaignRepo: cr, emailLogRepo: lr}
}

// ListForUser returns paginated campaigns for a user.
func (s *Service) ListForUser(ctx context.Context, userID string, page, limit int) ([]models.Campaign, int64, error) {
	return s.campaignRepo.ListForUser(ctx, userID, page, limit)
}

// GetByID returns a single campaign by primary key.
func (s *Service) GetByID(ctx context.Context, id string) (*models.Campaign, error) {
	c, err := s.campaignRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("campaign not found")
	}
	return c, nil
}
