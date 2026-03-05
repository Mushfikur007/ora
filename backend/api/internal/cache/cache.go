package cache

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var Ctx = context.Background()

func Connect(url string) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		log.Printf("warning: redis url parse error: %v", err)
		return
	}
	RDB = redis.NewClient(opts)
	if _, err := RDB.Ping(Ctx).Result(); err != nil {
		log.Printf("warning: redis ping failed: %v (caching disabled)", err)
		RDB = nil
	} else {
		log.Println("connected to Redis")
	}
}

func Get(key string) (string, error) {
	if RDB == nil {
		return "", redis.Nil
	}
	return RDB.Get(Ctx, key).Result()
}

func Set(key string, value string, ttl time.Duration) {
	if RDB == nil {
		return
	}
	RDB.Set(Ctx, key, value, ttl)
}

func Del(keys ...string) {
	if RDB == nil {
		return
	}
	RDB.Del(Ctx, keys...)
}
