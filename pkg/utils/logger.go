// pkg/utils/logger.go

package utils

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps *zap.Logger, exposing both structured and printf-style logging.
type Logger struct {
	*zap.Logger
	sugar *zap.SugaredLogger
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

	z := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	return &Logger{Logger: z, sugar: z.Sugar()}, nil
}

// IsInitialized reports whether the logger was constructed successfully.
func (l *Logger) IsInitialized() bool {
	return l != nil && l.Logger != nil
}

// Debugf logs a debug message using printf-style formatting.
func (l *Logger) Debugf(format string, args ...interface{}) { l.sugar.Debugf(format, args...) }

// Infof logs an info message using printf-style formatting.
func (l *Logger) Infof(format string, args ...interface{}) { l.sugar.Infof(format, args...) }

// Warnf logs a warning message using printf-style formatting.
func (l *Logger) Warnf(format string, args ...interface{}) { l.sugar.Warnf(format, args...) }

// Errorf logs an error message using printf-style formatting.
func (l *Logger) Errorf(format string, args ...interface{}) { l.sugar.Errorf(format, args...) }

// Fatalf logs a fatal message then calls os.Exit(1).
func (l *Logger) Fatalf(format string, args ...interface{}) { l.sugar.Fatalf(format, args...) }

// Sync flushes any buffered log entries.
func (l *Logger) Sync() error {
	if l.Logger != nil {
		return l.Logger.Sync()
	}
	return nil
}

// LogAndPrint writes to both the logger and stdout.
func LogAndPrint(logger *Logger, msg string, args ...interface{}) {
	full := fmt.Sprintf(msg, args...)
	fmt.Println(full)
	if logger != nil {
		logger.Info(full)
	}
}
