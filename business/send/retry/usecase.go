package retry

import (
	"context"
	"fmt"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

// UseCase re-queues one failed log row. It owns every port it needs: the two retry
// repos (load + reset), the campaign finder (to resolve the sender credential the
// row was sent through), the sender repo, the attachment repo + tracker (to rebuild
// the email job faithfully) and both publish queues.
type UseCase struct {
	EmailLogs   contracts.EmailLogRetryRepo
	Messages    contracts.MessageLogRetryRepo
	Campaigns   contracts.CampaignFinder
	Senders     contracts.SenderRepo
	Directory   contracts.SenderDirectory
	Attachments contracts.AttachmentRepo
	Tracker     contracts.Tracker
	Queue       contracts.EmailQueue
	MsgQueue    contracts.MessageQueue
}

// Execute routes to the email or message path by channel. Email is the default;
// only sms/rcs go through message_logs.
func (uc UseCase) Execute(ctx context.Context, in Input) error {
	switch models.NormalizeChannel(in.Channel) {
	case models.ChannelSMS, models.ChannelRCS:
		return uc.retryMessage(ctx, in.LogID)
	default:
		return uc.retryEmail(ctx, in.LogID)
	}
}

// retryEmail rebuilds the recipient's EmailJob from the stored log row, re-injects
// tracking (the stored body is the un-tracked template), re-publishes it, then flips
// the row back to "queued". The publish happens BEFORE the reset so a broker outage
// leaves the row FAILED (still retryable) rather than stranded in "queued".
func (uc UseCase) retryEmail(ctx context.Context, id string) error {
	log, err := uc.EmailLogs.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if log.Status != models.EmailStatusFailed {
		return contracts.ErrNotFailed
	}

	// Resolve the credential the row was sent through (the campaign carries the
	// smtp_credentials id) for the SSE job id + server config. A missing campaign is
	// tolerated (zero value). Fall back to the default email sender when the campaign
	// names none or it no longer resolves — mock sending is gone, so an unresolved
	// credential makes the retry fail honestly at the worker rather than fake a send.
	camp, _ := uc.Campaigns.FindByID(ctx, log.CampaignID)
	var cred *models.SmtpCredential
	if camp.SenderID != "" {
		cred, _ = uc.Senders.FindBySenderID(ctx, camp.SenderID)
	}
	if (cred == nil || cred.MailServer == "") && uc.Directory != nil {
		if snd, derr := uc.Directory.DefaultEmailSender(ctx); derr == nil && snd.CredentialID != "" {
			if c, _ := uc.Senders.FindBySenderID(ctx, snd.CredentialID); c != nil && c.MailServer != "" {
				cred = c
			}
		}
	}

	// The log only carries a has_attachment flag, so re-resolve the refs from the
	// campaign to send the retry WITH its attachments.
	var attachRefs []contracts.EmailAttachment
	if log.HasAttachment {
		atts, _ := uc.Attachments.FindByCampaign(ctx, log.CampaignID)
		for _, att := range atts {
			attachRefs = append(attachRefs, toRef(att))
		}
	}

	body := log.Body
	if uc.Tracker != nil {
		body = uc.Tracker.InjectTracking(log.Body, log.ID)
	}

	job := contracts.EmailJob{
		JobID:         jobID(camp.JobID),
		CampaignID:    log.CampaignID,
		EmailLogID:    log.ID,
		ToEmail:       log.ToAddress,
		RecipientID:   log.SerialNumber,
		RecipientType: models.RecipientTaxpayer,
		FromEmail:     log.FromAddress,
		ReplyTo:       log.ReplyTo,
		Subject:       log.Subject,
		HTMLBody:      body,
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

	if err := uc.Queue.Publish(ctx, job); err != nil {
		return err
	}
	return uc.EmailLogs.ResetForRetry(ctx, log.ID)
}

// retryMessage rebuilds the recipient's MessageJob from the stored log row and
// re-publishes it. The stored Preview is the SMS body (and the RCS text fallback);
// the original rich RCS payload is not persisted, so a retried RCS row sends its
// text bubble — acceptable as RCS is not an active provider.
func (uc UseCase) retryMessage(ctx context.Context, id string) error {
	log, err := uc.Messages.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if log.Status != models.MsgStatusFailed {
		return contracts.ErrNotFailed
	}

	camp, _ := uc.Campaigns.FindByID(ctx, log.CampaignID)

	if err := uc.MsgQueue.PublishMessage(ctx, contracts.MessageJob{
		JobID:        jobID(camp.JobID),
		CampaignID:   log.CampaignID,
		MessageLogID: log.ID,
		UserID:       log.UserID,
		Channel:      log.Channel,
		Provider:     log.Provider,
		To:           log.ToAddress,
		Sender:       log.Sender,
		ContentType:  log.ContentType,
		Text:         log.Preview,
		CreatedAt:    time.Now(),
		MaxRetries:   2,
	}); err != nil {
		return err
	}
	return uc.Messages.ResetForRetry(ctx, log.ID)
}

// jobID reuses the parent campaign's job id (the SSE stream key) when known, else
// mints a standalone one so the worker's progress/SSE publish never keys on "".
func jobID(campaignJobID string) string {
	if campaignJobID != "" {
		return campaignJobID
	}
	return fmt.Sprintf("retry_%d", time.Now().UnixMilli())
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
