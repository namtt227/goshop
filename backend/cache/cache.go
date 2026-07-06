package cache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const CatalogTTL = 5 * time.Minute

func GetJSON(ctx context.Context, client *redis.Client, key string, dest interface{}) bool {
	if client == nil {
		return false
	}

	raw, err := client.Get(ctx, key).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("redis get %s failed: %v", key, err)
		}
		return false
	}

	if err := json.Unmarshal(raw, dest); err != nil {
		log.Printf("redis unmarshal %s failed: %v", key, err)
		return false
	}

	return true
}

func SetJSON(ctx context.Context, client *redis.Client, key string, value interface{}, ttl time.Duration) {
	if client == nil {
		return
	}

	raw, err := json.Marshal(value)
	if err != nil {
		log.Printf("redis marshal %s failed: %v", key, err)
		return
	}

	if err := client.Set(ctx, key, raw, ttl).Err(); err != nil {
		log.Printf("redis set %s failed: %v", key, err)
	}
}

func Delete(ctx context.Context, client *redis.Client, keys ...string) {
	if client == nil || len(keys) == 0 {
		return
	}

	if err := client.Del(ctx, keys...).Err(); err != nil {
		log.Printf("redis delete failed: %v", err)
	}
}

func DeleteByPattern(ctx context.Context, client *redis.Client, pattern string) {
	if client == nil {
		return
	}

	var cursor uint64
	for {
		keys, next, err := client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			log.Printf("redis scan %s failed: %v", pattern, err)
			return
		}

		Delete(ctx, client, keys...)
		if next == 0 {
			return
		}
		cursor = next
	}
}
