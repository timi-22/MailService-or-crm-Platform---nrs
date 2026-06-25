// Package dispatch is the fan-out use-case behind POST /api/v1/send-email/dispatch.
// It is the producer half of the send pipeline: it creates the Campaign, resolves
// any attachment refs, writes one queued EmailLog row per recipient (the subject and
// body personalised from that recipient's taxpayer fields, then tracking-injected)
// and publishes one EmailJob per recipient to the queue. It returns immediately with
// the job id + SSE URL; the worker performs the actual SMTP send asynchronously and
// reports progress over SSE. A send may be scheduled: when ScheduledAt is in the
// future the jobs are published with a broker delay so first delivery happens then.
package dispatch

import (
	"context"
	"fmt"
	"strings"
	"time"

	"email-service-app/business/_cores/mergevars"
	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

// MaxScheduleDelay caps how far ahead a send may be scheduled. The broker holds a
// delayed job on a per-delay TTL queue whose x-message-ttl is a 32-bit-millisecond
// value (ceiling ≈ 24.8 days); 14 days stays comfortably under that with headroom.
const MaxScheduleDelay = 14 * 24 * time.Hour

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

	mode := in.Mode
	if mode == "" {
		mode = "single"
	}
	replyTo := in.ReplyTo
	if replyTo == "" {
		replyTo = in.SenderAddress
	}
	recipientType := in.RecipientType
	if recipientType == "" {
		recipientType = models.RecipientTaxpayer
	}

	// Resolve the schedule delay up front so an out-of-range schedule fails the whole
	// dispatch before any campaign / log rows are written.
	var scheduleDelay time.Duration
	if in.ScheduledAt != nil {
		if d := time.Until(*in.ScheduledAt); d > 0 {
			if d > MaxScheduleDelay {
				return Output{}, fmt.Errorf("scheduled_at is too far in the future (max %s)", MaxScheduleDelay)
			}
			scheduleDelay = d
		}
	}
	scheduled := scheduleDelay > 0

	// Keep only recipients with a real address: campaign.Total must equal the number
	// of jobs actually published, or AdvanceProgress never reaches "done".
	recipients := make([]models.Taxpayer, 0, len(in.Recipients))
	for _, tp := range in.Recipients {
		if strings.TrimSpace(tp.Email) != "" {
			recipients = append(recipients, tp)
		}
	}
	total := len(recipients)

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
		Subject:       in.Subject, // the pre-merge TEMPLATE; the per-recipient merge lives on each log
		Body:          in.Body,
		Mode:          mode,
		JobID:         jobID,
		Total:         total,
		Status:        "queued",
		QueuedAt:      &now,
	}
	if scheduled {
		campaign.ScheduledAt = in.ScheduledAt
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

	// One queued EmailLog row + one published job per recipient. The subject and body
	// are personalised from this taxpayer's fields via the shared mergevars registry,
	// so the @name / @taxid / @office … tokens resolve identically to what the preview
	// advertised. The personalised body is stored on the log (the exact message sent)
	// and the template stays on the campaign.
	for _, tp := range recipients {
		toEmail := strings.TrimSpace(tp.Email)

		subj := mergevars.Apply(in.Subject, tp)
		body := mergevars.Apply(in.Body, tp)

		logRow := &models.EmailLog{
			CampaignID:    campaign.ID,
			UserID:        in.UserID,
			OfficeID:      in.OfficeID,
			FromAddress:   in.SenderAddress,
			ReplyTo:       replyTo,
			ToAddress:     toEmail,
			Subject:       subj,
			Body:          body,
			HasAttachment: hasAttachment,
			Status:        models.EmailStatusQueued,
		}
		sentAt := time.Now()
		logRow.SentAt = &sentAt
		if err := uc.EmailLogs.Create(ctx, logRow); err != nil {
			continue
		}

		// Maintain the recently_contacted aggregate in lock-step with email_logs: one
		// upsert per recipient that actually got a log row. The tax ID rides along so
		// the contact card links back to the taxpayer. Best-effort — a failure here
		// must never abort the send.
		if uc.Contacts != nil {
			var taxID *string
			if t := strings.TrimSpace(tp.TaxpayerID); t != "" {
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
			JobID:         jobID,
			CampaignID:    campaign.ID,
			EmailLogID:    logRow.ID,
			ToEmail:       toEmail,
			RecipientID:   tp.TaxpayerID,
			RecipientType: recipientType,
			FromEmail:     in.SenderAddress,
			ReplyTo:       replyTo,
			Subject:       subj,
			HTMLBody:      trackedBody,
			Attachments:   attachRefs,
			CreatedAt:     time.Now(),
			RetryCount:    0,
			MaxRetries:    2,
		}
		if cred != nil {
			job.FromName = cred.SenderName
			job.SMTPServer = cred.MailServer
			job.SMTPPort = cred.Port
			job.SMTPUsername = cred.Username
			job.SMTPPassword = cred.Password
			job.TLSMode = cred.TLSMode
		}

		// Scheduled sends ride a broker delay so first delivery happens at ScheduledAt;
		// immediate sends publish straight onto the main queue.
		if scheduled {
			_ = uc.Queue.PublishWithDelay(ctx, job, scheduleDelay)
		} else {
			_ = uc.Queue.Publish(ctx, job)
		}
	}

	if cred != nil {
		go uc.Senders.IncrementSentCount(context.Background(), cred.ID) //nolint:errcheck
	}

	return Output{
		JobID:       jobID,
		Total:       total,
		SSEURL:      fmt.Sprintf("/api/v1/send-email/stream/%s?total=%d", jobID, total),
		Scheduled:   scheduled,
		ScheduledAt: in.ScheduledAt,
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
