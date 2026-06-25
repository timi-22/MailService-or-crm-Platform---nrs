// Package rabbitmq is the thin wrapper over the raw amqp091 connection. It is the
// seam where the generic transport gains the one app-shaped method the dispatch
// use-case needs — Publish(ctx, contracts.EmailJob) — mapping the business job
// onto the connection package's wire envelope. Mirrors the redis Cache wrapper:
// the raw *connection.Client is embedded, so its native API stays promoted while
// the business-port method lives here.
package rabbitmq

import (
	"context"
	"encoding/json"
	"time"

	sendcontracts "email-service-app/business/send/_shared/contracts"
	ext "email-service-app/infrastructure/queue/rabbitmq/connection"
)

// Bus embeds the raw queue client and adapts the send feature's publish ports.
type Bus struct {
	*ext.Client
}

// Compile-time proof the wrapper satisfies the business-owned publish ports — the
// email queue and the SMS/RCS message queue.
var (
	_ sendcontracts.EmailQueue   = (*Bus)(nil)
	_ sendcontracts.MessageQueue = (*Bus)(nil)
)

// Wrap adopts an already-opened queue client.
func Wrap(c *ext.Client) *Bus { return &Bus{Client: c} }

// Publish maps the domain-shaped job onto the wire envelope and enqueues it for
// immediate delivery.
func (b *Bus) Publish(ctx context.Context, job sendcontracts.EmailJob) error {
	return b.Client.PublishEmailJob(ctx, toWireEmailJob(job))
}

// PublishWithDelay enqueues a job for first delivery after `delay` — the scheduled-
// send path. The broker holds it on a TTL queue and dead-letters it back to the main
// queue when the delay elapses; a delay <= 0 degrades to an immediate publish.
func (b *Bus) PublishWithDelay(ctx context.Context, job sendcontracts.EmailJob, delay time.Duration) error {
	wire := toWireEmailJob(job)
	if delay <= 0 {
		return b.Client.PublishEmailJob(ctx, wire)
	}
	return b.Client.PublishEmailJobWithDelay(ctx, wire, delay)
}

// toWireEmailJob projects the domain-shaped job onto the connection package's wire
// envelope. Shared by Publish and PublishWithDelay so the two never drift.
func toWireEmailJob(job sendcontracts.EmailJob) *ext.EmailJob {
	wire := &ext.EmailJob{
		JobID:         job.JobID,
		CampaignID:    job.CampaignID,
		EmailLogID:    job.EmailLogID,
		ToEmail:       job.ToEmail,
		RecipientID:   job.RecipientID,
		RecipientType: job.RecipientType,
		FromEmail:     job.FromEmail,
		FromName:      job.FromName,
		ReplyTo:       job.ReplyTo,
		Subject:       job.Subject,
		HTMLBody:      job.HTMLBody,
		Provider:      job.Provider,
		SMTPServer:    job.SMTPServer,
		SMTPPort:      job.SMTPPort,
		SMTPUsername:  job.SMTPUsername,
		SMTPPassword:  job.SMTPPassword,
		TLSMode:       job.TLSMode,
		RetryCount:    job.RetryCount,
		MaxRetries:    job.MaxRetries,
		CreatedAt:     job.CreatedAt,
	}
	if len(job.Attachments) > 0 {
		wire.Attachments = make([]ext.AttachmentRef, len(job.Attachments))
		for i, a := range job.Attachments {
			wire.Attachments[i] = ext.AttachmentRef{
				FileID:    a.FileID,
				Bucket:    a.Bucket,
				ObjectKey: a.ObjectKey,
				FileName:  a.FileName,
				Size:      a.Size,
			}
		}
	}
	return wire
}

// PublishMessage maps the domain-shaped SMS/RCS job onto the message-queue wire
// envelope and enqueues it. The typed RCS payload is marshalled to raw JSON so the
// connection wire layer stays free of the domain models.
func (b *Bus) PublishMessage(ctx context.Context, job sendcontracts.MessageJob) error {
	wire := &ext.MessageJob{
		JobID:        job.JobID,
		CampaignID:   job.CampaignID,
		MessageLogID: job.MessageLogID,
		UserID:       job.UserID,
		Channel:      job.Channel,
		Provider:     job.Provider,
		To:           job.To,
		Sender:       job.Sender,
		ContentType:  job.ContentType,
		Text:         job.Text,
		RetryCount:   job.RetryCount,
		MaxRetries:   job.MaxRetries,
		CreatedAt:    job.CreatedAt,
	}
	if job.RCS != nil {
		raw, err := json.Marshal(job.RCS)
		if err != nil {
			return err
		}
		wire.RCS = raw
	}
	return b.Client.PublishMessageJob(ctx, wire)
}
