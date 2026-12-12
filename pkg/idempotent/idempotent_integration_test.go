//go:build integration

package idempotent_test

import (
	"context"
	"sync"
	"testing"

	goredis "github.com/redis/go-redis/v9"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/ashwinyue/monster/pkg/idempotent"
)

// TestTokenLifecycle verifies single-use semantics, concurrent consumption and
// release-on-failure against a real Redis.
func TestTokenLifecycle(t *testing.T) {
	ctx := context.Background()

	container, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	addr, err := container.Endpoint(ctx, "")
	if err != nil {
		t.Fatalf("redis endpoint: %v", err)
	}
	rds := goredis.NewClient(&goredis.Options{Addr: addr})
	t.Cleanup(func() { _ = rds.Close() })

	idt := idempotent.New(idempotent.WithRedis(rds), idempotent.WithExpire(1))

	token, err := idt.Token(ctx)
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if token == "" {
		t.Fatal("empty token")
	}

	ok, err := idt.Check(ctx, token)
	if err != nil || !ok {
		t.Fatalf("first check = %v, %v; want true, nil", ok, err)
	}
	ok, err = idt.Check(ctx, token)
	if err != nil || ok {
		t.Fatalf("second check = %v, %v; want false, nil", ok, err)
	}

	if err := idt.Release(ctx, token); err != nil {
		t.Fatalf("Release: %v", err)
	}
	ok, err = idt.Check(ctx, token)
	if err != nil || !ok {
		t.Fatalf("check after release = %v, %v; want true, nil", ok, err)
	}

	t.Run("concurrent consumers", func(t *testing.T) {
		token, err := idt.Token(ctx)
		if err != nil {
			t.Fatal(err)
		}

		var (
			wg      sync.WaitGroup
			mu      sync.Mutex
			holders int
		)
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := idt.Check(ctx, token)
				if err != nil {
					t.Errorf("Check: %v", err)
					return
				}
				if ok {
					mu.Lock()
					holders++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()

		if holders != 1 {
			t.Fatalf("%d consumers consumed the token, want exactly 1", holders)
		}
	})
}
