package cachex

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrNotFound is returned when a key does not exist or has expired.
var ErrNotFound = errors.New("cachex: not found")

// Cache is the interface for all cache implementations.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// Option configures a cache implementation.
type Option func(*options)

type options struct {
	maxSize    int
	defaultTTL time.Duration
}

// WithMaxSize sets the maximum number of entries for an in-memory cache.
func WithMaxSize(n int) Option {
	return func(o *options) {
		o.maxSize = n
	}
}

// WithDefaultTTL sets the default TTL for cache entries.
func WithDefaultTTL(d time.Duration) Option {
	return func(o *options) {
		o.defaultTTL = d
	}
}

// --- In-memory cache ---

type memoryItem struct {
	value     []byte
	expiresAt time.Time
	insertedAt time.Time
}

type memoryCache struct {
	mu         sync.RWMutex
	items      map[string]memoryItem
	maxSize    int
	defaultTTL time.Duration
}

// Memory returns an in-memory Cache with optional TTL and LRU-style eviction.
func Memory(opts ...Option) Cache {
	cfg := &options{
		defaultTTL: 5 * time.Minute,
	}
	for _, o := range opts {
		o(cfg)
	}
	return &memoryCache{
		items:      make(map[string]memoryItem),
		maxSize:    cfg.maxSize,
		defaultTTL: cfg.defaultTTL,
	}
}

func (c *memoryCache) Get(_ context.Context, key string) ([]byte, error) {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()

	if !ok {
		return nil, ErrNotFound
	}
	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return nil, ErrNotFound
	}
	return item.value, nil
}

func (c *memoryCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl == 0 {
		ttl = c.defaultTTL
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// If at max size and key is new, evict the oldest entry.
	if c.maxSize > 0 && len(c.items) >= c.maxSize {
		if _, exists := c.items[key]; !exists {
			c.evictOldest()
		}
	}

	c.items[key] = memoryItem{
		value:      value,
		expiresAt:  expiresAt,
		insertedAt: time.Now(),
	}
	return nil
}

func (c *memoryCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for k, v := range c.items {
		if oldestKey == "" || v.insertedAt.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.insertedAt
		}
	}
	if oldestKey != "" {
		delete(c.items, oldestKey)
	}
}

func (c *memoryCache) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
	return nil
}

// --- Redis stub ---

type redisCache struct{}

// Redis returns a stub Cache that satisfies the interface but is not configured.
func Redis(opts ...Option) Cache {
	return &redisCache{}
}

func (c *redisCache) Get(_ context.Context, _ string) ([]byte, error) {
	return nil, errors.New("redis: not configured")
}

func (c *redisCache) Set(_ context.Context, _ string, _ []byte, _ time.Duration) error {
	return errors.New("redis: not configured")
}

func (c *redisCache) Delete(_ context.Context, _ string) error {
	return errors.New("redis: not configured")
}

// --- Tiered cache ---

type tieredCache struct {
	tiers []Cache
}

// Tiered returns a Cache that composes multiple cache layers.
// Get tries caches in order and backfills earlier tiers on a hit from a later tier.
// Set and Delete propagate to all tiers.
func Tiered(caches ...Cache) Cache {
	return &tieredCache{tiers: caches}
}

func (c *tieredCache) Get(ctx context.Context, key string) ([]byte, error) {
	for i, tier := range c.tiers {
		data, err := tier.Get(ctx, key)
		if err == nil {
			// Backfill earlier tiers.
			for j := 0; j < i; j++ {
				c.tiers[j].Set(ctx, key, data, 0)
			}
			return data, nil
		}
		if !errors.Is(err, ErrNotFound) {
			continue
		}
	}
	return nil, ErrNotFound
}

func (c *tieredCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	var firstErr error
	for _, tier := range c.tiers {
		if err := tier.Set(ctx, key, value, ttl); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (c *tieredCache) Delete(ctx context.Context, key string) error {
	var firstErr error
	for _, tier := range c.tiers {
		if err := tier.Delete(ctx, key); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
