// internal/services/sse/sse.go
package sse_service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"email-service-app/pkg/storage/redis"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Service struct {
	logger *zap.Logger
	redis  *redis.Client
}

func New(logger *zap.Logger, r *redis.Client) *Service {
	return &Service{logger: logger, redis: r}
}

// Stream opens a Server-Sent Events connection and relays progress events
// published to Redis channel "sse:job:<jobID>" by the SMTP worker.
//
// The channel carries JSON strings that match this shape:
//
//	{"type":"start","job_id":"...","total":N}
//	{"type":"progress","job_id":"...",...}
//	{"type":"done","job_id":"...","total":N}
//
// IMPORTANT: This subscribes to Redis BEFORE checking the already-done flag,
// so we don't miss any events between the check and the subscribe.
//
// If the worker already finished before the stream subscribed (very fast jobs),
// we detect this via the Redis flag job:<jobID>:done and emit a synthetic done
// event so the frontend never thinks it's hanging.
func (s *Service) Stream(c *fiber.Ctx, jobID, userID string) error {
	channel := "sse:job:" + jobID

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no") // disable nginx buffering

	// Subscribe FIRST so we don't miss any events between the check and the subscribe
	sub := s.redis.Subscribe(channel)
	msgs := sub.Channel()

	// Now check if the job already completed before we subscribed
	doneKey := fmt.Sprintf("job:%s:done", jobID)
	totalKey := fmt.Sprintf("job:%s:total", jobID)
	alreadyDone, _ := s.redis.Exists(doneKey)
	totalStr, _ := s.redis.Get(totalKey)

	s.logger.Info("sse stream opened",
		zap.String("job_id", jobID),
		zap.String("user_id", userID),
		zap.Bool("already_done", alreadyDone),
	)

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		// MUST close subscription inside this goroutine — defer in outer
		// function fires when handler returns, which is BEFORE this runs
		defer sub.Close() //nolint:errcheck

		// Background context — c.Context() is recycled after handler returns
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
		defer cancel()

		// If already done — emit synthetic done event and close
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
			s.logger.Info("sse stream closed (synthetic done)",
				zap.String("job_id", jobID),
			)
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
					s.logger.Warn("sse: write failed",
						zap.String("job_id", jobID),
						zap.Error(err),
					)
					return
				}
				if err := w.Flush(); err != nil {
					s.logger.Warn("sse: flush failed",
						zap.String("job_id", jobID),
						zap.Error(err),
					)
					return
				}
				eventCount++

				// Close on done event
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
					s.logger.Warn("sse: heartbeat write failed",
						zap.String("job_id", jobID),
						zap.Error(err),
					)
					return
				}
				if err := w.Flush(); err != nil {
					s.logger.Warn("sse: heartbeat flush failed",
						zap.String("job_id", jobID),
						zap.Error(err),
					)
					return
				}
			}
		}
	})

	return nil
}
