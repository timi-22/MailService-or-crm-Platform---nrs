// Package sendmessage is the fan-out use-case behind POST
// /api/v1/send-message/dispatch — the SMS/RCS sibling of the email dispatch
// producer. It creates the Campaign, writes one queued MessageLog row per
// recipient and publishes one MessageJob per recipient onto the message.send
// queue, returning immediately with the job id + SSE URL. The worker performs the
// actual gateway send asynchronously and reports progress over SSE.
package sendmessage

import (
	"context"
	"fmt"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Campaigns   contracts.CampaignRepo
	MessageLogs contracts.MessageLogRepo
	Queue       contracts.MessageQueue
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	jobID := in.JobID
	if jobID == "" {
		jobID = fmt.Sprintf("msg_%d", time.Now().UnixMilli())
	}

	channel := models.NormalizeChannel(in.Channel)
	provider := models.NormalizeProvider(in.Provider, channel)

	// Resolve the per-channel content shape + preview, validating up front so a
	// bad payload never reaches the queue.
	var contentType, preview string
	switch channel {
	case models.ChannelRCS:
		if in.RCS == nil {
			return Output{}, ErrInvalidRCS
		}
		if reason := in.RCS.Validate(); reason != "" {
			return Output{}, fmt.Errorf("%w: %s", ErrInvalidRCS, reason)
		}
		contentType = string(in.RCS.ContentType)
		preview = in.RCS.PreviewSummary()
	case models.ChannelSMS:
		if in.Text == "" {
			return Output{}, ErrEmptyText
		}
		contentType = "text"
		preview = in.Text
	default:
		return Output{}, ErrInvalidChannel
	}

	total := len(in.Recipients)

	now := time.Now()
	campaign := &models.Campaign{
		UserID:        in.UserID,
		OfficeID:      in.OfficeID,
		Channel:       channel.String(),
		Provider:      provider.String(),
		SenderAddress: in.Sender,
		Subject:       "",
		Body:          in.Text,
		Mode:          "bulk",
		JobID:         jobID,
		Total:         total,
		Status:        "queued",
		QueuedAt:      &now,
	}
	if err := uc.Campaigns.Create(ctx, campaign); err != nil {
		return Output{}, fmt.Errorf("create campaign: %w", err)
	}

	// One queued MessageLog row + one published job per recipient.
	for _, phone := range in.Recipients {
		if phone == "" {
			continue
		}
		log := &models.MessageLog{
			CampaignID:  campaign.ID,
			UserID:      in.UserID,
			OfficeID:    in.OfficeID,
			Channel:     channel.String(),
			Provider:    provider.String(),
			ToAddress:   phone,
			Sender:      in.Sender,
			ContentType: contentType,
			Preview:     preview,
			Status:      models.MsgStatusQueued,
		}
		if err := uc.MessageLogs.Create(ctx, log); err != nil {
			continue
		}

		_ = uc.Queue.PublishMessage(ctx, contracts.MessageJob{
			JobID:        jobID,
			CampaignID:   campaign.ID,
			MessageLogID: log.ID,
			UserID:       in.UserID,
			Channel:      channel.String(),
			Provider:     provider.String(),
			To:           phone,
			Sender:       in.Sender,
			ContentType:  contentType,
			Text:         in.Text,
			RCS:          in.RCS,
			CreatedAt:    time.Now(),
			MaxRetries:   2,
		})
	}

	return Output{
		JobID:      jobID,
		Total:      total,
		SSEURL:     fmt.Sprintf("/api/v1/send-email/stream/%s?total=%d", jobID, total),
		CampaignID: campaign.ID,
	}, nil
}
