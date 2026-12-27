package auth

import (
	"context"
	"errors"
	redis "github.com/go-redis/redis/v8"
)

type RedisClientAdapter struct{ Client redis.UniversalClient }

func (a RedisClientAdapter) Get(ctx context.Context, key string) (string, error) {
	if a.Client == nil {
		return "", errors.New("redis client is nil")
	}
	value, err := a.Client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrKeyNotFound
	}
	return value, err
}

// Legacy code consumes Val() for EXISTS and SCARD and ignores command errors.
func (a RedisClientAdapter) Exists(ctx context.Context, key string) int64 {
	if a.Client == nil {
		return 0
	}
	value, _ := a.Client.Exists(ctx, key).Result()
	return value
}
func (a RedisClientAdapter) SCard(ctx context.Context, key string) int64 {
	if a.Client == nil {
		return 0
	}
	value, _ := a.Client.SCard(ctx, key).Result()
	return value
}
