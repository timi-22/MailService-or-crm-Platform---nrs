// Package dispatch is the fan-out use-case behind POST /api/v1/send-email/dispatch.
// It is the producer half of the send pipeline: it creates the Campaign, resolves
// any attachment refs, writes one queued EmailLog row per recipient (after merge-
// param substitution and tracking injection) and publishes one EmailJob per
// recipient to the queue. It returns immediately with the job id + SSE URL; the
// worker performs the actual SMTP send asynchronously and reports progress over SSE.
package dispatch

import (
	"context"
	"fmt"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Senders     contracts.SenderRepo
	Campaigns   contracts.CampaignRepo
	Attachments contracts.AttachmentRepo
	EmailLogs   contracts.EmailLogRepo
	Queue       contracts.EmailQueue
	Tracker     contracts.Tracker
	Contacts    contracts.RecentlyContactedRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	jobID := in.JobID
	if jobID == "" {
		jobID = fmt.Sprintf("job_%d", time.Now().UnixMilli())
	}
	total := len(in.Recipients)

	mode := in.Mode
	if mode == "" {
		mode = "single"
	}
	replyTo := in.ReplyTo
	if replyTo == "" {
		replyTo = in.SenderAddress
	}

	// Resolve SMTP credential (nil in dev/mock mode — the worker tolerates that).
	var cred *models.SmtpCredential
	if in.SenderID != "" {
		cred, _ = uc.Senders.FindBySenderID(ctx, in.SenderID)
	}

	now := time.Now()
	campaign := &models.Campaign{
		UserID:        in.UserID,
		OfficeID:      in.OfficeID,
		SenderAddress: in.SenderAddress,
		ReplyTo:       replyTo,
		Subject:       in.Subject,
		Body:          in.Body,
		Mode:          mode,
		JobID:         jobID,
		Total:         total,
		Status:        "queued",
		QueuedAt:      &now,
	}
	if cred != nil {
		campaign.SenderID = cred.ID
	}
	if err := uc.Campaigns.Create(ctx, campaign); err != nil {
		return Output{}, fmt.Errorf("create campaign: %w", err)
	}

	// Resolve attachment refs: prefer rows already linked to the id; otherwise
	// adopt a pre-uploaded attachment by linking it to this campaign.
	var attachRefs []contracts.EmailAttachment
	for _, attID := range in.AttachmentIDs {
		atts, _ := uc.Attachments.FindByCampaign(ctx, attID)
		if len(atts) == 0 {
			att, err := uc.Attachments.FindByID(ctx, attID)
			if err == nil {
				_ = uc.Attachments.LinkToCampaign(ctx, att.ID, campaign.ID)
				attachRefs = append(attachRefs, toRef(att))
			}
			continue
		}
		for _, att := range atts {
			attachRefs = append(attachRefs, toRef(att))
		}
	}
	hasAttachment := len(attachRefs) > 0
	if hasAttachment {
		_ = uc.Campaigns.SetHasAttachment(ctx, campaign.ID, true)
	}

	// One queued EmailLog row + one published job per recipient.
	for i, r := range in.Recipients {
		toEmail, _ := r["email"].(string)
		if toEmail == "" {
			continue
		}

		recipSubj, _ := r["subject"].(string)
		recipBody, _ := r["body"].(string)
		if recipSubj == "" {
			recipSubj = in.Subject
		}
		if recipBody == "" {
			recipBody = in.Body
		}

		// Flatten a nested "params" map so applyParams can find @1stparam etc.
		if nested, ok := r["params"].(map[string]interface{}); ok {
			for k, v := range nested {
				if _, exists := r[k]; !exists {
					r[k] = v
				}
			}
		}

		subj := applyParams(recipSubj, r)
		body := applyParams(recipBody, r)

		logRow := &models.EmailLog{
			CampaignID:    campaign.ID,
			UserID:        in.UserID,
			OfficeID:      in.OfficeID,
			FromAddress:   in.SenderAddress,
			ReplyTo:       replyTo,
			ToAddress:     toEmail,
			Subject:       subj,
			HasAttachment: hasAttachment,
			Status:        "queued",
		}
		sentAt := time.Now()
		logRow.SentAt = &sentAt
		if err := uc.EmailLogs.Create(ctx, logRow); err != nil {
			continue
		}

		// Maintain the recently_contacted aggregate in lock-step with email_logs:
		// one upsert per recipient that actually got a log row. The TIN rides in
		// the recipient's positional merge params (params->>'2ndparam'); nil when
		// absent. Best-effort — a failure here must never abort the send.
		if uc.Contacts != nil {
			var taxID *string
			if t, ok := r["2ndparam"].(string); ok && t != "" {
				taxID = &t
			}
			_ = uc.Contacts.Touch(ctx, in.UserID, in.OfficeID, toEmail, taxID)
		}

		// Inject tracking AFTER the log row exists so we have its real id.
		trackedBody := body
		if uc.Tracker != nil {
			trackedBody = uc.Tracker.InjectTracking(body, logRow.ID)
		}

		job := contracts.EmailJob{
			JobID:       jobID,
			CampaignID:  campaign.ID,
			EmailLogID:  logRow.ID,
			ToEmail:     toEmail,
			FromEmail:   in.SenderAddress,
			ReplyTo:     replyTo,
			Subject:     subj,
			HTMLBody:    trackedBody,
			Attachments: attachRefs,
			CreatedAt:   time.Now(),
			RetryCount:  i, // legacy seeds index here; the worker resets it on first attempt
			MaxRetries:  2,
		}
		if cred != nil {
			job.FromName = cred.SenderName
			job.SMTPServer = cred.MailServer
			job.SMTPPort = cred.Port
			job.SMTPUsername = cred.Username
			job.SMTPPassword = cred.Password
			job.TLSMode = cred.TLSMode
		}

		_ = uc.Queue.Publish(ctx, job)
	}

	if cred != nil {
		go uc.Senders.IncrementSentCount(context.Background(), cred.ID) //nolint:errcheck
	}

	return Output{
		JobID:  jobID,
		Total:  total,
		SSEURL: fmt.Sprintf("/api/v1/send-email/stream/%s?total=%d", jobID, total),
	}, nil
}

// toRef projects a stored attachment onto the queue-job reference carried to the
// worker (which fetches the bytes from object storage at send time).
func toRef(att models.Attachment) contracts.EmailAttachment {
	return contracts.EmailAttachment{
		FileID:    att.ID,
		Bucket:    att.Bucket,
		ObjectKey: att.ObjectKey,
		FileName:  att.FileName,
		Size:      att.FileSize,
	}
}
