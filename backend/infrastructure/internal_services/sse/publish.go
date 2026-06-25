// This file holds the PUBLISHER half of the SSE relay, used by the worker runtime.
// Stream (sse.go) is the browser-facing subscriber; these methods are the worker
// side that feeds it. Keeping both halves in one package means the channel name
// ("sse:job:<id>") and the late-subscriber flag keys ("job:<id>:done" / ":total")
// are defined once and can never drift between producer and consumer.
package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// ProgressEvent is one "progress" tick the worker emits after each send. Its JSON
// shape is the wire contract the frontend EventSource binds to — keep the tags
// byte-stable.
type ProgressEvent struct {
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

// PublishProgress marshals evt (forcing type "progress") and publishes it to the
// job's Redis channel. A publish failure is logged at debug only — it usually just
// means no browser is currently subscribed, which is not an error.
func (s *Service) PublishProgress(ctx context.Context, evt ProgressEvent) {
	evt.Type = "progress"
	payload, err := json.Marshal(evt)
	if err != nil {
		s.logger.Warn("sse: failed to marshal progress event", zap.Error(err))
		return
	}
	channel := "sse:job:" + evt.JobID
	if err := s.redis.Publish(ctx, channel, string(payload)).Err(); err != nil {
		s.logger.Debug("sse progress publish failed (no live subscriber?)", zap.Error(err))
	}
}

// PublishDone fires the terminal "done" event AND leaves a done flag (+ total) with
// a short TTL, so a stream that connects AFTER the campaign finished still sees a
// synthetic done event instead of hanging.
func (s *Service) PublishDone(ctx context.Context, jobID string, total int) {
	payload := fmt.Sprintf(`{"type":"done","job_id":"%s","total":%d}`, jobID, total)

	if err := s.redis.Publish(ctx, "sse:job:"+jobID, payload).Err(); err != nil {
		s.logger.Debug("sse done publish failed", zap.Error(err))
	}

	// 5-minute TTL is ample for a browser to (re)connect and read the flag.
	_ = s.redis.Set(ctx, fmt.Sprintf("job:%s:done", jobID), "1", 5*time.Minute).Err()
	_ = s.redis.Set(ctx, fmt.Sprintf("job:%s:total", jobID), fmt.Sprintf("%d", total), 5*time.Minute).Err()

	s.logger.Info("sse done event published",
		zap.String("job_id", jobID),
		zap.Int("total", total),
	)
}
