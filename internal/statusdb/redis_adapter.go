package statusdb

import (
	"context"
	"errors"
	"strconv"
	"time"

	redis "github.com/go-redis/redis/v8"
)

// RedisClientAdapter exposes only the command surface recovered for status_api.
type RedisClientAdapter struct{ Client redis.UniversalClient }

func (r RedisClientAdapter) Get(ctx context.Context, key string) (string, error) {
	if r.Client == nil {
		return "", errors.New("redis client is nil")
	}
	return r.Client.Get(ctx, key).Result()
}

func (r RedisClientAdapter) Exists(ctx context.Context, key string) (int64, error) {
	if r.Client == nil {
		return 0, errors.New("redis client is nil")
	}
	return r.Client.Exists(ctx, key).Result()
}

func (r RedisClientAdapter) SCard(ctx context.Context, key string) (int64, error) {
	if r.Client == nil {
		return 0, errors.New("redis client is nil")
	}
	return r.Client.SCard(ctx, key).Result()
}

func (r RedisClientAdapter) AddMemberWithStart(ctx context.Context, profile, member string, startedAt int64) error {
	if r.Client == nil {
		return errors.New("redis client is nil")
	}
	_, err := r.Client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.SAdd(ctx, OnlineIDKey(profile), member)
		pipe.Set(ctx, OpenVPNStartKey(member), strconv.FormatInt(startedAt, 10), 365*24*time.Hour)
		return nil
	})
	return err
}

func (r RedisClientAdapter) Delete(ctx context.Context, key string) error {
	if r.Client == nil {
		return errors.New("redis client is nil")
	}
	return r.Client.Del(ctx, key).Err()
}

func (r RedisClientAdapter) RemoveMember(ctx context.Context, profile, member string) error {
	if r.Client == nil {
		return errors.New("redis client is nil")
	}
	_, err := r.Client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.SRem(ctx, OnlineIDKey(profile), member)
		return nil
	})
	return err
}
