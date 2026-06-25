// Command email-service-app is the repo-root entrypoint, provided so the WHOLE
// service can be started with a plain `go run main.go` (or `go run .`) from the
// backend root — no separate migrate / worker / api steps to remember. It runs the
// three composition roots IN ONE PROCESS, in order:
//
//  1. schema.Run()   — one-shot: AutoMigrate + the office-scope backfill + ensure the
//     config gates + optional seed. Gated on MIGRATE (set MIGRATE=false to apply
//     migrations out-of-band); when enabled it blocks until the schema is ready and
//     aborts the process via logger.Fatal on a hard failure, so the worker/API never
//     boot against a half-built schema.
//  2. consumer.Run() — background: the email.send + message.send delivery loops, the
//     72h cleanup, and the taxpayer-cache sync. Started on a goroutine so it doesn't
//     block the API; it installs its own SIGINT/SIGTERM handler and drains in-flight
//     sends on shutdown.
//  3. server.Run()   — foreground: the HTTP runtime. Blocks until SIGINT/SIGTERM,
//     then shuts Fiber down gracefully and the process exits.
//
// Each Run() is the exact same code path its dedicated command uses
// (`go run ./runtime/migrator`, `./runtime/worker`, `./runtime/api`), so the
// one-process (`go run main.go`) and three-process modes stay in lockstep.
package main

import (
	"fmt"

	"github.com/joho/godotenv"

	"email-service-app/infrastructure/config"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/runtime/api/server"
	"email-service-app/runtime/migrator/schema"
	"email-service-app/runtime/worker/consumer"
)

func main() {
	// Load ./.env up front so all three runtimes observe the same config (each Run()
	// also calls godotenv.Load() for standalone use, but it never overrides values
	// already in the environment, so loading here first is the single source of truth).
	_ = godotenv.Load()

	// A primary logger so the MIGRATE gate decision (and config-parse warnings) are
	// logged once here; each Run() still builds its own logger for its own output.
	appLogger, err := utils.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("logger init: %v", err))
	}
	defer appLogger.Sync() //nolint:errcheck
	logger := appLogger.Logger

	config.Setup(logger)
	cfg := config.GetConfig()

	// 1. Apply the schema (and optional seed) — gated on MIGRATE so an environment
	//    that runs migrations as a separate controlled step can set MIGRATE=false.
	//    Idempotent; blocks until the schema is ready. The dedicated
	//    `go run ./runtime/migrator` command always migrates regardless of this flag.
	if cfg.Database.Migrate {
		schema.Run()
	} else {
		logger.Info("MIGRATE=false — skipping auto-migration (apply via ./runtime/migrator out-of-band)")
	}

	// 2. Start the delivery worker in the background.
	go consumer.Run()

	// 3. Serve the API in the foreground — blocks until SIGINT/SIGTERM.
	server.Run()
}
