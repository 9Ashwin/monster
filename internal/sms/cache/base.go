package cache

import (
	"github.com/redis/go-redis/v9"
)

const (
	// Redis 的时间单位是秒
	TimeUnit_MIN   = 60           // 1分钟
	TimeUnit_10MIN = 10 * 60      // 10分钟
	TimeUnit_HOUR  = 60 * 60      // 1小时
	TimeUnit_DAY   = 24 * 60 * 60 // 1天
)

// base 缓存基础结构
type base struct {
	redisClient *redis.Client
	keyPrefix   string
}

func (b *base) buildKey(key string) string {
	return "monster:" + b.keyPrefix + key
}
