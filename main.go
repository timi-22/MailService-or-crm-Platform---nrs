// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	v1 "email-service-app/app/v1"
	"email-service-app/pkg/config"
	"email-service-app/pkg/migrations"
	"email-service-app/pkg/storage/minio"
	"email-service-app/pkg/storage/postgres"
	"email-service-app/pkg/storage/rabbitmq"
	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// @title          NRS Email Service API
// @version        3.0
// @description    Mass/single email sending — SMTP (go-mail), RabbitMQ queue, MinIO attachments, SSE progress.
// @BasePath       /api/v1
// @securityDefinitions.apikey BearerAuth
// @in             header
// @name           Authorization
func main() {
	_ = godotenv.Load()
	// ── Logger ────────────────────────────────────────────────────────────────
	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	defer appLogger.Sync() //nolint:errcheck

	// Expose the underlying *zap.Logger for all services
	logger := appLogger.Logger

	// ── Config ────────────────────────────────────────────────────────────────
	config.Setup(logger)
	cfg := config.GetConfig()

	// ── Storage connections ───────────────────────────────────────────────────
	redisClient, err := redis.InitRedis()
	if err != nil {
		logger.Fatal("Redis connect failed", zap.Error(err))
	}

	dbConn, err := postgres.InitPgDB()
	if err != nil {
		logger.Fatal("Postgres connect failed", zap.Error(err))
	}

	rabbitClient, err := rabbitmq.InitRabbitMQ()
	if err != nil {
		logger.Fatal("RabbitMQ connect failed", zap.Error(err))
	}
	defer rabbitClient.Close()

	minioClient, err := minio.InitMinio()
	if err != nil {
		logger.Fatal("MinIO connect failed", zap.Error(err))
	}

	// ── Migrations ────────────────────────────────────────────────────────────
	if cfg.Database.Migrate {
		logger.Info("Running migrations…")
		migrations.RunMigrations(dbConn)
		logger.Info("Migrations done")
	}

	if cfg.App.SeedData {
		if err := migrations.Seed(dbConn); err != nil {
			logger.Warn("Seed failed", zap.Error(err))
		}
	}

	// ── App ───────────────────────────────────────────────────────────────────
	validatorRef := validator.New()
	app := v1.Setup(logger, validatorRef, dbConn, redisClient, rabbitClient, minioClient)

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	go func() {
		logger.Info("Server starting", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil && !errors.Is(err, fiber.ErrServiceUnavailable) {
			logger.Error("Server error", zap.Error(err))
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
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
