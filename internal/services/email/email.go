// internal/services/email/email.go
package email_service

import (
	"context"
	"fmt"
	"mime/multipart"
	"net"
	"strings"
	"sync"
	"time"

	attachment_repo "email-service-app/internal/repositories/attachment"
	campaign_repo "email-service-app/internal/repositories/campaign"
	email_log_repo "email-service-app/internal/repositories/email_log"
	recipient_repo "email-service-app/internal/repositories/recipient"
	smtp_cred_repo "email-service-app/internal/repositories/smtp_cred"
	template_repo "email-service-app/internal/repositories/template"
	tracking_service "email-service-app/internal/services/tracking"
	"email-service-app/models"
	"email-service-app/pkg/config"
	"email-service-app/pkg/storage/minio"
	"email-service-app/pkg/storage/rabbitmq"
	"email-service-app/pkg/storage/redis"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Service orchestrates the dispatch pipeline:
//  1. Validate request
//  2. Create Campaign record in Postgres
//  3. Create one EmailLog row per recipient (status="queued")
//  4. Publish one RabbitMQ EmailJob per recipient (contains smtp creds + minio refs)
//  5. Return job_id + SSE URL to the caller
//
// The SMTP worker (cmd/worker) consumes the queue, does the actual sending,
// and updates the EmailLog + publishes SSE progress events.
type Service struct {
	logger         *zap.Logger
	config         *config.Configuration
	db             *gorm.DB
	redis          *redis.Client
	rabbit         *rabbitmq.Client
	minio          *minio.Client
	smtpCredRepo   *smtp_cred_repo.Repository
	emailLogRepo   *email_log_repo.Repository
	campaignRepo   *campaign_repo.Repository
	templateRepo   *template_repo.Repository
	attachmentRepo *attachment_repo.Repository
	recipientRepo  *recipient_repo.Repository
	trackingSvc    *tracking_service.Service
}

func New(
	logger *zap.Logger,
	cfg *config.Configuration,
	db *gorm.DB,
	redisClient *redis.Client,
	rabbitClient *rabbitmq.Client,
	minioClient *minio.Client,
	smtpCredRepo *smtp_cred_repo.Repository,
	emailLogRepo *email_log_repo.Repository,
	campaignRepo *campaign_repo.Repository,
	templateRepo *template_repo.Repository,
	attachmentRepo *attachment_repo.Repository,
	recipientRepo *recipient_repo.Repository,
	trackingSvc *tracking_service.Service,
) *Service {
	return &Service{
		logger: logger, config: cfg, db: db,
		redis: redisClient, rabbit: rabbitClient, minio: minioClient,
		smtpCredRepo: smtpCredRepo, emailLogRepo: emailLogRepo,
		campaignRepo: campaignRepo, templateRepo: templateRepo,
		attachmentRepo: attachmentRepo, recipientRepo: recipientRepo,
		trackingSvc: trackingSvc,
	}
}

// publicresolver, bypassing local machine's dns rather local settings.
var publicResolver = &net.Resolver{
	PreferGo: true,
	Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{Timeout: 5 * time.Second}
		return d.DialContext(ctx, network, "8.8.8.8:53")
	},
}

// ─── Senders ──────────────────────────────────────────────────────────────────

// ListSenders returns SMTP credentials for the current user.
// Backend fields (password etc.) are excluded via json:"-".
func (s *Service) ListSenders(ctx context.Context, userID string) ([]models.SmtpCredential, error) {
	return s.smtpCredRepo.ListByUser(ctx, userID)
}

// ─── Recipients ───────────────────────────────────────────────────────────────

// SearchRecipients searches the recipients table by email, name (1stparam), or TIN (2ndparam).
func (s *Service) SearchRecipients(ctx context.Context, q string, limit int) ([]models.Recipient, error) {
	return s.recipientRepo.Search(ctx, q, limit)
}

// ValidateRecipients performs real validation on each email address:
//
//  1. Format check — RFC-5321-flavoured: local part exists, @ present,
//     domain part has at least one dot, TLD is at least 2 chars, no spaces.
//
//  2. DB history check — if the address has 3 or more bounced/failed
//     send attempts recorded in email_logs, it is flagged as not deliverable.
//
//  3. DNS A/AAAA check — net.LookupHost on the domain must return at least
//     one record.  If the lookup fails the domain does not exist in DNS.
//
//  4. MX record check — net.LookupMX must return at least one record.
//     A domain without MX records cannot receive email.
//
// Validation runs concurrently (one goroutine per address, capped at 20) and
// preserves the original input order in the response.
//
// Response shape matches the mock exactly:
//
//	valid:   [ {email} ]
//	invalid: [ {email, reason, code} ]
func (s *Service) ValidateRecipients(ctx context.Context, emails []string) (valid []map[string]string, invalid []map[string]interface{}) {
	// Concurrency cap — DNS lookups can be slow; 20 goroutines is plenty.
	sem := make(chan struct{}, 20)
	results := make([]validationResult, len(emails))
	var wg sync.WaitGroup

	for i, raw := range emails {
		wg.Add(1)
		go func(idx int, raw string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			email := strings.TrimSpace(strings.ToLower(raw))
			results[idx] = validateSingleEmail(ctx, s.emailLogRepo, idx, email)
		}(i, raw)
	}

	wg.Wait()

	for _, r := range results {
		if r.ok {
			valid = append(valid, map[string]string{"email": r.email})
		} else {
			invalid = append(invalid, map[string]interface{}{
				"email":  r.email,
				"reason": r.reason,
				"code":   r.code,
			})
		}
	}
	return
}

// nonDeliveryThreshold is the number of bounced/failed sends after which
// an address is considered not deliverable.
const nonDeliveryThreshold int64 = 3

// validationResult holds the outcome of validating one email address.
type validationResult struct {
	idx    int
	email  string
	ok     bool
	reason string
	code   int
}

// validateSingleEmail runs all four checks for one address.
func validateSingleEmail(ctx context.Context, logRepo *email_log_repo.Repository, idx int, email string) validationResult {
	// ── 1. Format ──────────────────────────────────────────────────────────
	if reason, ok := checkFormat(email); !ok {
		return validationResult{idx: idx, email: email, ok: false, reason: reason, code: 550}
	}

	// Extract domain (safe — format check guarantees @ exists)
	at := strings.LastIndex(email, "@")
	domain := email[at+1:]

	// ── 2. DB history (non-delivery count) ────────────────────────────────
	if logRepo != nil {
		count, err := logRepo.CountNonDelivered(ctx, email)
		if err == nil && count >= nonDeliveryThreshold {
			return validationResult{
				idx: idx, email: email, ok: false,
				reason: fmt.Sprintf("not deliverable (%d)", count),
				code:   551,
			}
		}
	}

	// ── 3. DNS existence check ────────────────────────────────────────────
	addrs, err := publicResolver.LookupHost(ctx, domain)
	if err != nil || len(addrs) == 0 {
		return validationResult{idx: idx, email: email, ok: false, reason: "dns doesn't exist", code: 553}
	}

	// ── 4. MX record check ────────────────────────────────────────────────
	mxRecords, err := publicResolver.LookupMX(ctx, domain)
	if err != nil || len(mxRecords) == 0 {
		return validationResult{idx: idx, email: email, ok: false, reason: "mxrecord doesn't exist", code: 553}
	}

	// MX records confirmed — log their priorities at debug level if needed
	for _, mx := range mxRecords {
		_ = mx.Host // e.g. "alt1.gmail-smtp-in.l.google.com."
	}

	return validationResult{idx: idx, email: email, ok: true}
}

// checkFormat validates email format:
//   - must contain exactly one @ that is not the first or last character
//   - local part must be non-empty
//   - domain must have at least one dot
//   - TLD must be at least 2 characters
//   - no whitespace anywhere
//   - total length 6–254 characters (RFC 5321 §4.5.3)
func checkFormat(email string) (reason string, ok bool) {
	if len(email) < 6 || len(email) > 254 {
		return "invalid format", false
	}
	if strings.ContainsAny(email, " \t\r\n") {
		return "invalid format", false
	}

	at := strings.LastIndex(email, "@")
	if at < 1 || at == len(email)-1 {
		return "invalid format", false
	}

	local := email[:at]
	domain := email[at+1:]

	if len(local) == 0 || len(local) > 64 {
		return "invalid format", false
	}
	if len(domain) == 0 {
		return "invalid format", false
	}

	// Domain must have at least one dot and the TLD must be >= 2 chars
	dotIdx := strings.LastIndex(domain, ".")
	if dotIdx < 1 {
		return "invalid format", false
	}
	tld := domain[dotIdx+1:]
	if len(tld) < 2 {
		return "invalid format", false
	}

	// No consecutive dots allowed in domain
	if strings.Contains(domain, "..") {
		return "invalid format", false
	}

	return "", true
}

// ─── Attachments ─────────────────────────────────────────────────────────────

// UploadAttachmentResult is returned per file after a successful upload.
type UploadAttachmentResult struct {
	ID        string `json:"id"`
	FileName  string `json:"file_name"`
	FileSize  int64  `json:"file_size"`
	ObjectKey string `json:"object_key"`
}

// UploadAttachments stores files in MinIO and saves metadata to the attachments table.
// Returns the attachment metadata so the frontend can include the IDs in the dispatch request.
func (s *Service) UploadAttachments(ctx context.Context, userID, jobID string, files []*multipart.FileHeader) ([]UploadAttachmentResult, error) {
	var results []UploadAttachmentResult

	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			return nil, fmt.Errorf("open file %s: %w", fh.Filename, err)
		}

		// Build a unique object key: attachments/<userID>/<uuid>_<filename>
		objectKey := fmt.Sprintf("attachments/%s/%s_%s", userID, generateID(), fh.Filename)
		contentType := fh.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		uploadResult, err := s.minio.UploadFile(ctx, objectKey, contentType, f, fh.Size)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("upload %s to MinIO: %w", fh.Filename, err)
		}

		// Save metadata to DB
		att := &models.Attachment{
			CampaignID:  jobID, // may be empty for pre-upload; updated at dispatch
			UserID:      userID,
			Bucket:      uploadResult.Bucket,
			ObjectKey:   uploadResult.ObjectKey,
			FileName:    fh.Filename,
			FileSize:    fh.Size,
			ContentType: contentType,
		}
		if err := s.attachmentRepo.Create(ctx, att); err != nil {
			return nil, fmt.Errorf("save attachment metadata: %w", err)
		}

		results = append(results, UploadAttachmentResult{
			ID:        att.ID,
			FileName:  att.FileName,
			FileSize:  att.FileSize,
			ObjectKey: att.ObjectKey,
		})
	}

	return results, nil
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// ─── Dispatch ─────────────────────────────────────────────────────────────────

// DispatchRequest matches the mock's dispatchReq body exactly.
type DispatchRequest struct {
	SenderID      string                   `json:"sender_id"`
	SenderAddress string                   `json:"sender_address" validate:"required,email"`
	ReplyTo       string                   `json:"reply_to"`
	Subject       string                   `json:"subject"        validate:"required"`
	Body          string                   `json:"body"           validate:"required"`
	Mode          string                   `json:"mode"` // "single" | "bulk"
	JobID         string                   `json:"job_id"`
	Total         int                      `json:"total"`
	Recipients    []map[string]interface{} `json:"recipients"     validate:"required,min=1"`
	// AttachmentIDs are the IDs returned by the upload-attachments endpoint.
	// If present, the worker will fetch these files from MinIO and attach them inline.
	AttachmentIDs []string `json:"attachment_ids,omitempty"`
}

// Dispatch creates the Campaign + EmailLog rows then publishes one job per
// recipient to RabbitMQ. This returns immediately; the actual SMTP sending
// happens asynchronously in the worker.
func (s *Service) Dispatch(ctx context.Context, userID string, req *DispatchRequest) (jobID, sseURL string, total int, err error) {
	// Generate a job ID if the client didn't provide one
	if req.JobID == "" {
		req.JobID = fmt.Sprintf("job_%d", time.Now().UnixMilli())
	}
	jobID = req.JobID
	total = len(req.Recipients)

	if req.Mode == "" {
		req.Mode = "single"
	}
	replyTo := req.ReplyTo
	if replyTo == "" {
		replyTo = req.SenderAddress
	}

	// ── Fetch SMTP credential (for worker job) ────────────────────────────
	var cred *models.SmtpCredential
	if req.SenderID != "" {
		cred, _ = s.smtpCredRepo.FindBySenderID(ctx, req.SenderID)
	}
	// cred may be nil in dev/mock mode — worker handles that gracefully

	// ── Create Campaign record ────────────────────────────────────────────
	now := time.Now()
	campaign := &models.Campaign{
		UserID:        userID,
		SenderAddress: req.SenderAddress,
		ReplyTo:       replyTo,
		Subject:       req.Subject,
		Body:          req.Body,
		Mode:          req.Mode,
		JobID:         jobID,
		Total:         total,
		Status:        "queued",
		QueuedAt:      &now,
	}
	if cred != nil {
		campaign.SenderID = cred.ID
	}
	if err = s.campaignRepo.Create(ctx, campaign); err != nil {
		return "", "", 0, fmt.Errorf("create campaign: %w", err)
	}

	// ── Load attachment refs if attachment_ids were provided ──────────────
	var attachRefs []rabbitmq.AttachmentRef
	hasAttachment := false
	if len(req.AttachmentIDs) > 0 {
		for _, attID := range req.AttachmentIDs {
			// Find attachment metadata in DB
			atts, _ := s.attachmentRepo.FindByCampaign(ctx, attID)
			if len(atts) == 0 {
				// Try direct lookup by ID
				var att models.Attachment
				if err := s.db.WithContext(ctx).First(&att, "id = ?", attID).Error; err == nil {
					// Update the attachment's campaign_id to link it
					s.db.WithContext(ctx).Model(&att).UpdateColumn("campaign_id", campaign.ID)
					attachRefs = append(attachRefs, rabbitmq.AttachmentRef{
						FileID:    att.ID,
						Bucket:    att.Bucket,
						ObjectKey: att.ObjectKey,
						FileName:  att.FileName,
						Size:      att.FileSize,
					})
				}
			} else {
				for _, att := range atts {
					attachRefs = append(attachRefs, rabbitmq.AttachmentRef{
						FileID:    att.ID,
						Bucket:    att.Bucket,
						ObjectKey: att.ObjectKey,
						FileName:  att.FileName,
						Size:      att.FileSize,
					})
				}
			}
		}
		hasAttachment = len(attachRefs) > 0
		// Update campaign has_attachment flag
		if hasAttachment {
			s.db.WithContext(ctx).Model(campaign).UpdateColumn("has_attachment", true)
		}
	}

	// ── Create EmailLog rows + publish jobs ───────────────────────────────
	// We batch-insert all EmailLog rows first (one INSERT per row is fine at
	// ≤50k emails) then publish to Rabbit. This way the worker can update
	// existing rows instead of creating new ones.
	for i, r := range req.Recipients {
		toEmail, _ := r["email"].(string)
		if toEmail == "" {
			continue
		}

		// Fall back to the campaign-level Subject/Body if not provided.
		recipSubj, _ := r["subject"].(string)
		recipBody, _ := r["body"].(string)
		if recipSubj == "" {
			recipSubj = req.Subject
		}
		if recipBody == "" {
			recipBody = req.Body
		}

		// Flatten nested params so applyParams can find @1stparam etc.
		if nestedParams, ok := r["params"].(map[string]interface{}); ok {
			for k, v := range nestedParams {
				if _, exists := r[k]; !exists {
					r[k] = v
				}
			}
		}

		subj := applyParams(recipSubj, r)
		body := applyParams(recipBody, r)

		// ── Create EmailLog row ─────────────────────────────────────────
		logRow := &models.EmailLog{
			CampaignID:    campaign.ID,
			UserID:        userID,
			FromAddress:   req.SenderAddress,
			ReplyTo:       replyTo,
			ToAddress:     toEmail,
			Subject:       subj,
			HasAttachment: hasAttachment,
			Status:        "queued",
		}
		sentAt := time.Now()
		logRow.SentAt = &sentAt
		if err := s.emailLogRepo.Create(ctx, logRow); err != nil {
			s.logger.Warn("failed to create email log row",
				zap.String("job_id", jobID),
				zap.String("to", toEmail),
				zap.Error(err),
			)
			continue
		}

		// ── Inject open/click tracking into this recipient's body ───────
		// We do this AFTER EmailLog is created so we have the real log ID.
		trackedBody := body
		if s.trackingSvc != nil {
			trackedBody = s.trackingSvc.InjectTracking(body, logRow.ID)
		}

		// ── Build RabbitMQ job ──────────────────────────────────────────
		job := rabbitmq.EmailJob{
			JobID:       jobID,
			CampaignID:  campaign.ID,
			EmailLogID:  logRow.ID,
			ToEmail:     toEmail,
			FromEmail:   req.SenderAddress,
			ReplyTo:     replyTo,
			Subject:     subj,
			HTMLBody:    trackedBody,
			Attachments: attachRefs,
			CreatedAt:   time.Now(),
			RetryCount:  0,
			MaxRetries:  2,
		}
		if cred != nil {
			job.FromName = cred.SenderName
			job.SMTPServer = cred.MailServer
			job.SMTPPort = cred.Port
			job.SMTPUsername = cred.Username
			job.SMTPPassword = cred.Password
			job.TLSMode = cred.TLSMode
		}

		// Inject recipient index for mock mode determinism
		// (worker reads this from the job metadata field)
		job.RetryCount = i // reused as index in mock; worker resets on first attempt

		if pubErr := s.rabbit.PublishEmailJob(ctx, &job); pubErr != nil {
			s.logger.Warn("failed to publish email job",
				zap.String("job_id", jobID),
				zap.String("to", toEmail),
				zap.Error(pubErr),
			)
		}
	}

	// Increment sender's sent_count
	if cred != nil {
		go s.smtpCredRepo.IncrementSentCount(context.Background(), cred.ID) //nolint:errcheck
	}

	sseURL = fmt.Sprintf("/api/v1/send-email/stream/%s?total=%d", jobID, total)
	s.logger.Info("dispatch queued",
		zap.String("job_id", jobID),
		zap.String("user_id", userID),
		zap.Int("total", total),
		zap.String("mode", req.Mode),
	)
	return jobID, sseURL, total, nil
}

// ─── Template meta (mock-matching endpoints) ──────────────────────────────────

// QueryDetails returns the full merge-field list matching the mock's
// /api/v1/templates/meta/query-details response.
func QueryDetails() map[string]interface{} {
	ordinals := []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
		"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
		"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}

	fields := []map[string]string{}
	for i := 1; i <= 30; i++ {
		fields = append(fields, map[string]string{
			"key":      fmt.Sprintf("@%sparam", ordinals[i]),
			"label":    fmt.Sprintf("%s Parameter", ordinals[i]),
			"example":  fmt.Sprintf("Sample value %d", i),
			"category": "params",
		})
	}

	now := time.Now()
	monthFmt := "January 2006"

	dateFields := [][]string{
		{"@today", "Today", now.Format("02 Jan 2006"), "date"},
		{"@today+1", "Today + 1 day", now.AddDate(0, 0, 1).Format("02 Jan 2006"), "date"},
		{"@today+7", "Today + 7 days", now.AddDate(0, 0, 7).Format("02 Jan 2006"), "date"},
		{"@today+14", "Today + 14 days", now.AddDate(0, 0, 14).Format("02 Jan 2006"), "date"},
		{"@today+21", "Today + 21 days", now.AddDate(0, 0, 21).Format("02 Jan 2006"), "date"},
		{"@today+30", "Today + 30 days", now.AddDate(0, 0, 30).Format("02 Jan 2006"), "date"},
		{"@today-1", "Today - 1 day", now.AddDate(0, 0, -1).Format("02 Jan 2006"), "date"},
		{"@today-7", "Today - 7 days", now.AddDate(0, 0, -7).Format("02 Jan 2006"), "date"},
		{"@today-14", "Today - 14 days", now.AddDate(0, 0, -14).Format("02 Jan 2006"), "date"},
		{"@today-21", "Today - 21 days", now.AddDate(0, 0, -21).Format("02 Jan 2006"), "date"},
		{"@today-30", "Today - 30 days", now.AddDate(0, 0, -30).Format("02 Jan 2006"), "date"},
		{"@this_month", "This month", now.Format(monthFmt), "month"},
		{"@this_month+1", "Month + 1", now.AddDate(0, 1, 0).Format(monthFmt), "month"},
		{"@this_month+3", "Month + 3", now.AddDate(0, 3, 0).Format(monthFmt), "month"},
		{"@this_month+9", "Month + 9", now.AddDate(0, 9, 0).Format(monthFmt), "month"},
		{"@this_month+12", "Month + 12", now.AddDate(0, 12, 0).Format(monthFmt), "month"},
		{"@this_month-1", "Month - 1", now.AddDate(0, -1, 0).Format(monthFmt), "month"},
		{"@this_month-3", "Month - 3", now.AddDate(0, -3, 0).Format(monthFmt), "month"},
		{"@this_month-9", "Month - 9", now.AddDate(0, -9, 0).Format(monthFmt), "month"},
		{"@this_month-12", "Month - 12", now.AddDate(0, -12, 0).Format(monthFmt), "month"},
		{"@this_year", "This year", fmt.Sprintf("%d", now.Year()), "year"},
		{"@this_year+1", "Year + 1", fmt.Sprintf("%d", now.Year()+1), "year"},
		{"@this_year+3", "Year + 3", fmt.Sprintf("%d", now.Year()+3), "year"},
		{"@this_year+5", "Year + 5", fmt.Sprintf("%d", now.Year()+5), "year"},
		{"@this_year-1", "Year - 1", fmt.Sprintf("%d", now.Year()-1), "year"},
		{"@this_year-3", "Year - 3", fmt.Sprintf("%d", now.Year()-3), "year"},
		{"@this_year-5", "Year - 5", fmt.Sprintf("%d", now.Year()-5), "year"},
	}
	for _, d := range dateFields {
		fields = append(fields, map[string]string{
			"key": d[0], "label": d[1], "example": d[2], "category": d[3],
		})
	}
	return map[string]interface{}{"success": true, "fields": fields}
}

// PreviewSampleData returns the full sample token map for template preview.
func PreviewSampleData(dateFormat string) map[string]interface{} {
	if dateFormat == "" {
		dateFormat = "02 Jan 2006"
	}
	// Only accept known formats
	switch dateFormat {
	case "02/01/2006", "01/02/2006", "2006-01-02", "January 02, 2006", "02 January 2006":
	default:
		dateFormat = "02 Jan 2006"
	}
	ordinals := []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
		"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
		"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}
	now := time.Now()
	sample := map[string]interface{}{
		"@1stparam": "John Doe Enterprises Ltd", "@2ndparam": "12345678-0001",
		"@3rdparam": "Lagos Mainland", "@4thparam": "12 Broad Street, Lagos Island",
		"@5thparam": "January 2025", "@6thparam": "NGN 450,000.00",
		"@7thparam": now.Format(dateFormat), "@8thparam": "REF-2026-04-9821",
		"@9thparam": "Senior Director", "@10thparam": "IT Infrastructure",
		"@today":         now.Format(dateFormat),
		"@today+1":       now.AddDate(0, 0, 1).Format(dateFormat),
		"@today+7":       now.AddDate(0, 0, 7).Format(dateFormat),
		"@today+14":      now.AddDate(0, 0, 14).Format(dateFormat),
		"@today+21":      now.AddDate(0, 0, 21).Format(dateFormat),
		"@today+30":      now.AddDate(0, 0, 30).Format(dateFormat),
		"@today-1":       now.AddDate(0, 0, -1).Format(dateFormat),
		"@today-7":       now.AddDate(0, 0, -7).Format(dateFormat),
		"@today-14":      now.AddDate(0, 0, -14).Format(dateFormat),
		"@today-21":      now.AddDate(0, 0, -21).Format(dateFormat),
		"@today-30":      now.AddDate(0, 0, -30).Format(dateFormat),
		"@this_month":    now.Format("January 2006"),
		"@this_month+1":  now.AddDate(0, 1, 0).Format("January 2006"),
		"@this_month+3":  now.AddDate(0, 3, 0).Format("January 2006"),
		"@this_month+9":  now.AddDate(0, 9, 0).Format("January 2006"),
		"@this_month+12": now.AddDate(0, 12, 0).Format("January 2006"),
		"@this_month-1":  now.AddDate(0, -1, 0).Format("January 2006"),
		"@this_month-3":  now.AddDate(0, -3, 0).Format("January 2006"),
		"@this_month-9":  now.AddDate(0, -9, 0).Format("January 2006"),
		"@this_month-12": now.AddDate(0, -12, 0).Format("January 2006"),
		"@this_year":     fmt.Sprintf("%d", now.Year()),
		"@this_year+1":   fmt.Sprintf("%d", now.Year()+1),
		"@this_year+3":   fmt.Sprintf("%d", now.Year()+3),
		"@this_year+5":   fmt.Sprintf("%d", now.Year()+5),
		"@this_year-1":   fmt.Sprintf("%d", now.Year()-1),
		"@this_year-3":   fmt.Sprintf("%d", now.Year()-3),
		"@this_year-5":   fmt.Sprintf("%d", now.Year()-5),
	}
	for i := 11; i <= 30; i++ {
		sample[fmt.Sprintf("@%sparam", ordinals[i])] = fmt.Sprintf("Value %d", i)
	}
	return sample
}

// ─── Token substitution ───────────────────────────────────────────────────────

var ordinals = []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
	"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
	"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}

// applyParams replaces @Nparam tokens in text with values from the recipient map.
func applyParams(text string, params map[string]interface{}) string {
	out := text
	// Replace in descending key length to avoid partial matches (e.g. @1stparam before @1st)
	for i := 30; i >= 1; i-- {
		key := fmt.Sprintf("@%sparam", ordinals[i])
		paramKey := fmt.Sprintf("%sparam", ordinals[i])
		if v, ok := params[paramKey]; ok {
			out = strings.ReplaceAll(out, key, fmt.Sprintf("%v", v))
		}
	}
	now := time.Now()
	out = strings.ReplaceAll(out, "@today", now.Format("02 Jan 2006"))
	return out
}

// ─── Campaign repo helper (used by setup.go wiring) ──────────────────────────

// UpdateCampaignStatus updates the status of a campaign.
func (s *Service) UpdateCampaignStatus(ctx context.Context, campaignID, status string) {
	s.db.WithContext(ctx).
		Model(&models.Campaign{}).
		Where("id = ?", campaignID).
		UpdateColumn("status", status)
}

// ─── unused import keep ───────────────────────────────────────────────────────
