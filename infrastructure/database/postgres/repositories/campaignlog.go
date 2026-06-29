package repositories

import (
	"context"
	"strings"

	domain "email-service-app/business/_cores/models"
	pastcampaignscontracts "email-service-app/business/pastcampaigns/_shared/contracts"

	"gorm.io/gorm"
)

// CampaignLogRepo is the GORM-backed adapter for the Past Campaigns read port. It
// reads the per-recipient delivery records of BOTH channels through one
// projection: a UNION ALL of email_logs and message_logs onto a common column set,
// each branch LEFT JOINed to users for the sending actor's IR/name. The list,
// filter option-lists and detail modal all see this single unified log, so search /
// filter / sort / paginate happen in PostgreSQL (not by merging two reads in Go).
type CampaignLogRepo struct {
	db *gorm.DB
}

var _ pastcampaignscontracts.Reader = (*CampaignLogRepo)(nil)

// NewCampaignLogRepo adopts a live gorm handle.
func NewCampaignLogRepo(db *gorm.DB) *CampaignLogRepo {
	return &CampaignLogRepo{db: db}
}

// listLimitMax caps a single page (the keyset utility + page-size dropdown land in
// a later pass; until then offset paging is clamped here). Default falls to 50.
const listLimitMax = 1000

// unifiedLogFrom is the derived table behind every list/options read: the two
// per-recipient log tables projected onto one column set and concatenated. UNION
// ALL requires matching column order/types across both SELECTs, so email rows map
// from_address→sender, keep their subject, and expose clicked_at; message rows map
// sender→sender, project an empty subject, and expose read_at AS clicked_at. The
// (large) email body is deliberately excluded — the list never shows it; the
// detail modal fetches it per-row via GetLog. Both branches LEFT JOIN users so an
// actorless/legacy row still lists (blank IR/name) rather than vanishing.
const unifiedLogFrom = `
FROM (
	SELECT el.id, el.campaign_id, el.channel, el.provider, el.to_address,
	       el.serial_number, el.campaign_tag, el.from_address AS sender,
	       el.subject, '' AS preview, el.status, el.failed, el.error_reason,
	       el.sent_at, el.delivered_at, el.clicked_at, el.created_at,
	       COALESCE(u.ir_no, '') AS actor_ir, COALESCE(u.name, '') AS actor_name
	FROM email_logs el
	LEFT JOIN users u ON u.id = el.user_id
	UNION ALL
	SELECT ml.id, ml.campaign_id, ml.channel, ml.provider, ml.to_address,
	       ml.serial_number, ml.campaign_tag, ml.sender AS sender,
	       '' AS subject, ml.preview, ml.status, ml.failed, ml.error_reason,
	       ml.sent_at, ml.delivered_at, ml.read_at AS clicked_at, ml.created_at,
	       COALESCE(u.ir_no, '') AS actor_ir, COALESCE(u.name, '') AS actor_name
	FROM message_logs ml
	LEFT JOIN users u ON u.id = ml.user_id
) AS l`

// unifiedLogColumns is the outer projection (campaign_tag aliased to tag so GORM's
// naming strategy scans it onto UnifiedLog.Tag).
const unifiedLogColumns = `id, campaign_id, channel, provider, to_address, serial_number,
	campaign_tag AS tag, sender, subject, preview, status, failed, error_reason,
	sent_at, delivered_at, clicked_at, created_at, actor_ir, actor_name`

// ListLogs returns one filtered, sorted page of the unified log plus the total
// matching count. The filter predicates are bound parameters; only the ORDER BY
// column/direction come from a fixed whitelist, so the raw SQL carries no injection
// surface.
func (r *CampaignLogRepo) ListLogs(ctx context.Context, f pastcampaignscontracts.Filter) ([]pastcampaignscontracts.UnifiedLog, int64, error) {
	where, args := buildLogWhere(f)

	var total int64
	if err := r.db.WithContext(ctx).
		Raw("SELECT COUNT(*) "+unifiedLogFrom+where, args...).
		Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	limit := f.Limit
	if limit < 1 || limit > listLimitMax {
		limit = 50
	}
	offset := (page - 1) * limit

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	var rows []pastcampaignscontracts.UnifiedLog
	if err := r.db.WithContext(ctx).
		Raw("SELECT "+unifiedLogColumns+unifiedLogFrom+where+" "+orderClause(f.SortBy, f.SortDir)+" LIMIT ? OFFSET ?", listArgs...).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// buildLogWhere renders the WHERE clause (and its bind args) shared by the count +
// page queries from the optional filters. Zero-value filter fields are skipped, so
// an unfiltered list adds no predicate at all.
func buildLogWhere(f pastcampaignscontracts.Filter) (string, []interface{}) {
	var conds []string
	var args []interface{}

	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + s + "%"
		conds = append(conds, "(subject ILIKE ? OR campaign_tag ILIKE ? OR to_address ILIKE ? OR serial_number ILIKE ?)")
		args = append(args, like, like, like, like)
	}
	if f.ActorIR != "" {
		conds = append(conds, "actor_ir = ?")
		args = append(args, f.ActorIR)
	}
	if f.Tag != "" {
		conds = append(conds, "campaign_tag = ?")
		args = append(args, f.Tag)
	}
	if f.CampaignID != "" {
		conds = append(conds, "campaign_id = ?")
		args = append(args, f.CampaignID)
	}
	if f.Channel != "" {
		conds = append(conds, "channel = ?")
		args = append(args, f.Channel)
	}
	if f.Provider != "" {
		conds = append(conds, "provider = ?")
		args = append(args, f.Provider)
	}
	if f.Sender != "" {
		conds = append(conds, "sender = ?")
		args = append(args, f.Sender)
	}
	if f.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, f.Status)
	}
	if f.DateFrom != nil {
		conds = append(conds, "created_at >= ?")
		args = append(args, *f.DateFrom)
	}
	if f.DateTo != nil {
		conds = append(conds, "created_at <= ?")
		args = append(args, *f.DateTo)
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// orderClause maps the sort request onto a whitelisted column + direction (with a
// stable id tiebreaker so paging is deterministic). Unknown SortBy → newest-first
// by created_at, the natural Past Campaigns order.
func orderClause(sortBy, sortDir string) string {
	col := "created_at"
	switch sortBy {
	case "serial":
		col = "serial_number"
	case "actor":
		col = "actor_ir"
	}
	dir := "DESC"
	if strings.EqualFold(sortDir, "asc") {
		dir = "ASC"
	}
	return "ORDER BY " + col + " " + dir + ", id " + dir
}

// Options builds the filter dropdowns from distinct values across all campaigns.
// Tags + sender labels come from campaigns (one row per send, far fewer than
// per-recipient logs); actors come from the users who created those campaigns. Each
// list is capped at listLimitMax.
func (r *CampaignLogRepo) Options(ctx context.Context) (pastcampaignscontracts.Options, error) {
	var out pastcampaignscontracts.Options

	if err := r.db.WithContext(ctx).
		Raw("SELECT DISTINCT campaign_tag FROM campaigns WHERE campaign_tag <> '' ORDER BY campaign_tag LIMIT ?", listLimitMax).
		Scan(&out.Tags).Error; err != nil {
		return out, err
	}

	if err := r.db.WithContext(ctx).
		Raw("SELECT DISTINCT sender_address FROM campaigns WHERE sender_address <> '' ORDER BY sender_address LIMIT ?", listLimitMax).
		Scan(&out.Senders).Error; err != nil {
		return out, err
	}

	var actorRows []struct {
		IRNumber string `gorm:"column:ir_no"`
		Name     string `gorm:"column:name"`
	}
	if err := r.db.WithContext(ctx).
		Raw("SELECT DISTINCT u.ir_no, u.name FROM campaigns c JOIN users u ON u.id = c.user_id WHERE u.ir_no <> '' ORDER BY u.name LIMIT ?", listLimitMax).
		Scan(&actorRows).Error; err != nil {
		return out, err
	}
	out.Actors = make([]pastcampaignscontracts.Actor, len(actorRows))
	for i, a := range actorRows {
		out.Actors[i] = pastcampaignscontracts.Actor{IRNumber: a.IRNumber, Name: a.Name}
	}

	return out, nil
}

// GetLog fetches one row's full detail from the source table the channel selects:
// email → email_logs (subject + the sent HTML body), anything else → message_logs
// (preview as both preview and body). Returns ErrLogNotFound when no row matches.
func (r *CampaignLogRepo) GetLog(ctx context.Context, channel, id string) (pastcampaignscontracts.Detail, error) {
	var d pastcampaignscontracts.Detail

	var sql string
	if domain.NormalizeChannel(channel) == domain.ChannelEmail {
		sql = `SELECT el.id, el.campaign_id, el.channel, el.provider, el.to_address,
			el.serial_number, el.campaign_tag AS tag, el.from_address AS sender,
			el.subject, '' AS preview, el.body, el.status, el.failed, el.error_reason,
			el.sent_at, el.delivered_at, el.clicked_at, el.created_at,
			COALESCE(u.ir_no, '') AS actor_ir, COALESCE(u.name, '') AS actor_name
			FROM email_logs el LEFT JOIN users u ON u.id = el.user_id
			WHERE el.id = ? LIMIT 1`
	} else {
		sql = `SELECT ml.id, ml.campaign_id, ml.channel, ml.provider, ml.to_address,
			ml.serial_number, ml.campaign_tag AS tag, ml.sender AS sender,
			'' AS subject, ml.preview, ml.preview AS body, ml.status, ml.failed, ml.error_reason,
			ml.sent_at, ml.delivered_at, ml.read_at AS clicked_at, ml.created_at,
			COALESCE(u.ir_no, '') AS actor_ir, COALESCE(u.name, '') AS actor_name
			FROM message_logs ml LEFT JOIN users u ON u.id = ml.user_id
			WHERE ml.id = ? LIMIT 1`
	}

	if err := r.db.WithContext(ctx).Raw(sql, id).Scan(&d).Error; err != nil {
		return d, err
	}
	if d.ID == "" {
		return d, pastcampaignscontracts.ErrLogNotFound
	}
	return d, nil
}

// ListTagGroups returns the group-by-tag tab's top level: each distinct campaign
// tag with its campaign count, combined recipient + sent totals and most-recent
// send time, newest group first. Capped at listLimitMax distinct tags. Grouped over
// campaigns (one row per send), so it scales with the campaign count, not the
// per-recipient log volume.
func (r *CampaignLogRepo) ListTagGroups(ctx context.Context) ([]pastcampaignscontracts.TagGroup, error) {
	var groups []pastcampaignscontracts.TagGroup
	err := r.db.WithContext(ctx).
		Raw(`SELECT campaign_tag AS tag, COUNT(*) AS campaign_count,
			COALESCE(SUM(total), 0) AS recipients, COALESCE(SUM(sent_count), 0) AS sent,
			MAX(COALESCE(queued_at, created_at)) AS last_sent_at
			FROM campaigns WHERE campaign_tag <> ''
			GROUP BY campaign_tag ORDER BY last_sent_at DESC NULLS LAST LIMIT ?`,
			listLimitMax).
		Scan(&groups).Error
	return groups, err
}

// ListCampaignsByTag returns one page of the campaigns under a tag (the drill-down
// from a tag group), newest first, plus the total count. limit is clamped to [1,
// listLimitMax] → 50.
func (r *CampaignLogRepo) ListCampaignsByTag(ctx context.Context, tag string, page, limit int) ([]pastcampaignscontracts.CampaignSummary, int64, error) {
	where := " WHERE campaign_tag = ?"
	args := []interface{}{tag}

	var total int64
	if err := r.db.WithContext(ctx).
		Raw("SELECT COUNT(*) FROM campaigns"+where, args...).
		Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > listLimitMax {
		limit = 50
	}
	offset := (page - 1) * limit

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	var rows []pastcampaignscontracts.CampaignSummary
	if err := r.db.WithContext(ctx).
		Raw(`SELECT id, campaign_tag AS tag, channel, provider, subject, sender_address,
			mode, total, sent_count, status, created_at
			FROM campaigns`+where+` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, listArgs...).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
