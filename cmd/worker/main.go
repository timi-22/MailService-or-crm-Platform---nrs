// cmd/worker/main.go
//
// SMTP Worker — consumes the RabbitMQ email queue and delivers emails via SMTP.
//
// Architecture:
//   RabbitMQ (email.send queue)
//     └── Worker pool (GOMAXPROCS goroutines)
//           └── For each job:
//                 1. Fetch EmailLog row from Postgres (already created by Dispatch)
//                 2. Download attachments from MinIO (if any)
//                 3. Send via go-mail (or mock if no SMTP server configured)
//                 4. Map SMTP response code → status string
//                 5. Update EmailLog (status, smtp_code, error_reason, timestamps)
//                 6. Update Campaign sent_count / status
//                 7. Publish SSE progress event to Redis pub/sub channel "sse:job:<jobID>"
//                 8. If campaign just completed, publish "done" event + write Redis flag
//                    so SSE streams that subscribe AFTER completion can still detect it
//
// Rate limiting:
//   80 emails/minute (SMTP_RATE_LIMIT_PER_MINUTE in .env) using a token-bucket
//   implemented with a time.Ticker. This is a global limit shared across all
//   goroutines in the worker pool via a buffered channel.
//
// Retry:
//   deferred jobs (4xx codes) are re-queued up to MaxRetries times.
//   bounced/rejected jobs are NOT retried — they are logged and discarded.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	smtp_service "email-service-app/internal/services/smtp"
	"email-service-app/models"
	"email-service-app/pkg/config"
	"email-service-app/pkg/storage/minio"
	"email-service-app/pkg/storage/postgres"
	"email-service-app/pkg/storage/rabbitmq"
	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	// ── Logger ────────────────────────────────────────────────────────────────
	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	logger := appLogger.Logger
	defer appLogger.Sync() //nolint:errcheck

	// ── Config ────────────────────────────────────────────────────────────────
	config.Setup(logger)
	cfg := config.GetConfig()

	// ── Storage ───────────────────────────────────────────────────────────────
	db, err := postgres.InitPgDB()
	if err != nil {
		logger.Fatal("postgres connect failed", zap.Error(err))
	}

	redisClient, err := redis.InitRedis()
	if err != nil {
		logger.Fatal("redis connect failed", zap.Error(err))
	}

	rabbitClient, err := rabbitmq.InitRabbitMQ()
	if err != nil {
		logger.Fatal("rabbitmq connect failed", zap.Error(err))
	}
	defer rabbitClient.Close()

	minioClient, err := minio.InitMinio()
	if err != nil {
		logger.Fatal("minio connect failed", zap.Error(err))
	}

	smtpSvc := smtp_service.New(logger)

	// ── Rate limiter — 80/min global token bucket ─────────────────────────────
	// A buffered channel pre-filled with tokens. A ticker refills it.
	rateLimit := cfg.SMTP.RateLimitPerMinute
	if rateLimit <= 0 {
		rateLimit = 80
	}
	tokenBucket := make(chan struct{}, rateLimit)
	for i := 0; i < rateLimit; i++ {
		tokenBucket <- struct{}{}
	}
	go func() {
		ticker := time.NewTicker(time.Minute / time.Duration(rateLimit))
		defer ticker.Stop()
		for range ticker.C {
			select {
			case tokenBucket <- struct{}{}:
			default: // bucket is full — discard token
			}
		}
	}()

	// ── Consume queue ─────────────────────────────────────────────────────────
	deliveries, err := rabbitClient.Consume()
	if err != nil {
		logger.Fatal("failed to start consuming", zap.Error(err))
	}

	// Worker pool — one goroutine per logical CPU; they share the rate limiter
	workerCount := runtime.GOMAXPROCS(0)
	logger.Info("smtp worker started",
		zap.Int("workers", workerCount),
		zap.Int("rate_limit_per_min", rateLimit),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < workerCount; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case d, ok := <-deliveries:
					if !ok {
						return
					}
					// Acquire rate-limit token (blocks until one is available)
					<-tokenBucket
					processDelivery(ctx, d, db, redisClient, rabbitClient, minioClient, smtpSvc, logger)
				}
			}
		}()
	}

	// ── 72-hour cleanup — delete old completed campaigns ──────────────────────
	// Email logs persist FOREVER — they are the permanent delivery audit trail.
	// Only campaigns (the batch metadata) are deleted after 72 hours in "done"
	// status. The email_logs rows remain and continue to be queryable in
	// Past Emails, dashboard metrics, and tracking.
	go func() {
		cleanupInterval := 1 * time.Hour // check every hour, delete if > 72h old
		ticker := time.NewTicker(cleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-72 * time.Hour)
				// Delete only campaigns — NOT email_logs
				campResult := db.Where("status = 'done' AND completed_at < ?", cutoff).
					Delete(&models.Campaign{})
				if campResult.RowsAffected > 0 {
					logger.Info("72h cleanup: deleted old campaigns",
						zap.Int64("count", campResult.RowsAffected),
					)
				}
			}
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("smtp worker shutting down")
	cancel()
	time.Sleep(2 * time.Second) // drain in-flight
}

// ─── Job processor ────────────────────────────────────────────────────────────

func processDelivery(
	ctx context.Context,
	d amqp.Delivery,
	db *gorm.DB,
	redisClient *redis.Client,
	rabbitClient *rabbitmq.Client,
	minioClient *minio.Client,
	smtpSvc *smtp_service.Service,
	logger *zap.Logger,
) {
	var job rabbitmq.EmailJob
	if err := json.Unmarshal(d.Body, &job); err != nil {
		logger.Error("malformed job — discarding", zap.Error(err))
		d.Nack(false, false) //nolint:errcheck
		return
	}

	logger.Debug("processing job",
		zap.String("job_id", job.JobID),
		zap.String("to", job.ToEmail),
		zap.Int("retry", job.RetryCount),
	)

	// ── Download attachments from MinIO ───────────────────────────────────────
	var atts []smtp_service.Attachment
	for _, ref := range job.Attachments {
		rc, _, err := minioClient.DownloadFile(ctx, ref.ObjectKey)
		if err != nil {
			logger.Warn("attachment download failed — skipping",
				zap.String("object_key", ref.ObjectKey),
				zap.Error(err),
			)
			continue
		}
		buf, readErr := io.ReadAll(rc)
		rc.Close() //nolint:errcheck
		if readErr != nil {
			logger.Warn("attachment read failed — skipping",
				zap.String("object_key", ref.ObjectKey),
				zap.Error(readErr),
			)
			continue
		}
		atts = append(atts, smtp_service.Attachment{
			FileName:    ref.FileName,
			ContentType: "application/octet-stream",
			Data:        buf,
		})
	}

	// ── Send via SMTP or mock ─────────────────────────────────────────────────
	var result smtp_service.SendResult

	if job.SMTPServer == "" {
		// Dev / mock mode — no real SMTP configured
		// Use the original recipient index (stored in RetryCount field at dispatch time)
		// On re-delivery RetryCount is already bumped, so we use EmailLogID hash instead
		idx := int(job.CreatedAt.UnixNano() % 25)
		result = smtp_service.MockSend(idx)
		// Simulate a small delay matching the mock's 3–22ms range
		time.Sleep(time.Duration(3+idx%20) * time.Millisecond)
	} else {
		result = smtpSvc.Send(&smtp_service.SendRequest{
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

	// ── Handle retry for deferred jobs ───────────────────────────────────────
	if result.Status == "deferred" && job.RetryCount < job.MaxRetries {
		job.RetryCount++
		logger.Info("deferring — will retry",
			zap.String("to", job.ToEmail),
			zap.Int("retry", job.RetryCount),
		)
		// Requeue after a small delay
		go func() {
			time.Sleep(time.Duration(job.RetryCount*30) * time.Second)
			rabbitClient.PublishEmailJob(context.Background(), &job) //nolint:errcheck
		}()
		d.Ack(false) //nolint:errcheck
		return
	}

	// ── Update EmailLog ───────────────────────────────────────────────────────
	updateEmailLog(ctx, db, job.EmailLogID, result)

	// ── Update Campaign progress ──────────────────────────────────────────────
	justCompleted, total := updateCampaignProgress(ctx, db, job.CampaignID, result.Status)

	// ── Publish SSE progress event ────────────────────────────────────────────
	publishSSEEvent(ctx, redisClient, job, result, logger)

	// ── Publish SSE done event if campaign just completed ────────────────────
	if justCompleted {
		publishSSEDoneEvent(redisClient, job.JobID, total, logger)
	}

	d.Ack(false) //nolint:errcheck
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func updateEmailLog(ctx context.Context, db *gorm.DB, emailLogID string, result smtp_service.SendResult) {
	now := time.Now()
	updates := map[string]interface{}{
		"status":       result.Status,
		"smtp_code":    result.SMTPCode,
		"error_reason": result.ErrorText,
		"sent_at":      &now,
	}

	switch result.Status {
	case "sent":
		updates["delivered"] = true
		updates["delivered_at"] = &now
	case "bounced_hard", "bounced_soft":
		updates["bounced"] = true
	case "deferred", "rejected", "failed":
		updates["failed"] = true
	}

	db.WithContext(ctx).
		Model(&models.EmailLog{}).
		Where("id = ?", emailLogID).
		Updates(updates)
}

// updateCampaignProgress increments sent_count and updates status.
// Returns (justCompleted, total) — justCompleted is true on the very transition
// from "sending" to "done", so the caller can publish a single done event.
func updateCampaignProgress(ctx context.Context, db *gorm.DB, campaignID, status string) (bool, int) {
	db.WithContext(ctx).
		Model(&models.Campaign{}).
		Where("id = ?", campaignID).
		UpdateColumn("sent_count", gorm.Expr("sent_count + 1"))

	// Check if campaign is done
	var campaign models.Campaign
	db.WithContext(ctx).
		Select("id, total, sent_count, status").
		First(&campaign, "id = ?", campaignID)

	if campaign.SentCount >= campaign.Total && campaign.Status != "done" {
		now := time.Now()
		db.WithContext(ctx).
			Model(&models.Campaign{}).
			Where("id = ?", campaignID).
			Updates(map[string]interface{}{
				"status":       "done",
				"completed_at": &now,
			})
		return true, campaign.Total
	} else if campaign.Status == "queued" {
		db.WithContext(ctx).
			Model(&models.Campaign{}).
			Where("id = ?", campaignID).
			UpdateColumn("status", "sending")
	}
	return false, campaign.Total
}

// sseProgressEvent matches the mock's SSE "progress" event shape exactly.
type sseProgressEvent struct {
	Type      string `json:"type"`
	JobID     string `json:"job_id"`
	Index     int    `json:"index"`
	Total     int    `json:"total"`
	Remaining int    `json:"remaining"`
	UniqueID  string `json:"unique_id"`
	Email     string `json:"email"`
	Subject   string `json:"subject"`
	Status    string `json:"status"`
	SMTPCode  int    `json:"smtp_code"`
	SentAt    string `json:"sent_at"`
}

func publishSSEEvent(ctx context.Context, r *redis.Client, job rabbitmq.EmailJob, result smtp_service.SendResult, logger *zap.Logger) {
	// Fetch current index by checking campaign sent_count (approximate)
	event := sseProgressEvent{
		Type:     "progress",
		JobID:    job.JobID,
		UniqueID: job.EmailLogID,
		Email:    job.ToEmail,
		Subject:  job.Subject,
		Status:   result.Status,
		SMTPCode: result.SMTPCode,
		SentAt:   time.Now().Format(time.RFC3339),
	}
	payload, err := json.Marshal(event)
	if err != nil {
		logger.Warn("failed to marshal sse event", zap.Error(err))
		return
	}
	channel := "sse:job:" + job.JobID
	if err := r.Publish(channel, string(payload)); err != nil {
		logger.Debug("sse publish failed (client may have disconnected)", zap.Error(err))
	}
}

// publishSSEDoneEvent fires the final "done" event AND writes flags to Redis
// so SSE streams that subscribe AFTER completion can still detect it.
func publishSSEDoneEvent(r *redis.Client, jobID string, total int, logger *zap.Logger) {
	donePayload := fmt.Sprintf(`{"type":"done","job_id":"%s","total":%d}`, jobID, total)

	// Publish to live subscribers
	if err := r.Publish("sse:job:"+jobID, donePayload); err != nil {
		logger.Debug("sse done publish failed", zap.Error(err))
	}

	// Write done flag for late subscribers — 5 minute TTL is plenty
	_ = r.SetEx(fmt.Sprintf("job:%s:done", jobID), "1", 5*time.Minute)
	_ = r.SetEx(fmt.Sprintf("job:%s:total", jobID), fmt.Sprintf("%d", total), 5*time.Minute)

	logger.Info("sse done event published",
		zap.String("job_id", jobID),
		zap.Int("total", total),
	)
}
