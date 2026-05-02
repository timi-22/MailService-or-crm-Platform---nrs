// pkg/eureka/run.go

package eureka

import (
	"context"

	"email-service-app/pkg/config"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// RunEureka registers with a Eureka service registry if EUREKA_URL is set.
// If Eureka is unavailable the error is logged and the app continues normally.
func RunEureka(ctx context.Context, _ *fiber.App, logger *utils.Logger) error {
	cfg := config.GetConfig()
	if cfg.App.EurekaURL == "" {
		logger.Info("Eureka URL not configured — skipping registration")
		return nil
	}
	// TODO: integrate with a Eureka client library when needed.
	logger.Info("Eureka registration placeholder", zap.String("url", cfg.App.EurekaURL))
	return nil
}
