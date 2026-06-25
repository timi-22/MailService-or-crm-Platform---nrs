// Package consumer is the multi-channel delivery runtime's composition root —
// the consumer half of the send pipeline whose producer half is the dispatch
// use-case. It is extracted into an importable package so it can be launched from
// more than one main: the dedicated runtime/worker command and the repo-root
// main.go (`go run main.go`) both call Run(). It opens the same concrete adapters
// the api runtime does (Postgres, Redis, RabbitMQ, MinIO, the SMTP / Mailgun / SMS
// / RCS senders) and drives them from message loops instead of an HTTP router.
//
// Two independent consumers run side by side, each on its own queue client so
// their consume/reconnect loops never interfere:
//
//   - email.send  → EmailJob  → SMTP (per-user creds) or Mailgun (org HTTP gateway)
//   - message.send → MessageJob → SMS / RCS gateways, selected from a Sender registry
//
// Per job, each consumer: sends via the chosen transport (or a deterministic mock
// when that transport is unconfigured), retries transient failures with a
// broker-side backoff, records the outcome on the EmailLog / MessageLog row,
// advances the shared Campaign progress, and publishes an SSE event (a terminal
// "done" on completion).
//
// Rate limiting: two global token buckets — email (SMTP_RATE_LIMIT_PER_MINUTE,
// default 80) and message (SMS_RATE_LIMIT_PER_MINUTE, default 120). Cleanup: every
// hour, "done" campaigns older than 72h are purged (their logs are retained).
//
// Run installs its own SIGINT/SIGTERM handler and blocks until one arrives, then
// cancels the consumer context and drains in-flight sends — so in the combined
// main.go pipeline it is started on a goroutine (`go consumer.Run()`) and shuts down
// alongside the HTTP server when the shared signal fires.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	domain "email-service-app/business/_cores/models"
	rconn "email-service-app/infrastructure/cache/redis/connection"
	"email-service-app/infrastructure/config"
	pgconn "email-service-app/infrastructure/database/postgres/connection"
	"email-service-app/infrastructure/database/postgres/repositories"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/internal_services/mailgun"
	"email-service-app/infrastructure/internal_services/messaging"
	"email-service-app/infrastructure/internal_services/rcs"
	"email-service-app/infrastructure/internal_services/sms"
	"email-service-app/infrastructure/internal_services/smtp"
	"email-service-app/infrastructure/internal_services/sse"
	"email-service-app/infrastructure/internal_services/taxpayersync"
	qconn "email-service-app/infrastructure/queue/rabbitmq/connection"
	sconn "email-service-app/infrastructure/storage/objstore/connection"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Run boots both delivery consumers and blocks until an interrupt/SIGTERM triggers
// a graceful drain. It is the single entrypoint shared by the runtime/worker command
// and the repo-root main.go.
func Run() {
	_ = godotenv.Load()

	// ── Logger ────────────────────────────────────────────────────────────────
	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	defer appLogger.Sync() //nolint:errcheck
	logger := appLogger.Logger

	// ── Config ────────────────────────────────────────────────────────────────
	config.Setup(logger)
	cfg := config.GetConfig()

	// ── Connections (same adapters the api runtime opens) ─────────────────────
	gormDB, err := pgconn.Open(cfg)
	if err != nil {
		logger.Fatal("postgres connect failed", zap.Error(err))
	}

	redisClient, err := rconn.Open(cfg)
	if err != nil {
		logger.Fatal("redis connect failed", zap.Error(err))
	}

	// Two independent queue clients so the email and message consumers each own
	// their connection/channel and reconnect loop (no shared-channel contention).
	queue, err := qconn.Open(cfg)
	if err != nil {
		logger.Fatal("rabbitmq connect failed", zap.Error(err))
	}
	defer queue.Close()

	messageQueue, err := qconn.Open(cfg)
	if err != nil {
		logger.Fatal("rabbitmq (message) connect failed", zap.Error(err))
	}
	defer messageQueue.Close()

	store, err := sconn.Open(cfg)
	if err != nil {
		logger.Fatal("minio connect failed", zap.Error(err))
	}

	// Repos (worker-side methods) + the channel senders + the SSE publisher.
	emailLogs := repositories.NewEmailLogRepo(gormDB)
	deliverability := repositories.NewEmailDeliverabilityRepo(gormDB)
	messageLogs := repositories.NewMessageLogRepo(gormDB)
	campaigns := repositories.NewCampaignRepo(gormDB)
	smtpSvc := smtp.New(logger)
	mailgunSvc := mailgun.New(cfg.Mailgun, logger)
	sseSvc := sse.New(redisClient, logger)

	// Sender registry for the non-email channels — a new transport slots in by
	// registering an adapter, no worker branch.
	msgRegistry := messaging.NewRegistry()
	msgRegistry.Register(sms.New(cfg.SMS, logger))
	msgRegistry.Register(rcs.New(cfg.RCS, logger))

	// ── Rate limiters — global token buckets, refilled to N/min ───────────────
	emailRate := cfg.SMTP.RateLimitPerMinute
	if emailRate <= 0 {
		emailRate = 80
	}
	emailTokens := newTokenBucket(emailRate)

	messageRate := cfg.SMS.RateLimitPerMinute
	if messageRate <= 0 {
		messageRate = 120
	}
	messageTokens := newTokenBucket(messageRate)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Worker pool — one goroutine per logical CPU, per consumer, all sharing the
	// respective rate limiter.
	workerCount := runtime.GOMAXPROCS(0)
	logger.Info("multi-channel worker started",
		zap.Int("workers_per_consumer", workerCount),
		zap.Int("email_rate_per_min", emailRate),
		zap.Int("message_rate_per_min", messageRate),
	)

	// ── Email consumer (email.send → SMTP / Mailgun) ──────────────────────────
	go superviseConsumer(ctx, "email", workerCount,
		queue.Consume, queue.Reconnect, emailTokens,
		func(d amqp.Delivery) {
			processDelivery(ctx, d, queue, store, emailLogs, deliverability, campaigns, sseSvc, smtpSvc, mailgunSvc, logger)
		}, logger)

	// ── Message consumer (message.send → SMS / RCS) ───────────────────────────
	go superviseConsumer(ctx, "message", workerCount,
		messageQueue.ConsumeMessages, messageQueue.Reconnect, messageTokens,
		func(d amqp.Delivery) {
			processMessageDelivery(ctx, d, messageQueue, msgRegistry, messageLogs, campaigns, sseSvc, logger)
		}, logger)

	// ── 72-hour cleanup — purge old completed campaigns (NOT their logs) ───────
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-72 * time.Hour)
				n, err := campaigns.DeleteCompletedBefore(ctx, cutoff)
				if err != nil {
					logger.Warn("72h cleanup failed", zap.Error(err))
					continue
				}
				if n > 0 {
					logger.Info("72h cleanup: deleted old campaigns", zap.Int64("count", n))
				}
			}
		}
	}()

	// ── Taxpayer-cache sync (cron) ────────────────────────────────────────────
	// Two scheduled jobs keep the local taxpayer cache fresh from the external
	// firs_* sources: a nightly office/state name refresh (firs_idm) and an
	// every-2h taxpayer-roll upsert (firs_registration). Both are best-effort — a
	// source that did not open simply no-ops its job, so the worker keeps serving the
	// senders even where the firs_* DBs are absent (e.g. local dev). Gated on
	// SYNC_CRON_ENABLED; schedules come from cfg.Cron (6-field exprs, WithSeconds).
	if cfg.Cron.Enabled {
		registry, regErrs := pgconn.OpenRegistry(cfg)
		for key, e := range regErrs {
			logger.Warn("external data source unavailable — its sync will no-op",
				zap.String("source", key), zap.Error(e))
		}
		defer registry.Close()

		syncSvc := taxpayersync.New(registry, repositories.NewTaxpayerRepo(gormDB), logger)

		c := cron.New(cron.WithSeconds())
		if _, err := c.AddFunc(cfg.Cron.IDMNamesCron, func() {
			jobCtx, cancelJob := context.WithTimeout(ctx, 10*time.Minute)
			defer cancelJob()
			if err := syncSvc.SyncOfficeNames(jobCtx); err != nil {
				logger.Warn("idm name sync failed", zap.Error(err))
			}
		}); err != nil {
			logger.Error("invalid IDM_NAMES_CRON — job not scheduled",
				zap.String("expr", cfg.Cron.IDMNamesCron), zap.Error(err))
		}
		if _, err := c.AddFunc(cfg.Cron.TaxpayerSyncCron, func() {
			jobCtx, cancelJob := context.WithTimeout(ctx, 30*time.Minute)
			defer cancelJob()
			if err := syncSvc.SyncTaxpayers(jobCtx); err != nil {
				logger.Warn("taxpayer sync failed", zap.Error(err))
			}
		}); err != nil {
			logger.Error("invalid TAXPAYER_SYNC_CRON — job not scheduled",
				zap.String("expr", cfg.Cron.TaxpayerSyncCron), zap.Error(err))
		}
		c.Start()
		defer c.Stop()
		logger.Info("taxpayer-cache sync scheduled",
			zap.String("idm_names_cron", cfg.Cron.IDMNamesCron),
			zap.String("taxpayer_sync_cron", cfg.Cron.TaxpayerSyncCron))

		// Prime the cache once at boot (names first so the taxpayer join resolves),
		// off the main goroutine so startup isn't blocked — otherwise a fresh deploy
		// would show no taxpayers until the next cron tick (up to 2h / till 00:30).
		go func() {
			if err := syncSvc.SyncOfficeNames(ctx); err != nil {
				logger.Warn("initial idm name sync failed", zap.Error(err))
			}
			if err := syncSvc.SyncTaxpayers(ctx); err != nil {
				logger.Warn("initial taxpayer sync failed", zap.Error(err))
			}
		}()
	}

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("multi-channel worker shutting down")
	cancel()
	time.Sleep(2 * time.Second) // let in-flight sends drain
}

// newTokenBucket builds a full bucket of `rate` tokens and starts a ticker that
// refills one token every (minute / rate), so sends are paced to `rate` per minute.
func newTokenBucket(rate int) chan struct{} {
	bucket := make(chan struct{}, rate)
	for i := 0; i < rate; i++ {
		bucket <- struct{}{}
	}
	go func() {
		ticker := time.NewTicker(time.Minute / time.Duration(rate))
		defer ticker.Stop()
		for range ticker.C {
			select {
			case bucket <- struct{}{}:
			default: // bucket full — discard the refill token
			}
		}
	}()
	return bucket
}

// superviseConsumer consumes from a queue and fans deliveries out to a worker
// pool, blocking each send on a rate-limit token. If the broker connection drops
// the deliveries channel closes, the pool drains, and we Reconnect (with backoff)
// and resume — so a transient broker blip no longer silently kills the consumer.
// The email and message consumers share this loop, differing only in their consume
// / reconnect functions and per-delivery handler.
func superviseConsumer(
	ctx context.Context,
	name string,
	workerCount int,
	consume func() (<-chan amqp.Delivery, error),
	reconnect func(context.Context) error,
	tokens <-chan struct{},
	handle func(amqp.Delivery),
	logger *zap.Logger,
) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		deliveries, err := consume()
		if err != nil {
			logger.Warn("failed to start consuming — reconnecting",
				zap.String("consumer", name), zap.Error(err))
			if rerr := reconnect(ctx); rerr != nil {
				return // ctx cancelled during shutdown
			}
			continue
		}

		var wg sync.WaitGroup
		for i := 0; i < workerCount; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-ctx.Done():
						return
					case d, ok := <-deliveries:
						if !ok {
							return // broker drop or shutdown
						}
						select {
						case <-ctx.Done():
							return
						case <-tokens: // block until a send token is available
						}
						handle(d)
					}
				}
			}()
		}
		wg.Wait() // unblocks when deliveries closes (broker drop) or ctx is done

		select {
		case <-ctx.Done():
			return
		default:
		}
		logger.Warn("deliveries channel closed — attempting reconnect", zap.String("consumer", name))
		if err := reconnect(ctx); err != nil {
			return // ctx cancelled
		}
		logger.Info("reconnected — resuming consumption", zap.String("consumer", name))
	}
}

// processDelivery handles one queued EMAIL job end to end. It never panics on a bad
// payload (nack + drop), requeues a deferred job whose retry can't be re-enqueued,
// and otherwise acks once the outcome is recorded.
func processDelivery(
	ctx context.Context,
	d amqp.Delivery,
	queue *qconn.Client,
	store *sconn.Client,
	emailLogs *repositories.EmailLogRepo,
	deliverability *repositories.EmailDeliverabilityRepo,
	campaigns *repositories.CampaignRepo,
	sseSvc *sse.Service,
	smtpSvc *smtp.Service,
	mailgunSvc *mailgun.Service,
	logger *zap.Logger,
) {
	var job qconn.EmailJob
	if err := json.Unmarshal(d.Body, &job); err != nil {
		logger.Error("malformed job — discarding", zap.Error(err))
		d.Nack(false, false) //nolint:errcheck
		return
	}

	logger.Debug("processing email job",
		zap.String("job_id", job.JobID),
		zap.String("to", job.ToEmail),
		zap.String("provider", job.Provider),
		zap.Int("retry", job.RetryCount),
	)

	// ── Deliverability gate ───────────────────────────────────────────────────
	// Evaluated at REAL send time (after any schedule delay): if this address has
	// failed more than the suppress threshold, skip the send entirely, mark the log
	// FAILED with the "undeliverable count > N" reason, and still advance the campaign
	// so it can complete. A read error here is non-fatal — fall through and attempt
	// the send rather than block a deliverable address on a transient DB blip.
	if row, found, gerr := deliverability.Get(ctx, job.ToEmail); gerr == nil && found &&
		row.FailureCount > domain.DeliverabilitySuppressThreshold {
		reason := fmt.Sprintf("undeliverable count > %d", domain.DeliverabilitySuppressThreshold)
		logger.Info("address suppressed before send — recording FAILED",
			zap.String("to", job.ToEmail), zap.Int("failure_count", row.FailureCount))
		if err := emailLogs.RecordResult(ctx, job.EmailLogID, domain.EmailStatusFailed, 0, reason); err != nil {
			logger.Warn("failed to record suppressed email-log result",
				zap.String("email_log_id", job.EmailLogID), zap.Error(err))
		}
		finishEmail(ctx, campaigns, sseSvc, job, domain.EmailStatusFailed, 0, logger)
		d.Ack(false) //nolint:errcheck
		return
	}

	// ── Download attachments from the object store ────────────────────────────
	var atts []smtp.Attachment
	for _, ref := range job.Attachments {
		rc, _, err := store.DownloadFile(ctx, ref.ObjectKey)
		if err != nil {
			logger.Warn("attachment download failed — skipping",
				zap.String("object_key", ref.ObjectKey), zap.Error(err))
			continue
		}
		buf, readErr := io.ReadAll(rc)
		rc.Close() //nolint:errcheck
		if readErr != nil {
			logger.Warn("attachment read failed — skipping",
				zap.String("object_key", ref.ObjectKey), zap.Error(readErr))
			continue
		}
		atts = append(atts, smtp.Attachment{
			FileName:    ref.FileName,
			ContentType: "application/octet-stream",
			Data:        buf,
		})
	}

	// ── Send via the selected provider (or mock when no SMTP server) ──────────
	provider := domain.NormalizeProvider(job.Provider, domain.ChannelEmail)
	var result smtp.SendResult
	switch {
	case provider == domain.ProviderMailgun:
		mgAtts := make([]mailgun.Attachment, len(atts))
		for i, a := range atts {
			mgAtts[i] = mailgun.Attachment{FileName: a.FileName, Data: a.Data}
		}
		result = mailgunSvc.Send(ctx, mailgun.Request{
			FromEmail:   job.FromEmail,
			FromName:    job.FromName,
			ReplyTo:     job.ReplyTo,
			ToEmail:     job.ToEmail,
			Subject:     job.Subject,
			HTMLBody:    job.HTMLBody,
			Attachments: mgAtts,
		})
	case job.SMTPServer == "":
		idx := int(job.CreatedAt.UnixNano() % 25)
		result = smtp.MockSend(idx)
		time.Sleep(time.Duration(3+idx%20) * time.Millisecond) // mimic real latency
	default:
		result = smtpSvc.Send(&smtp.SendRequest{
			FromEmail:   job.FromEmail,
			FromName:    job.FromName,
			ReplyTo:     job.ReplyTo,
			ToEmail:     job.ToEmail,
			Subject:     job.Subject,
			HTMLBody:    job.HTMLBody,
			Server:      job.SMTPServer,
			Port:        job.SMTPPort,
			Username:    job.SMTPUsername,
			Password:    job.SMTPPassword,
			TLSMode:     job.TLSMode,
			Attachments: atts,
		})
	}

	// ── Retry deferred (4xx) jobs up to MaxRetries ────────────────────────────
	// Durable backoff: hand the job back to the broker, which holds it on a
	// per-delay retry queue and redelivers it to the email queue after the TTL.
	// Publish first and only Ack on success; if the re-enqueue fails, Nack the
	// original delivery back onto the queue so the deferred email is never silently
	// dropped (a worker restart mid-backoff can't lose it either, now that the wait
	// lives on the broker rather than an in-process sleep).
	if result.Status == "deferred" && job.RetryCount < job.MaxRetries {
		job.RetryCount++
		delay := time.Duration(job.RetryCount*30) * time.Second
		logger.Info("deferring — scheduling broker-side retry",
			zap.String("to", job.ToEmail),
			zap.Int("retry", job.RetryCount),
			zap.Duration("delay", delay))
		if err := queue.PublishEmailJobWithDelay(ctx, &job, delay); err != nil {
			logger.Warn("failed to enqueue retry — requeuing original delivery",
				zap.String("to", job.ToEmail), zap.Error(err))
			d.Nack(false, true) //nolint:errcheck
			return
		}
		d.Ack(false) //nolint:errcheck
		return
	}

	// ── Record outcome + deliverability ledger + advance campaign ─────────────
	if err := emailLogs.RecordResult(ctx, job.EmailLogID, result.Status, result.SMTPCode, result.ErrorText); err != nil {
		logger.Warn("failed to record email-log result",
			zap.String("email_log_id", job.EmailLogID), zap.Error(err))
	}
	// Every terminal non-"sent" outcome bumps the suppression ledger (insert at 1 or
	// increment) so a flaky address eventually trips the gate above. The reason is the
	// SMTP error text, falling back to the bare status.
	if result.Status != domain.EmailStatusSent {
		reason := result.ErrorText
		if reason == "" {
			reason = result.Status
		}
		if err := deliverability.RecordFailure(ctx, job.ToEmail, job.RecipientID, job.RecipientType, reason); err != nil {
			logger.Warn("failed to record deliverability failure",
				zap.String("to", job.ToEmail), zap.Error(err))
		}
	}

	finishEmail(ctx, campaigns, sseSvc, job, result.Status, result.SMTPCode, logger)
	d.Ack(false) //nolint:errcheck
}

// finishEmail advances the shared Campaign progress and publishes the SSE progress
// (and a terminal done) event for one completed email send — shared by the normal
// record path and the deliverability-suppressed path so both report identically.
// Progress events carry total/index/remaining = 0 verbatim with the legacy worker;
// the real total rides only on the done event.
func finishEmail(
	ctx context.Context,
	campaigns *repositories.CampaignRepo,
	sseSvc *sse.Service,
	job qconn.EmailJob,
	status string,
	smtpCode int,
	logger *zap.Logger,
) {
	justCompleted, total, err := campaigns.AdvanceProgress(ctx, job.CampaignID)
	if err != nil {
		logger.Warn("failed to advance campaign progress",
			zap.String("campaign_id", job.CampaignID), zap.Error(err))
	}
	sseSvc.PublishProgress(ctx, sse.ProgressEvent{
		JobID:    job.JobID,
		UniqueID: job.EmailLogID,
		Email:    job.ToEmail,
		Subject:  job.Subject,
		Status:   status,
		SMTPCode: smtpCode,
		SentAt:   time.Now().Format(time.RFC3339),
	})
	if justCompleted {
		sseSvc.PublishDone(ctx, job.JobID, total)
	}
}

// processMessageDelivery handles one queued SMS/RCS job end to end. It selects a
// Sender from the registry by (channel, provider), sends, retries transient
// transport faults with a broker-side backoff, records the outcome on the
// MessageLog row, advances the shared Campaign, and publishes an SSE event.
func processMessageDelivery(
	ctx context.Context,
	d amqp.Delivery,
	queue *qconn.Client,
	registry *messaging.Registry,
	messageLogs *repositories.MessageLogRepo,
	campaigns *repositories.CampaignRepo,
	sseSvc *sse.Service,
	logger *zap.Logger,
) {
	var job qconn.MessageJob
	if err := json.Unmarshal(d.Body, &job); err != nil {
		logger.Error("malformed message job — discarding", zap.Error(err))
		d.Nack(false, false) //nolint:errcheck
		return
	}

	channel := domain.NormalizeChannel(job.Channel)
	provider := domain.NormalizeProvider(job.Provider, channel)

	logger.Debug("processing message job",
		zap.String("job_id", job.JobID),
		zap.String("to", job.To),
		zap.String("channel", channel.String()),
		zap.String("provider", provider.String()),
		zap.Int("retry", job.RetryCount),
	)

	sender, err := registry.Sender(channel.String(), provider.String())
	if err != nil {
		logger.Warn("no sender for message — recording failed",
			zap.String("channel", job.Channel), zap.String("provider", job.Provider), zap.Error(err))
		_ = messageLogs.RecordResult(ctx, job.MessageLogID, domain.MsgStatusFailed, "", 0, true,
			"no sender configured for "+channel.String()+"/"+provider.String())
		advanceMessage(ctx, campaigns, sseSvc, job, domain.MsgStatusFailed, logger)
		d.Ack(false) //nolint:errcheck
		return
	}

	req := messaging.MessageRequest{
		Channel:     channel.String(),
		Provider:    provider.String(),
		To:          job.To,
		Sender:      job.Sender,
		ContentType: job.ContentType,
		Text:        job.Text,
	}
	if len(job.RCS) > 0 {
		var m domain.RCSMessage
		if err := json.Unmarshal(job.RCS, &m); err == nil {
			req.RCS = &m
		} else {
			logger.Warn("malformed rcs payload — sending without it", zap.String("job_id", job.JobID), zap.Error(err))
		}
	}

	result, sendErr := sender.Send(ctx, req)

	// ── Retry transient transport faults (non-nil error) up to MaxRetries ─────
	if sendErr != nil && job.RetryCount < job.MaxRetries {
		job.RetryCount++
		delay := time.Duration(job.RetryCount*30) * time.Second
		logger.Info("message send transient failure — scheduling retry",
			zap.String("to", job.To),
			zap.Int("retry", job.RetryCount),
			zap.Duration("delay", delay))
		if err := queue.PublishMessageJobWithDelay(ctx, &job, delay); err != nil {
			logger.Warn("failed to enqueue message retry — requeuing original delivery",
				zap.String("to", job.To), zap.Error(err))
			d.Nack(false, true) //nolint:errcheck
			return
		}
		d.Ack(false) //nolint:errcheck
		return
	}

	// ── Record outcome + advance campaign ─────────────────────────────────────
	if err := messageLogs.RecordResult(ctx, job.MessageLogID, result.Status, result.ProviderMessageID,
		result.Segments, result.Failed, result.ErrorText); err != nil {
		logger.Warn("failed to record message-log result",
			zap.String("message_log_id", job.MessageLogID), zap.Error(err))
	}
	advanceMessage(ctx, campaigns, sseSvc, job, result.Status, logger)
	d.Ack(false) //nolint:errcheck
}

// advanceMessage bumps the shared Campaign progress and publishes the SSE progress
// (and a terminal done) event for an SMS/RCS send — the message-channel analogue
// of the tail of processDelivery.
func advanceMessage(
	ctx context.Context,
	campaigns *repositories.CampaignRepo,
	sseSvc *sse.Service,
	job qconn.MessageJob,
	status string,
	logger *zap.Logger,
) {
	justCompleted, total, err := campaigns.AdvanceProgress(ctx, job.CampaignID)
	if err != nil {
		logger.Warn("failed to advance campaign progress",
			zap.String("campaign_id", job.CampaignID), zap.Error(err))
	}
	sseSvc.PublishProgress(ctx, sse.ProgressEvent{
		JobID:    job.JobID,
		UniqueID: job.MessageLogID,
		Email:    job.To, // reused as the recipient identifier for non-email channels
		Subject:  messagePreview(job),
		Status:   status,
		SMTPCode: 0,
		SentAt:   time.Now().Format(time.RFC3339),
	})
	if justCompleted {
		sseSvc.PublishDone(ctx, job.JobID, total)
	}
}

// messagePreview renders a short human label for the SSE event of an SMS/RCS send.
func messagePreview(job qconn.MessageJob) string {
	s := job.Text
	if s == "" {
		s = job.ContentType
	}
	if len(s) > 80 {
		return s[:80] + "…"
	}
	return s
}
