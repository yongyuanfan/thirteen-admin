package storage

import (
	"context"
	"testing"
	"time"
)

func TestFileCacheSetNXAndAdd(t *testing.T) {
	cache := &fileCache{root: t.TempDir()}
	ctx := context.Background()
	ok, err := cache.SetNX(ctx, "leader", "a", time.Second)
	if err != nil || !ok {
		t.Fatalf("first setnx = %v %v", ok, err)
	}
	ok, err = cache.SetNX(ctx, "leader", "b", time.Second)
	if err != nil || ok {
		t.Fatalf("second setnx = %v %v", ok, err)
	}
	n, err := cache.Add(ctx, "count", 1, time.Minute)
	if err != nil || n != 1 {
		t.Fatalf("add = %d %v", n, err)
	}
	n, err = cache.Add(ctx, "count", 1, time.Minute)
	if err != nil || n != 2 {
		t.Fatalf("add = %d %v", n, err)
	}
	if err := cache.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}
