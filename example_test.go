package cachex_test

import (
	"context"
	"fmt"
	"time"

	"github.com/helix-acme-corp-demo/cachex"
)

func ExampleMemory() {
	cache := cachex.Memory(
		cachex.WithDefaultTTL(5*time.Minute),
		cachex.WithMaxSize(1000),
	)
	ctx := context.Background()

	cache.Set(ctx, "user:42", []byte(`{"name":"Alice"}`), 0)
	data, err := cache.Get(ctx, "user:42")
	fmt.Println("error:", err)
	fmt.Println("data:", string(data))
	// Output:
	// error: <nil>
	// data: {"name":"Alice"}
}

func ExampleTiered() {
	l1 := cachex.Memory(cachex.WithDefaultTTL(1 * time.Minute))
	l2 := cachex.Memory(cachex.WithDefaultTTL(10 * time.Minute))
	cache := cachex.Tiered(l1, l2)

	ctx := context.Background()
	cache.Set(ctx, "key", []byte("value"), 0)

	data, err := cache.Get(ctx, "key")
	fmt.Println("error:", err)
	fmt.Println("data:", string(data))
	// Output:
	// error: <nil>
	// data: value
}
