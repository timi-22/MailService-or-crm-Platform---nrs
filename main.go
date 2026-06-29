// Command email-service-app is the single entrypoint for the whole service. Run it
// from the repo root with `go run main.go` — it boots everything in ONE process, in
// order, then blocks until SIGINT/SIGTERM:
//
//  1. migrations.Run() — schema migrate (drop removed tables/columns, AutoMigrate,
//     indexes) + optional seed, applied ON BOOT only (idempotent). Lives in
//     infrastructure, not a runtime, because it is one-shot. Aborts the process on a
//     hard failure so the worker/API never run against a half-built schema.
//  2. consumer.Run()   — the email.send / message.send delivery worker, plus the 72h
//     cleanup and taxpayer-cache sync. On a goroutine so it doesn't block the API.
//  3. server.Run()     — the HTTP runtime, in the foreground. Blocks until a signal,
//     then shuts Fiber down gracefully and the process exits.
//
// Each phase is self-contained (loads ./.env, builds its own logger, opens its own
// adapters); main.go only sequences them.
package main

import (
	"github.com/joho/godotenv"

	"email-service-app/infrastructure/database/postgres/migrations"
	"email-service-app/runtime/api/server"
	"email-service-app/runtime/worker/consumer"
)

func main() {
	// Load ./.env once up front so every phase observes the same config (each phase
	// also calls godotenv.Load(), which never overrides an already-set variable).
	_ = godotenv.Load()

	migrations.Run()  // 1. migrate + seed, on boot
	go consumer.Run() // 2. delivery worker (background)
	server.Run()      // 3. HTTP API (foreground, blocks)
}
