// Package config is the single source of runtime configuration. It is the one
// place that reads the process environment; every other package depends on the
// loaded *Configuration value so the .env-provided values always win and code
// only supplies fallbacks for keys the environment omits.
package config

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"email-service-app/infrastructure/claims"

	"go.uber.org/zap"
)

var (
	once sync.Once
	cfg  *Configuration
)

// ─── Top-level ────────────────────────────────────────────────────────────────

type Configuration struct {
	Server     ServerConfig
	App        AppConfig
	Database   DatabaseConfig
	Redis      RedisConfig
	RabbitMQ   RabbitMQConfig
	Minio      MinioConfig
	SMTP       SMTPConfig
	Mailgun    MailgunConfig
	SMS        SMSConfig
	RCS        RCSConfig
	SSO        SSOConfig
	JWT        JWTConfig
	Security   SecurityConfig
	Claims     ClaimsConfig
	DataSource DataSourceConfig
	Cron       CronConfig
	Attachment AttachmentConfig
	Template   TemplateConfig
	SSE        SSEConfig
	RateLimit  RateLimitConfig
	CORS       CORSConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type AppConfig struct {
	Name        string
	Mode        string
	URL         string
	ServiceName string
	EurekaURL   string
	SeedData    bool
	// DevLogin enables the POST /api/v1/auth/dev-login bypass that issues a signed
	// token pair for the seeded test user without WSO2 (the FE "skip sign-in"
	// button). Defaults on for local/demo use; set DEV_LOGIN_ENABLED=false in prod.
	DevLogin bool
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
	TimeZone string
	// LogLevel tunes GORM's SQL log volume (PG_LOG_LEVEL: silent|error|warn|info).
	// Empty falls back to a mode default (development → warn, otherwise silent).
	// "info" logs every statement; "error" drops even the slow-query warnings.
	LogLevel string
	// Connection-pool tuning — the "performant db" recipe applied in
	// postgres/connection.go (mirrors the org-standard go-storage-config defaults:
	// 30 open / 15 idle, 40m max lifetime, 20m max idle time).
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	// Token TTLs — stored in Redis and survive restarts (AOF persistence)
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type RabbitMQConfig struct {
	Host       string
	Port       int
	User       string
	Password   string
	VHost      string
	EmailQueue string
	// MessageQueue carries SMS + RCS jobs (the non-email channels), consumed by
	// the same worker on a second consumer. Email keeps its own EmailQueue so its
	// pipeline is byte-for-byte unchanged.
	MessageQueue    string
	DeadLetterQueue string
	// Queue-hardening tunables (applied in rabbitmq/connection.go). PrefetchCount
	// bounds how many unacked messages the broker pushes to a consumer (0 =
	// unlimited); Heartbeat keeps the TCP connection liveness-checked so a dead
	// broker is detected promptly.
	PrefetchCount int
	Heartbeat     time.Duration
}

type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	BucketName      string
}

type SMTPConfig struct {
	DefaultServer    string
	DefaultPort      int
	DefaultUsername  string
	DefaultPassword  string
	DefaultTLSMode   string
	DefaultFromEmail string
	DefaultFromName  string
	// Rate limit enforced by the SMTP worker (emails per minute)
	RateLimitPerMinute int
}

// MailgunConfig is the org-level HTTP email gateway (an alternative email Provider
// to per-user SMTP). Mirrors notification-service's Mailgun keys. When APIKey is
// blank, the email/mailgun provider is considered unconfigured and the worker
// records a clean failure instead of dialling.
type MailgunConfig struct {
	APIBase  string // e.g. "https://api.mailgun.net/v3"
	Domain   string
	APIKey   string
	FromName string
	FromAddr string
}

// SMSConfig is the SMS HTTP gateway (form-POST username/password/sender/message/
// mobiles, mirroring notification-service's S_API_* contract).
type SMSConfig struct {
	APIURL   string
	Username string
	Password string
	Sender   string // default sender id / short code
	// RateLimitPerMinute throttles the worker's SMS sends independently of email.
	RateLimitPerMinute int
}

// RCSConfig is the RCS Business Messaging gateway (Bearer-auth JSON POST of the
// typed rich payload). AgentID is the RBM agent the messages are sent as.
type RCSConfig struct {
	APIURL  string
	APIKey  string
	AgentID string
}

type SSOConfig struct {
	IssuerURL    string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	LogoutURL    string
	ClientID     string
	ClientSecret string
	CallbackURL  string
	Scopes       []string
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

// SecurityConfig mirrors debt-mgt-service's crypto/signing env vars. The service
// already issues its own HS256 pair (JWTConfig); JWTSigningSecret is the
// debt-mgt-parity single-secret name and, when set, becomes the default access
// secret (so a deployment can configure one secret like debt-mgt does).
// MasterEncryptionKey is carried for parity and future at-rest encryption of
// stored gateway credentials.
type SecurityConfig struct {
	MasterEncryptionKey string
	JWTSigningSecret    string
}

// ClaimsConfig holds the office-id access gate inputs. AllowedOffices seeds the
// config_allowed_officeids table and (read back) builds infrastructure/claims.Gate; GateEnabled
// turns enforcement on in the auth middleware.
type ClaimsConfig struct {
	AllowedOffices []claims.AllowedOffice
	GateEnabled    bool
}

// DataSourceConfig names the external Postgres databases (same server, swapped
// DBName) the taxpayer sync reads from, mirroring debt-mgt's report_data_sources.
// These seed the report_data_sources registry table.
type DataSourceConfig struct {
	RegistrationDB string // taxpayer records   (e.g. firs_tax_payers_registration)
	IDMDB          string // office/state names  (e.g. firs_idm)
}

// CronConfig holds the worker schedules (6-field robfig/cron exprs with seconds).
// TaxpayerSync upserts taxpayer_details every 2h; IDMNames refreshes the cached
// office/state name tables from firs_idm nightly.
type CronConfig struct {
	Enabled          bool
	TaxpayerSyncCron string
	IDMNamesCron     string
}

// AttachmentConfig enforces upload-time constraints (validated at the route level).
type AttachmentConfig struct {
	// MaxSizeBytes is the maximum total attachment size per email message (5.5 MB default).
	MaxSizeBytes int64
	// MaxCount is the maximum number of attachment files per campaign (5 default).
	MaxCount int
}

// TemplateConfig governs template-creation policy. The seeded system templates
// are always present and undeletable; this only bounds the shared custom pool.
type TemplateConfig struct {
	// MaxUserTemplates is the global cap on shared custom templates (default 300)
	// the create use-case enforces so the shared pool can't be flooded; at the cap
	// a creator must delete one before adding another. System templates are exempt.
	// 0 disables the cap.
	MaxUserTemplates int
}

type SSEConfig struct {
	HeartbeatInterval     int
	MaxConnectionsPerUser int
}

type RateLimitConfig struct {
	PerSecond int
	PerMinute int
	PerHour   int
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

// ─── Init ─────────────────────────────────────────────────────────────────────

func Setup(_ *zap.Logger) {
	once.Do(func() { cfg = load() })
}

func GetConfig() *Configuration {
	once.Do(func() { cfg = load() })
	return cfg
}

// ─── Loader ───────────────────────────────────────────────────────────────────

func load() *Configuration {
	g := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	gi := func(key string, def int) int {
		if v := os.Getenv(key); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return def
	}
	gi64 := func(key string, def int64) int64 {
		if v := os.Getenv(key); v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				return n
			}
		}
		return def
	}
	gb := func(key string, def bool) bool {
		v := os.Getenv(key)
		if v == "" {
			return def
		}
		return v == "true" || v == "1" || v == "yes"
	}
	gd := func(key, def string) time.Duration {
		d, err := time.ParseDuration(g(key, def))
		if err != nil {
			d, _ = time.ParseDuration(def)
		}
		return d
	}
	csv := func(key, def string) []string {
		raw := g(key, def)
		parts := strings.Split(raw, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		return out
	}
	// allowedOffices parses "2:NATIONAL,79:OFFICE" → []claims.AllowedOffice. An
	// entry without a coverage suffix defaults to OFFICE; entries with a bad/zero
	// id are skipped.
	allowedOffices := func(key, def string) []claims.AllowedOffice {
		out := make([]claims.AllowedOffice, 0)
		for _, part := range strings.Split(g(key, def), ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			bits := strings.SplitN(part, ":", 2)
			id, err := strconv.Atoi(strings.TrimSpace(bits[0]))
			if err != nil || id == 0 {
				continue
			}
			cov := claims.CoverageOffice
			if len(bits) == 2 {
				if c := strings.ToUpper(strings.TrimSpace(bits[1])); c != "" {
					cov = c
				}
			}
			out = append(out, claims.AllowedOffice{OfficeID: id, Coverage: cov})
		}
		return out
	}

	// JWT_SIGNING_SECRET is the debt-mgt-parity single-secret name. When set it
	// becomes the default for the access secret (the access-specific var still
	// wins if both are present).
	signingSecret := g("JWT_SIGNING_SECRET", "")
	accessSecretDefault := "change-me-access-secret-min-32-chars"
	if signingSecret != "" {
		accessSecretDefault = signingSecret
	}

	return &Configuration{
		Server: ServerConfig{
			Port: g("SERVER_PORT", "4054"),
			Host: g("SERVER_HOST", "0.0.0.0"),
		},
		App: AppConfig{
			Name:        g("APP_NAME", "NRS Email Service"),
			Mode:        g("APP_MODE", "development"),
			URL:         g("APP_URL", "http://localhost:4054"),
			ServiceName: g("SERVICE_NAME", "nrs-email-service"),
			EurekaURL:   g("EUREKA_URL", ""),
			SeedData:    gb("SEED_DATA", false),
			DevLogin:    gb("DEV_LOGIN_ENABLED", true),
		},
		Database: DatabaseConfig{
			Host:            g("PG_HOST", "localhost"),
			Port:            gi("PG_PORT", 5432),
			User:            g("PG_USER", "emailsvc"),
			Password:        g("PG_PASSWORD", ""),
			DBName:          g("PG_DB_NAME", "nrs_email_service"),
			SSLMode:         g("PG_SSLMODE", "disable"),
			TimeZone:        g("TIMEZONE", "Africa/Lagos"),
			LogLevel:        g("PG_LOG_LEVEL", ""),
			MaxOpenConns:    gi("PG_MAX_OPEN_CONNS", 30),
			MaxIdleConns:    gi("PG_MAX_IDLE_CONNS", 15),
			ConnMaxLifetime: gd("PG_CONN_MAX_LIFETIME", "40m"),
			ConnMaxIdleTime: gd("PG_CONN_MAX_IDLE_TIME", "20m"),
		},
		Redis: RedisConfig{
			Host:            g("REDIS_HOST", "localhost"),
			Port:            gi("REDIS_PORT", 6379),
			Password:        g("REDIS_PASSWORD", ""),
			DB:              gi("REDIS_DB", 0),
			AccessTokenTTL:  gd("ACCESS_TOKEN_TTL", "15m"),
			RefreshTokenTTL: gd("REFRESH_TOKEN_TTL", "168h"),
		},
		RabbitMQ: RabbitMQConfig{
			Host:            g("RABBITMQ_HOST", "localhost"),
			Port:            gi("RABBITMQ_PORT", 5672),
			User:            g("RABBITMQ_USER", "emailsvc"),
			Password:        g("RABBITMQ_PASSWORD", "guest"),
			VHost:           g("RABBITMQ_VHOST", "/"),
			EmailQueue:      g("RABBITMQ_EMAIL_QUEUE", "email.send"),
			MessageQueue:    g("RABBITMQ_MESSAGE_QUEUE", "message.send"),
			DeadLetterQueue: g("RABBITMQ_DLQ", "email.send.dlq"),
			PrefetchCount:   gi("RABBITMQ_PREFETCH_COUNT", 50),
			Heartbeat:       gd("RABBITMQ_HEARTBEAT", "10s"),
		},
		Minio: MinioConfig{
			Endpoint:        g("MINIO_ENDPOINT", "localhost:9000"),
			AccessKeyID:     g("MINIO_ACCESS_KEY", "minioadmin"),
			SecretAccessKey: g("MINIO_SECRET_KEY", "minioadmin"),
			UseSSL:          gb("MINIO_USE_SSL", false),
			BucketName:      g("MINIO_BUCKET", "nrs-attachments"),
		},
		SMTP: SMTPConfig{
			DefaultServer:      g("SMTP_DEFAULT_SERVER", ""),
			DefaultPort:        gi("SMTP_DEFAULT_PORT", 587),
			DefaultUsername:    g("SMTP_DEFAULT_USERNAME", ""),
			DefaultPassword:    g("SMTP_DEFAULT_PASSWORD", ""),
			DefaultTLSMode:     g("SMTP_DEFAULT_TLS_MODE", "STARTTLS"),
			DefaultFromEmail:   g("DEFAULT_FROM_EMAIL", "noreply@nrs.gov.ng"),
			DefaultFromName:    g("DEFAULT_FROM_NAME", "Nigeria Revenue Service"),
			RateLimitPerMinute: gi("SMTP_RATE_LIMIT_PER_MINUTE", 80),
		},
		Mailgun: MailgunConfig{
			APIBase:  g("MAILGUN_API", "https://api.mailgun.net/v3"),
			Domain:   g("MAILGUN_DOMAIN", ""),
			APIKey:   g("MAILGUN_API_KEY", ""),
			FromName: g("MAILGUN_FROM_NAME", "Nigeria Revenue Service"),
			FromAddr: g("MAILGUN_FROM", ""),
		},
		SMS: SMSConfig{
			APIURL:             g("SMS_API_URL", ""),
			Username:           g("SMS_API_USERNAME", ""),
			Password:           g("SMS_API_PASSWORD", ""),
			Sender:             g("SMS_API_SENDER", "NRS"),
			RateLimitPerMinute: gi("SMS_RATE_LIMIT_PER_MINUTE", 120),
		},
		RCS: RCSConfig{
			APIURL:  g("RCS_API_URL", ""),
			APIKey:  g("RCS_API_KEY", ""),
			AgentID: g("RCS_AGENT_ID", "nrs_customer_service"),
		},
		SSO: SSOConfig{
			IssuerURL:    g("WSO2_ISSUER", ""),
			AuthURL:      g("WSO2_AUTH_URL", ""),
			TokenURL:     g("WSO2_TOKEN_URL", ""),
			UserInfoURL:  g("WSO2_USERINFO_URL", ""),
			LogoutURL:    g("WSO2_LOGOUT_URL", ""),
			ClientID:     g("WSO2_CLIENT_ID", ""),
			ClientSecret: g("WSO2_CLIENT_SECRET", ""),
			CallbackURL:  g("WSO2_CALLBACK_URL", ""),
			Scopes:       csv("WSO2_SCOPES", "openid profile email roles"),
		},
		JWT: JWTConfig{
			AccessSecret:  g("JWT_ACCESS_SECRET", accessSecretDefault),
			RefreshSecret: g("JWT_REFRESH_SECRET", "change-me-refresh-secret-min-32-chars"),
			AccessExpiry:  gd("JWT_ACCESS_EXPIRY", "15m"),
			RefreshExpiry: gd("JWT_REFRESH_EXPIRY", "168h"),
		},
		Security: SecurityConfig{
			MasterEncryptionKey: g("MASTER_ENCRYPTION_KEY", ""),
			JWTSigningSecret:    signingSecret,
		},
		Claims: ClaimsConfig{
			AllowedOffices: allowedOffices("ALLOWED_OFFICE_IDS", "2:NATIONAL,79:OFFICE"),
			GateEnabled:    gb("OFFICE_GATE_ENABLED", true),
		},
		DataSource: DataSourceConfig{
			RegistrationDB: g("DATASOURCE_REGISTRATION_DB", "firs_tax_payers_registration"),
			IDMDB:          g("DATASOURCE_IDM_DB", "firs_idm"),
		},
		Cron: CronConfig{
			Enabled:          gb("SYNC_CRON_ENABLED", true),
			TaxpayerSyncCron: g("TAXPAYER_SYNC_CRON", "0 0 */2 * * *"),
			IDMNamesCron:     g("IDM_NAMES_CRON", "0 30 0 * * *"),
		},
		Attachment: AttachmentConfig{
			MaxSizeBytes: gi64("ATTACHMENT_MAX_SIZE_BYTES", 5767168), // 5.5 MB
			MaxCount:     gi("ATTACHMENT_MAX_COUNT", 5),
		},
		Template: TemplateConfig{
			MaxUserTemplates: gi("TEMPLATE_USER_LIMIT", 300),
		},
		SSE: SSEConfig{
			HeartbeatInterval:     gi("SSE_HEARTBEAT_INTERVAL", 30),
			MaxConnectionsPerUser: gi("SSE_MAX_CONNECTIONS_PER_USER", 10),
		},
		RateLimit: RateLimitConfig{
			PerSecond: gi("RATE_LIMIT_PER_SECOND", 10),
			PerMinute: gi("RATE_LIMIT_PER_MINUTE", 300),
			PerHour:   gi("RATE_LIMIT_PER_HOUR", 5000),
		},
		CORS: CORSConfig{
			AllowedOrigins: csv("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
			AllowedMethods: csv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,PATCH,OPTIONS"),
			AllowedHeaders: csv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization,X-API-Key,X-Super-Admin"),
		},
	}
}
