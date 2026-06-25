// Package sms is the SMS HTTP gateway adapter — the infrastructure transport for
// the (sms, sms_http) pair. It implements messaging.Sender via a form-POST of
// username/password/sender/message/mobiles, mirroring notification-service's
// S_API_* contract. When the gateway URL is unconfigured it returns a
// deterministic mock outcome so dev/test flows work end-to-end without a live
// provider (the SMS analogue of smtp.MockSend).
package sms

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/infrastructure/config"
	"email-service-app/infrastructure/internal_services/messaging"

	"go.uber.org/zap"
)

// Service is the SMS gateway adapter. It holds no mutable state beyond the shared
// http.Client, so it is safe across the worker's goroutine pool.
type Service struct {
	cfg    config.SMSConfig
	client *http.Client
	logger *zap.Logger
}

// Compile-time proof the adapter satisfies the channel-agnostic Sender port.
var _ messaging.Sender = (*Service)(nil)

// New builds the SMS service. A nil logger is tolerated via a no-op.
func New(cfg config.SMSConfig, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
		logger: logger,
	}
}

func (s *Service) Channel() string  { return string(domain.ChannelSMS) }
func (s *Service) Provider() string { return string(domain.ProviderSMSHTTP) }

// Send delivers one SMS. It always returns a MessageResult; a transport fault is
// surfaced as a non-nil error (so the worker may retry) alongside a failed result.
func (s *Service) Send(ctx context.Context, req messaging.MessageRequest) (messaging.MessageResult, error) {
	text := req.Text
	segments := messaging.SMSSegmentCount(text)

	sender := req.Sender
	if sender == "" {
		sender = s.cfg.Sender
	}

	if strings.TrimSpace(req.To) == "" {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, Segments: segments, ErrorText: "recipient mobile number is required"}, nil
	}
	if text == "" {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, Segments: segments, ErrorText: "sms message body is required"}, nil
	}

	// Unconfigured gateway → deterministic mock (mirrors the SMTP worker's MockSend
	// path) so a demo deployment shows a realistic spread of outcomes.
	if s.cfg.APIURL == "" {
		return mockResult(req.To, segments), nil
	}

	form := url.Values{}
	form.Set("username", s.cfg.Username)
	form.Set("password", s.cfg.Password)
	form.Set("sender", sender)
	form.Set("message", text)
	form.Set("mobiles", req.To)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.APIURL, strings.NewReader(form.Encode()))
	if err != nil {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, Segments: segments, ErrorText: err.Error()}, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		// Transient transport fault — surface the error so the worker can retry.
		s.logger.Warn("sms: gateway request failed", zap.String("to", req.To), zap.Error(err))
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, Segments: segments, ErrorText: messaging.Sanitise(err.Error())}, err
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// 5xx / 429 are retryable transport faults; other non-2xx are clean rejections.
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		res := messaging.MessageResult{
			Status:    domain.MsgStatusUndelivered,
			Failed:    true,
			Segments:  segments,
			ErrorText: fmt.Sprintf("sms gateway http %d: %s", resp.StatusCode, messaging.Sanitise(string(body))),
		}
		if retryable {
			return res, fmt.Errorf("sms gateway http %d", resp.StatusCode)
		}
		return res, nil
	}

	s.logger.Info("sms: message accepted",
		zap.String("to", req.To),
		zap.Int("segments", segments),
	)
	return messaging.MessageResult{
		Status:            domain.MsgStatusSent,
		ProviderMessageID: messaging.ExtractMessageID(body),
		Segments:          segments,
	}, nil
}

// mockResult returns a deterministic outcome keyed by the recipient so a demo run
// without a live gateway shows a realistic delivered/undelivered spread.
func mockResult(to string, segments int) messaging.MessageResult {
	pool := []messaging.MessageResult{
		{Status: domain.MsgStatusDelivered, Segments: segments},
		{Status: domain.MsgStatusDelivered, Segments: segments},
		{Status: domain.MsgStatusSent, Segments: segments},
		{Status: domain.MsgStatusDelivered, Segments: segments},
		{Status: domain.MsgStatusDelivered, Segments: segments},
		{Status: domain.MsgStatusUndelivered, Segments: segments, Failed: true, ErrorText: "mock: handset unreachable"},
	}
	var sum int
	for _, r := range to {
		sum += int(r)
	}
	res := pool[sum%len(pool)]
	res.ProviderMessageID = fmt.Sprintf("mock-sms-%d", sum)
	return res
}
