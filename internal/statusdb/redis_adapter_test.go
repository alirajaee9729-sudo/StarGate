package statusdb

import (
	"context"
	"testing"

	redis "github.com/go-redis/redis/v8"
)

func TestRedisAdapterNilClientReturnsError(t *testing.T) {
	a := RedisClientAdapter{}
	if _, err := a.Get(context.Background(), "x"); err == nil {
		t.Fatal("Get should reject nil client")
	}
	if _, err := a.Exists(context.Background(), "x"); err == nil {
		t.Fatal("Exists should reject nil client")
	}
	if _, err := a.SCard(context.Background(), "x"); err == nil {
		t.Fatal("SCard should reject nil client")
	}
	if err := a.AddMemberWithStart(context.Background(), "p", "m", 123); err == nil {
		t.Fatal("AddMemberWithStart should reject nil client")
	}
	if err := a.Delete(context.Background(), "k"); err == nil {
		t.Fatal("Delete should reject nil client")
	}
	if err := a.RemoveMember(context.Background(), "p", "m"); err == nil {
		t.Fatal("RemoveMember should reject nil client")
	}
}

func TestRedisAdapterWithMiniredisUnavailable(t *testing.T) {
	// Compile-time contract check against the same go-redis v8 interface used
	// by the deployed executable. No network or Redis mutation occurs.
	var _ redis.UniversalClient = (redis.UniversalClient)(nil)
	var _ interface {
		Get(context.Context, string) (string, error)
	} = RedisClientAdapter{}
}
