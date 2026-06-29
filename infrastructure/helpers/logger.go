// Package utils holds the cross-cutting transport/runtime helpers (logging,
// request-context accessors, the response envelope). It is infrastructure: the
// business http transport layer may import it, but the pure use-cases never do.
package utils

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps *zap.Logger so the runtime can pass a single value around while
// still exposing zap's structured API via the embedded pointer.
type Logger struct {
	*zap.Logger
}

// NewLogger builds a Logger from environment variables (LOG_LEVEL, APP_MODE).
func NewLogger() (*Logger, error) {
	level := zapcore.InfoLevel
	switch os.Getenv("LOG_LEVEL") {
	case "debug":
		level = zapcore.DebugLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	enc := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var core zapcore.Core
	if os.Getenv("APP_MODE") == "development" {
		core = zapcore.NewCore(
			zapcore.NewConsoleEncoder(enc),
			zapcore.AddSync(os.Stdout),
			level,
		)
	} else {
		core = zapcore.NewCore(
			zapcore.NewJSONEncoder(enc),
			zapcore.AddSync(os.Stdout),
			level,
		)
	}

	// Stacktraces attach only at DPanic and above. A routine Error log — the access
	// logger's 5xx line, a handler reporting a failed op — should carry its message
	// and fields, NOT a multi-frame dump of the middleware chain (which only shows
	// where the log call sits, never where the failure was). Genuine panics keep a
	// real, useful stack: the recover middleware captures debug.Stack() into a zap field.
	z := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.DPanicLevel))
	return &Logger{Logger: z}, nil
}

// Sync flushes any buffered log entries.
func (l *Logger) Sync() error {
	if l.Logger != nil {
		return l.Logger.Sync()
	}
	return nil
}
