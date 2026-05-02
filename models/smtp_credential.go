// models/smtp_credential.go
package models

// TLS mode constants — match the SMTP config values in .env
type SmtpTLSMode = string

const (
	SmtpTLSNone     SmtpTLSMode = "NONE"
	SmtpTLSStartTLS SmtpTLSMode = "STARTTLS"
	SmtpTLSSSL      SmtpTLSMode = "SSL"
)

// SmtpCredential — a sender address a user can dispatch emails from.
//
// Frontend sees: id, sender_name, address, reply_to, sent_count, is_default
// Backend-only (json:"-"): mail_server, port, tls_mode, username, password
type SmtpCredential struct {
	BaseModel  `gorm:"embedded"`
	UserID     string `gorm:"column:user_id;type:varchar(36);not null;index"        json:"user_id"`
	SenderName string `gorm:"column:sender_name;type:varchar(200);not null"         json:"sender_name"`
	Address    string `gorm:"column:address;type:varchar(200);not null;uniqueIndex" json:"address"`
	ReplyTo    string `gorm:"column:reply_to;type:varchar(200)"                     json:"reply_to,omitempty"`
	SentCount  int    `gorm:"column:sent_count;default:0"                           json:"sent_count"`
	IsDefault  bool   `gorm:"column:is_default;default:false"                       json:"is_default"`
	// Server config — never sent to the frontend
	MailServer string `gorm:"column:mail_server;type:varchar(200);not null"         json:"-"`
	Port       int    `gorm:"column:port;default:587"                               json:"-"`
	TLSMode    string `gorm:"column:tls_mode;type:varchar(20);default:'STARTTLS'"   json:"-"` // NONE | STARTTLS | SSL
	Username   string `gorm:"column:username;type:varchar(200);not null"            json:"-"`
	Password   string `gorm:"column:password;type:varchar(500);not null"            json:"-"`
}

func (SmtpCredential) TableName() string { return "smtp_credentials" }
