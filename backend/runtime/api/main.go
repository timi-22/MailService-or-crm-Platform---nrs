// Command api is the dedicated entrypoint for the HTTP runtime, kept as its own
// binary (`go run ./runtime/api`) alongside the worker and migrator commands. All
// composition — opening the concrete adapters and wiring the route table — lives in
// runtime/api/server.Run(), which the repo-root main.go (`go run main.go`) also
// calls, so both entrypoints boot byte-for-byte identically.
package main

import "email-service-app/runtime/api/server"

func main() {
	server.Run()
}
