package cachex

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemorySetGet(t *testing.T) {
	cache := Memory()
	ctx := context.Background()

	err := cache.Set(ctx, "key1", []byte("value1"), 0)
	if err != nil {
		t.Fatalf("Set returned error: %v", err)
	}

	data, err := cache.Get(ctx, "key1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if string(data) != "value1" {
		t.Fatalf("expected 'value1', got '%s'", string(data))
	}
}

func TestMemoryNotFound(t *testing.T) {
	cache := Memory()
	ctx := context.Background()

	_, err := cache.Get(ctx, "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestMemoryTTLExpiration(t *testing.T) {
	cache := Memory(WithDefaultTTL(10 * time.Minute))
	ctx := context.Background()

	err := cache.Set(ctx, "ephemeral", []byte("gone soon"), 1*time.Millisecond)
	if err != nil {
		t.Fatalf("Set returned error: %v", err)
	}

	time.Sleep(5 * time.Millisecond)

	_, err = cache.Get(ctx, "ephemeral")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after TTL expiry, got: %v", err)
	}
}

func TestMemoryDelete(t *testing.T) {
	cache := Memory()
	ctx := context.Background()

	cache.Set(ctx, "del-me", []byte("present"), 0)

	err := cache.Delete(ctx, "del-me")
	if err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	_, err = cache.Get(ctx, "del-me")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestMemoryMaxSize(t *testing.T) {
	cache := Memory(WithMaxSize(2))
	ctx := context.Background()

	cache.Set(ctx, "a", []byte("1"), 0)
	time.Sleep(1 * time.Millisecond)
	cache.Set(ctx, "b", []byte("2"), 0)
	time.Sleep(1 * time.Millisecond)
	cache.Set(ctx, "c", []byte("3"), 0)

	// "a" should be evicted as the oldest
	_, err := cache.Get(ctx, "a")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected 'a' to be evicted, got err: %v", err)
	}

	// "b" and "c" should still exist
	data, err := cache.Get(ctx, "b")
	if err != nil {
		t.Fatalf("expected 'b' to exist, got error: %v", err)
	}
	if string(data) != "2" {
		t.Fatalf("expected '2', got '%s'", string(data))
	}

	data, err = cache.Get(ctx, "c")
	if err != nil {
		t.Fatalf("expected 'c' to exist, got error: %v", err)
	}
	if string(data) != "3" {
		t.Fatalf("expected '3', got '%s'", string(data))
	}
}

func TestTieredGetFallthrough(t *testing.T) {
	l1 := Memory()
	l2 := Memory()
	ctx := context.Background()

	// Set value only in l2
	l2.Set(ctx, "deep", []byte("found"), 0)

	cache := Tiered(l1, l2)

	data, err := cache.Get(ctx, "deep")
	if err != nil {
		t.Fatalf("Tiered Get returned error: %v", err)
	}
	if string(data) != "found" {
		t.Fatalf("expected 'found', got '%s'", string(data))
	}

	// Verify backfill: l1 should now have the value
	data, err = l1.Get(ctx, "deep")
	if err != nil {
		t.Fatalf("expected l1 backfill, got error: %v", err)
	}
	if string(data) != "found" {
		t.Fatalf("expected backfilled 'found', got '%s'", string(data))
	}
}

func TestTieredSet(t *testing.T) {
	l1 := Memory()
	l2 := Memory()
	cache := Tiered(l1, l2)
	ctx := context.Background()

	err := cache.Set(ctx, "both", []byte("shared"), 0)
	if err != nil {
		t.Fatalf("Tiered Set returned error: %v", err)
	}

	for _, c := range []struct {
		name  string
		cache Cache
	}{
		{"l1", l1},
		{"l2", l2},
	} {
		data, err := c.cache.Get(ctx, "both")
		if err != nil {
			t.Fatalf("%s: expected value, got error: %v", c.name, err)
		}
		if string(data) != "shared" {
			t.Fatalf("%s: expected 'shared', got '%s'", c.name, string(data))
		}
	}
}

func TestTieredDelete(t *testing.T) {
	l1 := Memory()
	l2 := Memory()
	cache := Tiered(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "remove-me", []byte("bye"), 0)

	err := cache.Delete(ctx, "remove-me")
	if err != nil {
		t.Fatalf("Tiered Delete returned error: %v", err)
	}

	for _, c := range []struct {
		name  string
		cache Cache
	}{
		{"l1", l1},
		{"l2", l2},
	} {
		_, err := c.cache.Get(ctx, "remove-me")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: expected ErrNotFound after tiered delete, got: %v", c.name, err)
		}
	}
}
