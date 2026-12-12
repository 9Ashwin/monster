package checker

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis is the subset of Redis commands the rules need. Keeping it narrow lets
// tests substitute an in-memory fake instead of a live server.
type Redis interface {
	Incr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	Eval(ctx context.Context, script string, keys []string, args ...any) *redis.Cmd
}
