// internal/services/stats/stats.go
package stats_service

import (
	"context"
	"math"
	"time"

	campaign_repo   "email-service-app/internal/repositories/campaign"
	email_log_repo  "email-service-app/internal/repositories/email_log"
	smtp_cred_repo  "email-service-app/internal/repositories/smtp_cred"
	"email-service-app/models"

	"go.uber.org/zap"
)

type Service struct {
	logger       *zap.Logger
	campaignRepo *campaign_repo.Repository
	emailLogRepo *email_log_repo.Repository
	smtpCredRepo *smtp_cred_repo.Repository
}

func New(logger *zap.Logger, cr *campaign_repo.Repository, lr *email_log_repo.Repository, sr *smtp_cred_repo.Repository) *Service {
	return &Service{logger: logger, campaignRepo: cr, emailLogRepo: lr, smtpCredRepo: sr}
}

// ─── Dashboard metrics ────────────────────────────────────────────────────────

type MetricsData struct {
	Summary    MetricsSummary    `json:"summary"`
	Rates      MetricsRates      `json:"rates"`
	TimePeriod int               `json:"time_period"`
}

type MetricsSummary struct {
	Sent         int `json:"sent"`
	Delivered    int `json:"delivered"`
	Bounced      int `json:"bounced"`
	Failed       int `json:"failed"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Complained   int `json:"complained"`
	Unsubscribed int `json:"unsubscribed"`
}

type MetricsRates struct {
	DeliveryRate  float64 `json:"delivery_rate"`
	OpenRate      float64 `json:"open_rate"`
	ClickRate     float64 `json:"click_rate"`
	BounceRate    float64 `json:"bounce_rate"`
	ComplaintRate float64 `json:"complaint_rate"`
}

func (s *Service) Metrics(ctx context.Context, userID string, days int) (*MetricsData, error) {
	since := time.Now().AddDate(0, 0, -days)

	logs, err := s.emailLogRepo.ListSince(ctx, userID, since)
	if err != nil {
		return nil, err
	}

	var sm MetricsSummary
	for _, l := range logs {
		sm.Sent++
		if l.Delivered  { sm.Delivered++ }
		if l.Bounced    { sm.Bounced++ }
		if l.Failed     { sm.Failed++ }
		if l.Viewed     { sm.Opened++ }
		if l.Clicked    { sm.Clicked++ }
	}

	rates := MetricsRates{
		DeliveryRate:  pct(sm.Delivered, sm.Sent),
		OpenRate:      pct(sm.Opened,    sm.Delivered),
		ClickRate:     pct(sm.Clicked,   sm.Delivered),
		BounceRate:    pct(sm.Bounced,   sm.Sent),
		ComplaintRate: pct(sm.Complained, sm.Sent),
	}

	return &MetricsData{Summary: sm, Rates: rates, TimePeriod: days}, nil
}

// ─── Email addresses (top senders by sent_count) ──────────────────────────────

func (s *Service) EmailAddresses(ctx context.Context, userID string, isSuperAdmin bool, limit int) ([]models.SmtpCredential, error) {
	if isSuperAdmin {
		return s.smtpCredRepo.TopSendersGlobal(ctx, limit)
	}
	return s.smtpCredRepo.TopSendersByUser(ctx, userID, limit)
}

// ─── Event logs (recent delivery events) ─────────────────────────────────────

type EventLog struct {
	Timestamp string `json:"timestamp"`
	Recipient string `json:"recipient"`
	Event     string `json:"event"`
	Details   string `json:"details"`
}

func (s *Service) EventLogs(ctx context.Context, userID string, limit int) ([]EventLog, error) {
	logs, err := s.emailLogRepo.RecentEvents(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]EventLog, 0, len(logs))
	for _, l := range logs {
		ts := l.SentAt
		event := l.Status
		details := ""
		if l.ErrorReason != "" {
			details = l.ErrorReason
		} else if l.Delivered {
			details = "Message accepted"
		}
		out = append(out, EventLog{
			Timestamp: ts.Format("2006-01-02 15:04:05"),
			Recipient: l.ToAddress,
			Event:     event,
			Details:   details,
		})
	}
	return out, nil
}

// ─── Past email logs ──────────────────────────────────────────────────────────

func (s *Service) PastEmailLogs(ctx context.Context, userID string, page, limit int) ([]models.EmailLog, int64, error) {
	return s.emailLogRepo.List(ctx, userID, page, limit)
}

func (s *Service) PastEmailSummary(ctx context.Context, userID string) (map[string]int, error) {
	logs, _, err := s.emailLogRepo.List(ctx, userID, 1, 999999)
	if err != nil {
		return nil, err
	}
	m := map[string]int{"sent": 0, "delivered": 0, "bounced": 0, "failed": 0, "viewed": 0, "clicked": 0}
	for _, l := range logs {
		m["sent"]++
		if l.Delivered { m["delivered"]++ }
		if l.Bounced   { m["bounced"]++ }
		if l.Failed    { m["failed"]++ }
		if l.Viewed    { m["viewed"]++ }
		if l.Clicked   { m["clicked"]++ }
	}
	return m, nil
}

type LogGroup struct {
	Subject     string           `json:"subject"`
	FromAddress string           `json:"from_address"`
	Sent        int              `json:"sent"`
	Delivered   int              `json:"delivered"`
	Logs        []models.EmailLog `json:"logs"`
}

func (s *Service) PastEmailGrouped(ctx context.Context, userID string) ([]LogGroup, error) {
	logs, _, err := s.emailLogRepo.List(ctx, userID, 1, 999999)
	if err != nil {
		return nil, err
	}

	order := []string{}
	gmap  := map[string]*LogGroup{}
	for _, l := range logs {
		k := l.Subject
		if _, ok := gmap[k]; !ok {
			gmap[k] = &LogGroup{Subject: k, FromAddress: l.FromAddress}
			order = append(order, k)
		}
		g := gmap[k]
		g.Sent++
		if l.Delivered { g.Delivered++ }
		g.Logs = append(g.Logs, l)
	}

	out := make([]LogGroup, 0, len(order))
	for _, k := range order {
		out = append(out, *gmap[k])
	}
	return out, nil
}

// ─── helper ───────────────────────────────────────────────────────────────────

func pct(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return math.Round((float64(num)/float64(denom)*100)*100) / 100
}
