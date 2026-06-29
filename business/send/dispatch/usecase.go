// Package dispatch is the fan-out use-case behind POST /api/v1/send-email/dispatch.
// It is the producer half of the send pipeline: it creates the Campaign, resolves any
// attachment refs, writes one queued EmailLog row per recipient (the composer's final
// subject/body, tracking-injected) and publishes one EmailJob per recipient to the
// queue. It returns immediately with the job id + SSE URL; the worker performs the
// actual SMTP send asynchronously and reports progress over SSE. A send may be
// scheduled: when ScheduledAt is in the future the jobs are published with a broker
// delay so first delivery happens then.
package dispatch

import (
	"context"
	"fmt"
	"strings"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

// MaxScheduleDelay caps how far ahead a send may be scheduled. The broker holds a
// delayed job on a per-delay TTL queue whose x-message-ttl is a 32-bit-millisecond
// value (ceiling ≈ 24.8 days); 14 days stays comfortably under that with headroom.
const MaxScheduleDelay = 14 * 24 * time.Hour

// dispatchBatchSize is the chunk in which recipients are written to the DB and
// queued (README §2). Processing the audience one batch at a time bounds peak memory
// to a single batch of log rows + jobs, so a send with no cap on recipient count
// never materialises the whole audience at once.
const dispatchBatchSize = 20000

type UseCase struct {
	Senders     contracts.SenderRepo
	Directory   contracts.SenderDirectory
	Campaigns   contracts.CampaignRepo
	Attachments contracts.AttachmentRepo
	EmailLogs   contracts.EmailLogRepo
	Queue       contracts.EmailQueue
	Tracker     contracts.Tracker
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
	recipients := make([]Recipient, 0, len(in.Recipients))
	for _, r := range in.Recipients {
		if strings.TrimSpace(r.Email) != "" {
			recipients = append(recipients, r)
		}
	}
	total := len(recipients)

	// Resolve the SMTP credential to send through. The compose picker names a
	// senders-directory id (senders.id); its credential_id points at the
	// smtp_credentials row that holds the real server config. When no sender is
	// named (or it no longer resolves), fall back to the default email sender.
	// A send with no resolvable SMTP server is a hard error — mock sending is gone,
	// so we refuse rather than fabricate a delivery.
	cred, rerr := uc.resolveCredential(ctx, in.SenderID)
	if rerr != nil {
		return Output{}, rerr
	}

	now := time.Now()
	campaign := &models.Campaign{
		UserID:        in.UserID,
		SenderAddress: in.SenderAddress,
		ReplyTo:       replyTo,
		Tag:           in.Tag,
		Subject:       in.Subject,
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

	// Recipients are written to the DB and queued in batches of dispatchBatchSize: for
	// each chunk we bulk-insert the queued EmailLog rows, then publish one job per row.
	// The composer's final subject/body are stored verbatim on every log (the exact
	// message sent) and once on the campaign; only the per-recipient tracking injection
	// differs. A chunk whose bulk insert fails is skipped so the rest still ship.
	for start := 0; start < total; start += dispatchBatchSize {
		end := start + dispatchBatchSize
		if end > total {
			end = total
		}
		chunk := recipients[start:end]

		sentAt := time.Now()
		logs := make([]*models.EmailLog, len(chunk))
		for i, r := range chunk {
			logs[i] = &models.EmailLog{
				CampaignID:    campaign.ID,
				UserID:        in.UserID,
				FromAddress:   in.SenderAddress,
				ReplyTo:       replyTo,
				ToAddress:     strings.TrimSpace(r.Email),
				SerialNumber:  r.Serial,
				Tag:           in.Tag,
				Subject:       in.Subject,
				Body:          in.Body,
				HasAttachment: hasAttachment,
				Status:        models.EmailStatusQueued,
				SentAt:        &sentAt,
			}
		}
		if err := uc.EmailLogs.CreateBatch(ctx, logs); err != nil {
			continue
		}

		for i, r := range chunk {
			logRow := logs[i]

			// Inject tracking AFTER the row exists so we have its real id.
			trackedBody := in.Body
			if uc.Tracker != nil {
				trackedBody = uc.Tracker.InjectTracking(in.Body, logRow.ID)
			}

			job := contracts.EmailJob{
				JobID:         jobID,
				CampaignID:    campaign.ID,
				EmailLogID:    logRow.ID,
				ToEmail:       logRow.ToAddress,
				RecipientID:   r.Serial,
				RecipientType: models.RecipientTaxpayer,
				FromEmail:     in.SenderAddress,
				ReplyTo:       replyTo,
				Subject:       in.Subject,
				HTMLBody:      trackedBody,
				Attachments:   attachRefs,
				CreatedAt:     time.Now(),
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

			// Scheduled sends ride a broker delay so first delivery happens at
			// ScheduledAt; immediate sends publish straight onto the main queue.
			if scheduled {
				_ = uc.Queue.PublishWithDelay(ctx, job, scheduleDelay)
			} else {
				_ = uc.Queue.Publish(ctx, job)
			}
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

// resolveCredential turns the dispatch's sender selection into the SMTP credential
// to send through. It first tries the named directory sender, then the default
// email sender; either path must yield a credential with a non-empty mail server.
// A nil/serverless result is a hard error — there is no mock fallback.
func (uc UseCase) resolveCredential(ctx context.Context, senderID string) (*models.SmtpCredential, error) {
	if cred := uc.credentialFor(ctx, senderID); cred != nil {
		return cred, nil
	}
	if uc.Directory != nil {
		if snd, err := uc.Directory.DefaultEmailSender(ctx); err == nil {
			if cred := uc.credentialBehind(ctx, snd); cred != nil {
				return cred, nil
			}
		}
	}
	return nil, fmt.Errorf("no email sender with a configured SMTP server is available")
}

// credentialFor resolves the credential behind a named directory sender id, or nil
// when the id is blank / unknown / unlinked / serverless.
func (uc UseCase) credentialFor(ctx context.Context, senderID string) *models.SmtpCredential {
	if senderID == "" || uc.Directory == nil {
		return nil
	}
	snd, err := uc.Directory.Get(ctx, senderID)
	if err != nil {
		return nil
	}
	return uc.credentialBehind(ctx, snd)
}

// credentialBehind loads the SMTP credential a directory row points at, returning
// nil unless it exists and carries a mail server.
func (uc UseCase) credentialBehind(ctx context.Context, snd models.Sender) *models.SmtpCredential {
	if snd.CredentialID == "" {
		return nil
	}
	cred, _ := uc.Senders.FindBySenderID(ctx, snd.CredentialID)
	if cred == nil || cred.MailServer == "" {
		return nil
	}
	return cred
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
