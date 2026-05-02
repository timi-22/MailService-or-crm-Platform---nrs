// pkg/config/config.go

package config

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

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
	SSO        SSOConfig
	JWT        JWTConfig
	Attachment AttachmentConfig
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
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
	TimeZone string
	Migrate  bool
}

type RedisConfig struct {
	Host           string
	Port           int
	Password       string
	DB             int
	// Token TTLs — stored in Redis and survive restarts (AOF persistence)
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type RabbitMQConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	VHost           string
	EmailQueue      string
	DeadLetterQueue string
}

type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	BucketName      string
}

type SMTPConfig struct {
	DefaultServer        string
	DefaultPort          int
	DefaultUsername      string
	DefaultPassword      string
	DefaultTLSMode       string
	DefaultFromEmail     string
	DefaultFromName      string
	// Rate limit enforced by the SMTP worker (emails per minute)
	RateLimitPerMinute   int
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

// AttachmentConfig enforces upload-time constraints (validated at the route level).
type AttachmentConfig struct {
	// MaxSizeBytes is the maximum total attachment size per email message (5.5 MB default).
	MaxSizeBytes int64
	// MaxCount is the maximum number of attachment files per campaign (5 default).
	MaxCount int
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
		},
		Database: DatabaseConfig{
			Host:     g("PG_HOST", "localhost"),
			Port:     gi("PG_PORT", 5432),
			User:     g("PG_USER", "emailsvc"),
			Password: g("PG_PASSWORD", ""),
			DBName:   g("PG_DB_NAME", "nrs_email_service"),
			SSLMode:  g("PG_SSLMODE", "disable"),
			TimeZone: g("TIMEZONE", "Africa/Lagos"),
			Migrate:  gb("MIGRATE", true),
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
			DeadLetterQueue: g("RABBITMQ_DLQ", "email.send.dlq"),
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
			AccessSecret:  g("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
			RefreshSecret: g("JWT_REFRESH_SECRET", "change-me-refresh-secret-min-32-chars"),
			AccessExpiry:  gd("JWT_ACCESS_EXPIRY", "15m"),
			RefreshExpiry: gd("JWT_REFRESH_EXPIRY", "168h"),
		},
		Attachment: AttachmentConfig{
			MaxSizeBytes: gi64("ATTACHMENT_MAX_SIZE_BYTES", 5767168), // 5.5 MB
			MaxCount:     gi("ATTACHMENT_MAX_COUNT", 5),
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
