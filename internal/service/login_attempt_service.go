package service

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const (
    maxLoginAttempts = 5
    attemptWindow    = 15 * time.Minute
    lockoutDuration  = 15 * time.Minute
)

type LoginAttemptStore interface {
    Exists(ctx context.Context, key string) (bool, error)
    Increment(ctx context.Context, key string) (int64, error)
    Expire(ctx context.Context, key string, expiration time.Duration) error
    SetString(ctx context.Context, key string, value string, expiration time.Duration) error
    DeleteMany(ctx context.Context, keys ...string) error
}

type LoginAttemptService struct {
    redis LoginAttemptStore
}

func NewLoginAttemptService(redisStore LoginAttemptStore) *LoginAttemptService {
    return &LoginAttemptService{
        redis: redisStore,
    }
}

func normalizeEmail(email string) string {
    return strings.ToLower(strings.TrimSpace(email))
}

func (s *LoginAttemptService) IsLocked(ctx context.Context, email string) (bool, error) {
    email = normalizeEmail(email)

    key := fmt.Sprintf("login:lockout:%s", email)

    return s.redis.Exists(ctx, key)
}

func (s *LoginAttemptService) RecordFailure(ctx context.Context, email string) error {
    email = normalizeEmail(email)

    attemptsKey := fmt.Sprintf("login:attempts:%s", email)
    lockoutKey := fmt.Sprintf("login:lockout:%s", email)

    attempts, err := s.redis.Increment(ctx, attemptsKey)
    if err != nil {
        return err
    }

    if attempts == 1 {
        if err := s.redis.Expire(ctx, attemptsKey, attemptWindow); err != nil {
            return err
        }
    }

    if attempts >= maxLoginAttempts {
        return s.redis.SetString(
            ctx,
            lockoutKey,
            "1",
            lockoutDuration,
        )
    }

    return nil
}

func (s *LoginAttemptService) Reset(ctx context.Context, email string) error {
    email = normalizeEmail(email)

    attemptsKey := fmt.Sprintf("login:attempts:%s", email)
    lockoutKey := fmt.Sprintf("login:lockout:%s", email)

    return s.redis.DeleteMany(ctx, attemptsKey, lockoutKey)
}
