// Package server is the HTTP runtime's composition root, an importable package whose
// Run() is called once by the repo-root main.go (`go run main.go`).
// It is the one place that constructs concrete adapters (Postgres, Redis, RabbitMQ,
// MinIO, JWT) and injects them into the pure use-cases, then hands the assembled
// route table to the router. This is the hexagonal "outside": everything framework-
// and driver-specific is wired here so the business core can stay ignorant of it.
package server

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	rconn "email-service-app/infrastructure/cache/redis/connection"
	rwrap "email-service-app/infrastructure/cache/redis/wrapper"
	"email-service-app/infrastructure/config"
	pgconn "email-service-app/infrastructure/database/postgres/connection"
	pwrap "email-service-app/infrastructure/database/postgres/wrapper"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/middleware/cors"
	"email-service-app/infrastructure/middleware/metrics"
	"email-service-app/infrastructure/middleware/requestlogger"
	"email-service-app/infrastructure/middleware/security"
	qconn "email-service-app/infrastructure/queue/rabbitmq/connection"
	qwrap "email-service-app/infrastructure/queue/rabbitmq/wrapper"
	sconn "email-service-app/infrastructure/storage/objstore/connection"
	swrap "email-service-app/infrastructure/storage/objstore/wrapper"
	routes "email-service-app/runtime/api/router"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// Run boots the HTTP runtime and blocks until an interrupt/SIGTERM triggers a
// graceful shutdown. It is called once by the repo-root main.go.
func Run() {
	_ = godotenv.Load()

	// ── Logger ────────────────────────────────────────────────────────────────
	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	defer appLogger.Sync() //nolint:errcheck
	logger := appLogger.Logger

	// ── Config ────────────────────────────────────────────────────────────────
	config.Setup(logger)
	cfg := config.GetConfig()

	// ── Storage connections ───────────────────────────────────────────────────
	redisRaw, err := rconn.Open(cfg)
	if err != nil {
		logger.Fatal("Redis connect failed", zap.Error(err))
	}
	cache := rwrap.Wrap(redisRaw)

	gormDB, err := pgconn.Open(cfg)
	if err != nil {
		logger.Fatal("Postgres connect failed", zap.Error(err))
	}
	db := pwrap.Wrap(gormDB)

	// The send domain needs the broker (dispatch publishes one job per recipient)
	// and the object store (attachment upload + worker download). The API refuses
	// to start without them, mirroring the legacy server's hard dependency.
	rabbitRaw, err := qconn.Open(cfg)
	if err != nil {
		logger.Fatal("RabbitMQ connect failed", zap.Error(err))
	}
	defer rabbitRaw.Close()
	queue := qwrap.Wrap(rabbitRaw)

	minioRaw, err := sconn.Open(cfg)
	if err != nil {
		logger.Fatal("MinIO connect failed", zap.Error(err))
	}
	store := swrap.Wrap(minioRaw)

	// ── Fiber ─────────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
		DisableStartupMessage: true,
		BodyLimit:             10 << 20, // 10 MB
		ErrorHandler:          utils.GlobalErrorHandler,
	})
	// Middleware stack — mirrors the notification-service ordering: panic
	// recovery first, then a request id for correlation, security headers,
	// structured access logging, CORS, and finally the prometheus duration
	// histogram (which must wrap the handlers it measures).
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		// Log a recovered panic as ONE structured zap line carrying the real stack,
		// instead of the middleware's default raw stderr dump. This is where panic
		// stacks now live (routine Error logs no longer attach one), so a crash stays
		// fully debuggable while ordinary logs stay clean.
		StackTraceHandler: func(c *fiber.Ctx, e interface{}) {
			logger.Error("panic recovered",
				zap.Any("panic", e),
				zap.String("method", c.Method()),
				zap.String("path", c.OriginalURL()),
				zap.ByteString("stack", debug.Stack()),
			)
		},
	}))
	app.Use(requestid.New())
	app.Use(security.New())
	app.Use(requestlogger.New(logger))
	app.Use(cors.New())
	app.Use(metrics.New())

	// Prometheus scrape endpoint — unauthenticated, skipped by the access log.
	app.Get("/metrics", metrics.Handler())

	// Static assets — same mount point as the legacy server.
	app.Static("/static", "./frontend")

	// ── Routes ────────────────────────────────────────────────────────────────
	// The router composes the per-slice use-cases from the wrapped infra; Run
	// only opens the connections and hands them over.
	routes.Setup(app, routes.Deps{
		Cfg:    cfg,
		DB:     db,
		Cache:  cache,
		Queue:  queue,
		Store:  store,
		Logger: logger,
	})

	// ── Serve + graceful shutdown ─────────────────────────────────────────────
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	go func() {
		logger.Info("api runtime starting", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil && !errors.Is(err, fiber.ErrServiceUnavailable) {
			logger.Error("Server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutdown signal received")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := app.ShutdownWithContext(shutCtx); err != nil {
		logger.Error("Shutdown error", zap.Error(err))
	} else {
		logger.Info("Server stopped cleanly")
	}
}
