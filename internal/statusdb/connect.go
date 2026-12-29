package statusdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	redis "github.com/go-redis/redis/v8"
)

var (
	ErrConnectUserMissing    = errors.New("connect user mapping not found")
	ErrDuplicateLimitMissing = errors.New("connect duplication limit not found")
	ErrDuplicateLimitReached = errors.New("connect duplication limit reached")
	ErrConnectDependency     = errors.New("connect dependency is nil")
)

type ConnectRedis interface {
	Get(context.Context, string) (string, error)
	SCard(context.Context, string) (int64, error)
	AddMemberWithStart(context.Context, string, string, int64) error
}

type ConnectRequest struct {
	Username    string
	ProfileName string
	Server      string
	IP          string
}

// ConnectService implements the recovered up_client/up_client_radius flow:
// resolve customer id, check online cardinality, read/parse duplication limit,
// then add the serialized online member. No SQL side effect is performed.
type ConnectService struct{ Redis ConnectRedis }

func (s ConnectService) Handle(ctx context.Context, req ConnectRequest) error {
	if s.Redis == nil {
		return ErrConnectDependency
	}
	if req.Username == "" || req.ProfileName == "" || req.Server == "" {
		return errors.New("username, profile and server are required")
	}
	customerID, err := s.Redis.Get(ctx, UserKey(req.Username))
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrConnectUserMissing
		}
		return fmt.Errorf("resolve connect customer: %w", err)
	}
	count, err := s.Redis.SCard(ctx, OnlineIDKey(req.ProfileName))
	if err != nil {
		return fmt.Errorf("read online membership count: %w", err)
	}
	limitText, err := s.Redis.Get(ctx, UserDuplicateKey(customerID))
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrDuplicateLimitMissing
		}
		return fmt.Errorf("read duplication limit: %w", err)
	}
	limit, err := strconv.ParseInt(limitText, 10, 64)
	if err != nil {
		return fmt.Errorf("parse duplication limit: %w", err)
	}
	if limit <= count {
		return ErrDuplicateLimitReached
	}
	member := ComposeOnlineMember(customerID, req.Username, req.IP, req.Server)
	startedAt := time.Now().Unix()
	if err := s.Redis.AddMemberWithStart(ctx, req.ProfileName, member, startedAt); err != nil {
		return fmt.Errorf("add online membership: %w", err)
	}
	return nil
}
