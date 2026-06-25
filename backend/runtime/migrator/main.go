// Command migrator is the dedicated entrypoint for the one-shot schema runtime,
// kept as its own binary (`go run ./runtime/migrator`) alongside the api and worker
// commands. All composition — opening Postgres, running AutoMigrate, ensuring the
// config-driven gates, and the optional seed — lives in runtime/migrator/schema.Run(),
// which the repo-root main.go (`go run main.go`) also calls, so both entrypoints
// apply the schema byte-for-byte identically.
package main

import "email-service-app/runtime/migrator/schema"

func main() {
	schema.Run()
}
