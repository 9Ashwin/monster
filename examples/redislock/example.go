package redislock

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
)

func main() {
	// Create the go-redis client.
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	defer rdb.Close()

	// Create the RedisLock instance.
	lock := NewRedisLock(rdb, "my_lock_key")
	lock.SetExpire(30) // Lock expires after 30 seconds.

	// Acquire the lock.
	if acquired, err := lock.AcquireCtx(context.Background()); acquired {
		defer func() { _, _ = lock.ReleaseCtx(context.Background()) }()
		// Run the business logic while holding the lock.
		fmt.Println("Lock acquired, doing work...")
	} else {
		if err != nil {
			log.Printf("Failed to acquire lock: %v", err)
		} else {
			fmt.Println("Failed to acquire lock.")
		}
	}
}
