package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

//Create redis connection
func NewRedisCache(redisURL string) (*RedisCache, error) {
	options, err := redis.ParseURL(redisURL)

	if err != nil {
		return nil, fmt.Errorf("parse redis URl: %w", err)
	}

	client := redis.NewClient(options)

	return &RedisCache{client: client}, nil
}

//Take data from redis
func(r *RedisCache) Get(ctx context.Context, key string, destination any) (bool, error) {
	value, err := r.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err := json.Unmarshal([]byte(value), destination); err != nil {
		return false, err
	}

	return true, nil
}

//Store data to redis
func(r *RedisCache) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	data, err := json.Marshal(value)

	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, data, expiration).Err()
}

//Close redis conn
func(r *RedisCache) Close() error {
	return r.client.Close()
}

//Deletes a cache key
func(r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

//Invalidate cache key by prefix, since there's a HASH applied 
func(r *RedisCache) InvalidateProductList(ctx context.Context) error {
	var cursor uint64

	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, "products:list:*", 100).Result()

		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		cursor = nextCursor

		if cursor == 0 {
			break
		}
	}

	return nil
}

// Check whether a key exists
func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
    count, err := r.client.Exists(ctx, key).Result()
    if err != nil {
        return false, err
    }

    return count > 0, nil
}

// Increment a key atomically
func (r *RedisCache) Increment(ctx context.Context, key string) (int64, error) {
    return r.client.Incr(ctx, key).Result()
}

// Set key expiration
func (r *RedisCache) Expire(ctx context.Context, key string, expiration time.Duration,) error {
    return r.client.Expire(ctx, key, expiration).Err()
}

// Store plain string with expiration
func (r *RedisCache) SetString(ctx context.Context, key string, value string, expiration time.Duration) error {
    return r.client.Set(ctx, key, value, expiration).Err()
}

// Delete multiple keys
func (r *RedisCache) DeleteMany(ctx context.Context, keys ...string) error {
    return r.client.Del(ctx, keys...).Err()
}