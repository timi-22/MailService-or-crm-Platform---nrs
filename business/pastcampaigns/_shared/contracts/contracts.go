// Package contracts declares the pastcampaigns feature's OWNED read port — the
// unified Past Campaigns view over BOTH email_logs and message_logs. One concrete
// adapter (CampaignLogRepo) backs it; the list / options / detail use-cases depend
// only on this interface, expressed in domain terms. Email rows carry a Subject +
// HTML Body; SMS/RCS rows carry a Preview instead. The Channel field says which
// table a row came from, and is the key the detail + retry paths use to address
// the right source table.
package contracts

import (
	"context"
	"errors"
	"time"
)

// ErrLogNotFound is returned by GetLog when no row matches the (channel, id).
var ErrLogNotFound = errors.New("log not found")

// UnifiedLog is one row of the Past Campaigns list: a per-recipient delivery
// record projected from either email_logs or message_logs (Channel says which),
// enriched with the sending actor's IR number + name (JOIN users). It deliberately
// omits the (potentially large) email body — the list never needs it; the detail
// modal fetches it via GetLog.
type UnifiedLog struct {
	ID           string     `json:"id"`
	CampaignID   string     `json:"campaign_id"`
	Channel      string     `json:"channel"`
	Provider     string     `json:"provider"`
	ToAddress    string     `json:"to_address"`
	SerialNumber string     `json:"serial_number"`
	Tag          string     `json:"campaign_tag"`
	Sender       string     `json:"sender"`
	Subject      string     `json:"subject"`
	Preview      string     `json:"preview"`
	Status       string     `json:"status"`
	Failed       bool       `json:"failed"`
	ErrorReason  string     `json:"error_reason"`
	SentAt       *time.Time `json:"sent_at"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	ClickedAt    *time.Time `json:"clicked_at"`
	CreatedAt    time.Time  `json:"created_at"`
	ActorIR      string     `json:"actor_ir"`
	ActorName    string     `json:"actor_name"`
}

// Detail is the detail-modal projection: a UnifiedLog plus the full message body
// exactly as sent (email: the tracking-injected HTML; sms/rcs: the rendered text).
type Detail struct {
	UnifiedLog
	Body string `json:"body"`
}

// Filter is the whitelisted query behind the list tab. Zero-value fields are
// ignored. SortBy ∈ {serial, actor} (anything else → newest-first by created_at);
// SortDir ∈ {asc, desc} (default desc). Search matches subject, campaign tag,
// recipient address OR recipient serial (case-insensitive, substring).
type Filter struct {
	Search     string
	ActorIR    string
	Tag        string
	CampaignID string // group-by-tag drill-down: one campaign's recipients
	Channel    string
	Provider   string
	Sender     string
	Status     string
	DateFrom   *time.Time
	DateTo     *time.Time
	SortBy     string
	SortDir    string
	Page       int
	Limit      int
}

// Actor is one entry of the actor filter option-list (a distinct sending user).
type Actor struct {
	IRNumber string `json:"ir_no"`
	Name     string `json:"name"`
}

// Options carries the filter dropdown lists, each built from distinct DB values:
// campaign tags, sending actors, sender labels.
type Options struct {
	Tags    []string `json:"tags"`
	Actors  []Actor  `json:"actors"`
	Senders []string `json:"senders"`
}

// TagGroup is one row of the group-by-tag tab: a distinct campaign tag with the
// number of campaigns (sends) under it, their combined recipient + sent totals,
// and the most recent send time (for newest-first ordering).
type TagGroup struct {
	Tag           string     `json:"campaign_tag"`
	CampaignCount int64      `json:"campaign_count"`
	Recipients    int64      `json:"recipients"`
	Sent          int64      `json:"sent"`
	LastSentAt    *time.Time `json:"last_sent_at"`
}

// CampaignSummary is one campaign row in the group-by-tag drill-down: identity,
// channel, the progress counters and status, and when it was created.
type CampaignSummary struct {
	ID            string    `json:"id"`
	Tag           string    `json:"campaign_tag"`
	Channel       string    `json:"channel"`
	Provider      string    `json:"provider"`
	Subject       string    `json:"subject"`
	SenderAddress string    `json:"sender_address"`
	Mode          string    `json:"mode"`
	Total         int       `json:"total"`
	SentCount     int       `json:"sent_count"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// Reader is the Past Campaigns read port. ListLogs returns one filtered, sorted
// page of the unified log + the total row count; Options builds the filter
// dropdowns; GetLog fetches one row's full detail (channel selects the source
// table). ListTagGroups + ListCampaignsByTag back the group-by-tag tab: the
// distinct tags (≤1000) and one tag's campaigns (paginated).
type Reader interface {
	ListLogs(ctx context.Context, f Filter) ([]UnifiedLog, int64, error)
	Options(ctx context.Context) (Options, error)
	GetLog(ctx context.Context, channel, id string) (Detail, error)
	ListTagGroups(ctx context.Context) ([]TagGroup, error)
	ListCampaignsByTag(ctx context.Context, tag string, page, limit int) ([]CampaignSummary, int64, error)
}
