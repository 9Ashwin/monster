package cache

import (
	"github.com/redis/go-redis/v9"
)

const (
	// Redis time units are in seconds.
	TimeUnit_MIN   = 60           // 1 minute
	TimeUnit_10MIN = 10 * 60      // 10 minutes
	TimeUnit_HOUR  = 60 * 60      // 1 hour
	TimeUnit_DAY   = 24 * 60 * 60 // 1 day
)

// base is the base cache struct.
type base struct {
	redisClient *redis.Client
	keyPrefix   string
}

func (b *base) buildKey(key string) string {
	return "monster:" + b.keyPrefix + key
}
