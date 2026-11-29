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