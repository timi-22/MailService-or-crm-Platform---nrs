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
// The channel carries JSON strings that match the mock SSE message shape exactly:
//
//	{"type":"start","job_id":"...","total":N}
//	{"type":"progress","job_id":"...","index":N,"total":N,...}
//	{"type":"done","job_id":"...","total":N}
func (s *Service) Stream(c *fiber.Ctx, jobID, userID string) error {
	channel := "sse:job:" + jobID

	c.Set("Content-Type",  "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection",    "keep-alive")
	c.Set("X-Accel-Buffering", "no") // disable nginx buffering

	sub := s.redis.Subscribe(channel)
	defer sub.Close() //nolint:errcheck

	// Background context with a hard deadline so the connection doesn't live forever
	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Hour)
	defer cancel()

	s.logger.Info("sse stream opened", zap.String("job_id", jobID), zap.String("user_id", userID))

	msgs := sub.Channel()

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		// Heartbeat ticker — keeps the connection alive through proxies
		heartbeat := time.NewTicker(25 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case <-ctx.Done():
				// Deadline or client disconnect
				return

			case msg, ok := <-msgs:
				if !ok {
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", msg.Payload)
				w.Flush()

				// Close the SSE stream once the "done" event is received.
				// Parse the type field from JSON so we are not brittle to field ordering.
				var envelope struct {
					Type string `json:"type"`
				}
				if jsonErr := json.Unmarshal([]byte(msg.Payload), &envelope); jsonErr == nil && envelope.Type == "done" {
					return
				}

			case <-heartbeat.C:
				// SSE comment — invisible to clients but resets proxy idle timers
				fmt.Fprintf(w, ": heartbeat\n\n")
				w.Flush()
			}
		}
	})

	return nil
}
