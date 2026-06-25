// Package sse is the infrastructure adapter that relays a dispatch job's
// real-time progress to the browser over Server-Sent Events. It is pure
// transport plumbing — it owns no business rules — so it lives in infra
// alongside the other transport-adjacent adapters (auth/cors middleware) rather
// than in a business slice it could never satisfy (it needs both the fiber
// response writer and the raw Redis client).
//
// The SMTP worker publishes progress JSON to the Redis channel
// "sse:job:<jobID>"; Stream subscribes and forwards each message verbatim. For
// jobs that finished before the browser connected, the worker leaves a
// "job:<jobID>:done" flag (+ ":total") which Stream turns into a synthetic done
// event so the frontend never hangs.
package sse

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Service holds the raw Redis client (native Subscribe/Exists/Get) and a logger.
type Service struct {
	redis  *goredis.Client
	logger *zap.Logger
}

// New builds the SSE service. A nil logger is tolerated via a no-op.
func New(r *goredis.Client, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{redis: r, logger: logger}
}

// Stream opens a Server-Sent Events connection and relays progress events
// published to Redis channel "sse:job:<jobID>" by the SMTP worker.
//
// IMPORTANT: this subscribes to Redis BEFORE checking the already-done flag, so
// no event is missed between the check and the subscribe.
func (s *Service) Stream(c *fiber.Ctx, jobID, userID string) error {
	channel := "sse:job:" + jobID

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no") // disable nginx buffering

	// Subscribe FIRST so we don't miss any events between the check and the
	// subscribe. Background context — the fiber ctx is recycled after the
	// handler returns, but the subscription outlives it inside the writer.
	bg := context.Background()
	sub := s.redis.Subscribe(bg, channel)
	msgs := sub.Channel()

	// Now check if the job already completed before we subscribed.
	doneKey := fmt.Sprintf("job:%s:done", jobID)
	totalKey := fmt.Sprintf("job:%s:total", jobID)
	existsN, _ := s.redis.Exists(bg, doneKey).Result()
	alreadyDone := existsN > 0
	totalStr, _ := s.redis.Get(bg, totalKey).Result()

	s.logger.Info("sse stream opened",
		zap.String("job_id", jobID),
		zap.String("user_id", userID),
		zap.Bool("already_done", alreadyDone),
	)

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		// MUST close the subscription inside this goroutine — a defer in the
		// outer function fires when the handler returns, which is BEFORE this runs.
		defer sub.Close() //nolint:errcheck

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
		defer cancel()

		// If already done — emit a synthetic done event and close.
		if alreadyDone {
			total := totalStr
			if total == "" {
				total = "0"
			}
			payload := fmt.Sprintf(`{"type":"done","job_id":"%s","total":%s}`, jobID, total)
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				s.logger.Warn("sse: failed to write synthetic done", zap.Error(err))
				return
			}
			if err := w.Flush(); err != nil {
				s.logger.Warn("sse: failed to flush synthetic done", zap.Error(err))
				return
			}
			s.logger.Info("sse stream closed (synthetic done)", zap.String("job_id", jobID))
			return
		}

		heartbeat := time.NewTicker(25 * time.Second)
		defer heartbeat.Stop()

		eventCount := 0

		for {
			select {
			case <-ctx.Done():
				s.logger.Info("sse stream closed (context done)",
					zap.String("job_id", jobID),
					zap.Int("events_sent", eventCount),
				)
				return

			case msg, ok := <-msgs:
				if !ok {
					s.logger.Info("sse stream closed (channel closed)",
						zap.String("job_id", jobID),
						zap.Int("events_sent", eventCount),
					)
					return
				}

				if _, err := fmt.Fprintf(w, "data: %s\n\n", msg.Payload); err != nil {
					s.logger.Warn("sse: write failed", zap.String("job_id", jobID), zap.Error(err))
					return
				}
				if err := w.Flush(); err != nil {
					s.logger.Warn("sse: flush failed", zap.String("job_id", jobID), zap.Error(err))
					return
				}
				eventCount++

				// Close on done event.
				var envelope struct {
					Type string `json:"type"`
				}
				if jsonErr := json.Unmarshal([]byte(msg.Payload), &envelope); jsonErr == nil && envelope.Type == "done" {
					s.logger.Info("sse stream closed (done received)",
						zap.String("job_id", jobID),
						zap.Int("events_sent", eventCount),
					)
					return
				}

			case <-heartbeat.C:
				if _, err := fmt.Fprintf(w, ": heartbeat\n\n"); err != nil {
					s.logger.Warn("sse: heartbeat write failed", zap.String("job_id", jobID), zap.Error(err))
					return
				}
				if err := w.Flush(); err != nil {
					s.logger.Warn("sse: heartbeat flush failed", zap.String("job_id", jobID), zap.Error(err))
					return
				}
			}
		}
	})

	return nil
}
