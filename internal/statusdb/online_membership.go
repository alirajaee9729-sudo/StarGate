package statusdb

import (
	"context"
	"errors"
)

// SetMutator is the minimal Redis set interface used by the recovered status
// callbacks. A go-redis Pipeliner satisfies this interface.
type SetMutator interface {
	SAdd(ctx context.Context, key string, members ...interface{}) error
	SRem(ctx context.Context, key string, members ...interface{}) error
}

var ErrEmptyOnlineMember = errors.New("online membership member must not be empty")

// ComposeOnlineMember reproduces the legacy member format recovered from
// the deployed status binary's DWARF names and closure capture offsets:
// custID + username + ":" + ip + server.
func ComposeOnlineMember(custID, username, ip, server string) string {
	return custID + username + ":" + ip + server
}

// AddOnlineMember mirrors the verified up_client and up_client_radius
// callback operation. member must be produced by ComposeOnlineMember.
func AddOnlineMember(ctx context.Context, redis SetMutator, profile, member string) error {
	if member == "" {
		return ErrEmptyOnlineMember
	}
	return redis.SAdd(ctx, OnlineIDKey(profile), member)
}

// RemoveOnlineMember mirrors the verified down_client callback operation.
func RemoveOnlineMember(ctx context.Context, redis SetMutator, profile, member string) error {
	if member == "" {
		return ErrEmptyOnlineMember
	}
	return redis.SRem(ctx, OnlineIDKey(profile), member)
}
