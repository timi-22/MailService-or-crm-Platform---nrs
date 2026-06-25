// Command worker is the dedicated entrypoint for the multi-channel delivery
// runtime, kept as its own binary (`go run ./runtime/worker`) alongside the api and
// migrator commands. All composition — opening the adapters and driving the
// email.send / message.send consumer loops, the 72h cleanup, and the taxpayer-cache
// sync — lives in runtime/worker/consumer.Run(), which the repo-root main.go
// (`go run main.go`) also calls, so both entrypoints boot the same consumers.
package main

import "email-service-app/runtime/worker/consumer"

func main() {
	consumer.Run()
}
