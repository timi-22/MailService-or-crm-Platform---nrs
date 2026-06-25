// Package template_cache is the Redis-backed adapter for the template feature's
// read-through cache port (business/template/_shared/contracts.TemplateCache). It
// owns the key derivation ("tpl:"+id), the 1-hour TTL, and the JSON
// (de)serialization, and is best-effort throughout: any Redis blip or malformed
// entry is a silent no-op.
//
// It is an "internal service": a feature-shaped adapter that depends on the redis
// wrapper (*rwrap.Cache), not the raw client, and is constructed once in the
// composition root then handed to the get/update/remove use-cases.
package template_cache

import (
	"context"
	"encoding/json"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/template/_shared/contracts"
	rwrap "email-service-app/infrastructure/cache/redis/wrapper"
)

// ttl mirrors the original service's 1-hour single-template cache.
const ttl = time.Hour

// Adapter satisfies contracts.TemplateCache over the redis wrapper.
type Adapter struct {
	cache *rwrap.Cache
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.TemplateCache = (*Adapter)(nil)

// New adopts the redis wrapper.
func New(cache *rwrap.Cache) *Adapter {
	return &Adapter{cache: cache}
}

func key(id string) string { return "tpl:" + id }

// Get returns the cached template and true on a live hit; the zero value and
// false on any miss or error.
func (a *Adapter) Get(ctx context.Context, id string) (domain.EmailTemplate, bool) {
	v, err := a.cache.Read(ctx, key(id))
	if err != nil || v == "" {
		return domain.EmailTemplate{}, false
	}
	var tpl domain.EmailTemplate
	if json.Unmarshal([]byte(v), &tpl) != nil {
		return domain.EmailTemplate{}, false
	}
	return tpl, true
}

// Put stores tpl under its id with the cache TTL. Errors are swallowed.
func (a *Adapter) Put(ctx context.Context, tpl domain.EmailTemplate) {
	d, err := json.Marshal(tpl)
	if err != nil {
		return
	}
	_ = a.cache.PutWithTTL(ctx, key(tpl.ID), string(d), ttl)
}

// Drop evicts the entry for id. Errors are swallowed.
func (a *Adapter) Drop(ctx context.Context, id string) {
	_ = a.cache.Drop(ctx, key(id))
}
