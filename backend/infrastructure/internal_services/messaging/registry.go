package messaging

import "fmt"

// Registry maps a (channel, provider) pair to the Sender adapter that serves it.
// The worker builds one at start-up, registering every gateway, then looks up a
// Sender per job. A missing pair is a clean error the worker records as a failed
// send rather than a panic — so a half-configured deployment degrades gracefully.
type Registry struct {
	senders map[string]Sender
}

// NewRegistry builds an empty registry.
func NewRegistry() *Registry {
	return &Registry{senders: make(map[string]Sender)}
}

func key(channel, provider string) string { return channel + "/" + provider }

// Register adds a sender under its (channel, provider) key. A later Register for
// the same pair overwrites the earlier one.
func (r *Registry) Register(s Sender) {
	r.senders[key(s.Channel(), s.Provider())] = s
}

// Sender returns the adapter for a (channel, provider) pair, or an error when no
// adapter is registered (e.g. the gateway is unconfigured for this deployment).
func (r *Registry) Sender(channel, provider string) (Sender, error) {
	s, ok := r.senders[key(channel, provider)]
	if !ok {
		return nil, fmt.Errorf("no sender registered for channel=%s provider=%s", channel, provider)
	}
	return s, nil
}
