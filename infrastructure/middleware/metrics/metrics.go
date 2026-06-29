// Package metrics provides Prometheus instrumentation for the api runtime: a
// per-request duration histogram (New, applied as middleware) and the /metrics
// scrape handler (Handler). It mirrors the reference service's prometheus wiring
// but labels the histogram by the matched route TEMPLATE (c.Route().Path) rather
// than the raw URL, so per-id paths don't explode metric cardinality.
package metrics

import (
	"strconv"
	"time"

	"email-service-app/infrastructure/config"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var httpRequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "Duration of HTTP requests in seconds",
	Buckets: prometheus.DefBuckets,
}, []string{"method", "route", "status", "name"})

func init() {
	prometheus.MustRegister(httpRequestDuration)
}

// New returns middleware that records each request's duration into the histogram,
// labelled by method, matched route template, status code and the service name
// (label key "name", matching the reference service so shared dashboards line up).
func New() fiber.Handler {
	appName := config.GetConfig().App.Name
	if appName == "" {
		appName = "email-service"
	}
	return func(c *fiber.Ctx) error {
		// Don't measure the scrape endpoint itself — every Prometheus poll would
		// otherwise add a self-referential data point. Mirrors the reference service.
		if c.Path() == "/metrics" {
			return c.Next()
		}

		start := time.Now()
		err := c.Next()

		route := c.Route().Path
		if route == "" {
			route = c.Path()
		}
		httpRequestDuration.
			WithLabelValues(c.Method(), route, strconv.Itoa(c.Response().StatusCode()), appName).
			Observe(time.Since(start).Seconds())
		return err
	}
}

// Handler is the Prometheus scrape endpoint, mounted at GET /metrics.
func Handler() fiber.Handler {
	return adaptor.HTTPHandler(promhttp.Handler())
}
