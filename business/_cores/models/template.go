package models

import "time"

// EmailTemplate is the domain twin of the email_templates row. The JSON keys
// are byte-identical to the original persistence model so the wire contract the
// frontend binds to is unchanged.
//
// scope is strictly "system" or "personal":
//   - system   → created_by="SYSTEM", user_id="" — visible to everyone, editable
//     only by super admins.
//   - personal → created_by=user's name, user_id=owner uuid — visible only to
//     that user.
type EmailTemplate struct {
	BaseModel
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Scope   string `json:"scope"`
	// Channel lets one template table serve all channels. It defaults to "email"
	// so every existing template (and the JSON the saved-templates UI binds to)
	// is unchanged. For "sms" the plain Body is the message text; for "rcs" the
	// typed RCSBody carries the structured rich content and Body/Subject are unused.
	Channel    string      `json:"channel"`
	CreatedBy  string      `json:"created_by"`
	Body       string      `json:"body"`
	RCSBody    *RCSMessage `json:"rcs_body,omitempty"`
	Tags       []string    `json:"tags"`
	UsageCount int         `json:"usage_count"`
	UserID     string      `json:"user_id,omitempty"`
	LastUsedAt *time.Time  `json:"last_used_at,omitempty"`
}
