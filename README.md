# cachex

Multi-tier caching for Go with in-memory and Redis support. Composable cache layers with automatic fallthrough and backfill.

Caching is critical for application performance — reducing database load, speeding up API responses, and lowering latency. This library provides a unified `Cache` interface with pluggable backends: a fast in-memory cache with TTL expiration and LRU eviction, a Redis-compatible interface for distributed caching, and a tiered cache that composes multiple layers with automatic fallthrough and backfill.

The tiered architecture lets you combine a fast L1 in-memory cache with a shared L2 Redis cache: reads check L1 first, fall through to L2 on miss, and automatically backfill L1 on hit. This pattern dramatically reduces Redis round-trips while maintaining cache consistency across service instances.

## Installation

```bash
go get github.com/helix-acme-corp-demo/cachex
```

## Quick Start

```go
// Simple in-memory cache
cache := cachex.Memory(
    cachex.WithDefaultTTL(5 * time.Minute),
    cachex.WithMaxSize(10000),
)
cache.Set(ctx, "user:42", data, 0)
data, err := cache.Get(ctx, "user:42")

// Tiered: in-memory L1 + Redis L2
l1 := cachex.Memory(cachex.WithDefaultTTL(1 * time.Minute))
l2 := cachex.Redis(cachex.WithDefaultTTL(10 * time.Minute))
cache := cachex.Tiered(l1, l2)
```

## API Reference

### Types

- `Cache` — Interface: Get, Set, Delete
- `Option` — Functional options for cache configuration

### Constructors

- `Memory(opts ...Option) Cache` — In-memory cache with TTL and optional LRU eviction
- `Redis(opts ...Option) Cache` — Redis-backed cache (interface placeholder)
- `Tiered(caches ...Cache) Cache` — Multi-tier cache with fallthrough and backfill

### Options

- `WithDefaultTTL(d time.Duration)` — Default TTL for entries (default: 5 minutes)
- `WithMaxSize(n int)` — Maximum entries for in-memory cache

### Errors

- `ErrNotFound` — Key does not exist or has expired

## License

MIT
