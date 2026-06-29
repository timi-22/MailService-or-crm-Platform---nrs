// Package requestlogger is the structured HTTP access-log middleware: one zap
// line per request (method, path, status, latency, ip, request id, response
// size), skipping health/metrics probes to keep the log readable. It mirrors the
// reference service's request logger but speaks the zap logger this service
// already uses rather than pulling in logrus.
package requestlogger

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// skip is the set of noisy infra paths that must not produce an access-log line
// on every scrape / probe.
var skip = map[string]struct{}{
	"/api/v1/health": {},
	"/api/v1/readyz": {},
	"/health":        {},
	"/metrics":       {},
}

// New returns middleware that logs each completed request via the supplied zap
// logger. A non-nil handler error or a 5xx status logs at Error; everything else
// at Info. The request id (set by the requestid middleware) is included for
// correlation when present.
func New(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if _, skipped := skip[c.Path()]; skipped {
			return c.Next()
		}

		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()

		rid, _ := c.Locals("requestid").(string)
		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.OriginalURL()),
			zap.Int("status", status),
			zap.Int64("latency_ms", time.Since(start).Milliseconds()),
			zap.String("ip", c.IP()),
			zap.String("request_id", rid),
			zap.Int("response_size", len(c.Response().Body())),
		}
		if err != nil || status >= 500 {
			logger.Error("http request failed", fields...)
		} else {
			logger.Info("http request completed", fields...)
		}
		return err
	}
}
