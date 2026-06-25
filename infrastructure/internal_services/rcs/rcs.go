// Package rcs is the RCS Business Messaging gateway adapter — the infrastructure
// transport for the (rcs, rcs_http) pair. It is the differentiator versus SMS:
// instead of one plain string it serialises the TYPED RCSMessage (a text bubble,
// a single rich card, or a horizontal carousel — each with suggestion chips) into
// the RBM agent payload and POSTs it Bearer-authed. When the gateway URL is
// unconfigured it returns a deterministic mock so dev/test flows work without a
// live RBM agent.
package rcs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/infrastructure/config"
	"email-service-app/infrastructure/internal_services/messaging"

	"go.uber.org/zap"
)

// Service is the RCS gateway adapter. It holds no mutable state beyond the shared
// http.Client, so it is safe across the worker's goroutine pool.
type Service struct {
	cfg    config.RCSConfig
	client *http.Client
	logger *zap.Logger
}

// Compile-time proof the adapter satisfies the channel-agnostic Sender port.
var _ messaging.Sender = (*Service)(nil)

// New builds the RCS service. A nil logger is tolerated via a no-op.
func New(cfg config.RCSConfig, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
		logger: logger,
	}
}

func (s *Service) Channel() string  { return string(domain.ChannelRCS) }
func (s *Service) Provider() string { return string(domain.ProviderRCSHTTP) }

// wirePayload is the JSON envelope POSTed to the RBM gateway. The typed RCS body
// is nested verbatim (reusing the domain json tags as the single source of truth
// for the rich shape) under routing fields; fallback_text degrades to SMS on
// handsets without RCS support.
type wirePayload struct {
	AgentID      string            `json:"agent_id"`
	To           string            `json:"to"`
	FallbackText string            `json:"fallback_text,omitempty"`
	Message      domain.RCSMessage `json:"message"`
}

// Send delivers one RCS message. It validates the typed payload first (the same
// guard RCS template creation uses), then POSTs the rich envelope. A transport
// fault is surfaced as a non-nil error so the worker may retry.
func (s *Service) Send(ctx context.Context, req messaging.MessageRequest) (messaging.MessageResult, error) {
	if req.RCS == nil {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: "rcs payload is required"}, nil
	}
	if reason := req.RCS.Validate(); reason != "" {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: reason}, nil
	}
	if strings.TrimSpace(req.To) == "" {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: "recipient mobile number is required"}, nil
	}

	agentID := req.Sender
	if agentID == "" {
		agentID = s.cfg.AgentID
	}

	// Unconfigured gateway → deterministic mock so a demo deployment renders the
	// rich payload end-to-end without a live RBM agent.
	if s.cfg.APIURL == "" {
		return mockResult(req.To), nil
	}

	payload := wirePayload{
		AgentID:      agentID,
		To:           req.To,
		FallbackText: req.Text,
		Message:      *req.RCS,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: err.Error()}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.APIURL, bytes.NewReader(body))
	if err != nil {
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: err.Error()}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if s.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		s.logger.Warn("rcs: gateway request failed", zap.String("to", req.To), zap.Error(err))
		return messaging.MessageResult{Status: domain.MsgStatusFailed, Failed: true, ErrorText: messaging.Sanitise(err.Error())}, err
	}
	defer resp.Body.Close() //nolint:errcheck
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		res := messaging.MessageResult{
			Status:    domain.MsgStatusUndelivered,
			Failed:    true,
			Segments:  1,
			ErrorText: fmt.Sprintf("rcs gateway http %d: %s", resp.StatusCode, messaging.Sanitise(string(respBody))),
		}
		if retryable {
			return res, fmt.Errorf("rcs gateway http %d", resp.StatusCode)
		}
		return res, nil
	}

	s.logger.Info("rcs: message accepted",
		zap.String("to", req.To),
		zap.String("content_type", string(req.RCS.ContentType)),
	)
	return messaging.MessageResult{
		Status:            domain.MsgStatusSent,
		ProviderMessageID: messaging.ExtractMessageID(respBody),
		Segments:          1, // RCS is billed per message, not per segment
	}, nil
}

// mockResult returns a deterministic outcome keyed by the recipient. RCS supports
// read receipts, so the mock spread includes the "read" terminal state.
func mockResult(to string) messaging.MessageResult {
	pool := []messaging.MessageResult{
		{Status: domain.MsgStatusRead, Segments: 1},
		{Status: domain.MsgStatusDelivered, Segments: 1},
		{Status: domain.MsgStatusRead, Segments: 1},
		{Status: domain.MsgStatusDelivered, Segments: 1},
		{Status: domain.MsgStatusUndelivered, Segments: 1, Failed: true, ErrorText: "mock: rcs not supported on handset"},
	}
	var sum int
	for _, r := range to {
		sum += int(r)
	}
	res := pool[sum%len(pool)]
	res.ProviderMessageID = fmt.Sprintf("mock-rcs-%d", sum)
	return res
}
