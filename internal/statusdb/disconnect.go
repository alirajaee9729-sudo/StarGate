package statusdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	redis "github.com/go-redis/redis/v8"
)

// DisconnectRedis is the verified Redis surface used by the legacy
// down_client path: resolve customer id, then remove online membership.
type DisconnectRedis interface {
	Get(context.Context, string) (string, error)
	RemoveMember(context.Context, string, string) error
	Delete(context.Context, string) error
}

type DisconnectPersister interface {
	PersistDisconnect(context.Context, UsageRecord, int64, string) error
}

var (
	ErrDisconnectUserMissing = errors.New("disconnect user mapping not found")
	ErrDisconnectDependency  = errors.New("disconnect dependency is nil")
)

type DisconnectRequest struct {
	Username       string
	ProfileName    string
	Server         string
	IP             string
	BR             int64
	BS             int64
	DateUpdate     int64
	DateDisconnect int64
}

// DisconnectService preserves the recovered legacy ordering: GET
// down-user:<username>, SRem on-id:<profile>, then SQL persistence.
type DisconnectService struct {
	Redis DisconnectRedis
	SQL   DisconnectPersister
}

func (s DisconnectService) Handle(ctx context.Context, req DisconnectRequest) error {
	if s.Redis == nil || s.SQL == nil {
		return ErrDisconnectDependency
	}
	if req.Username == "" || req.ProfileName == "" || req.Server == "" {
		return errors.New("username, profile and server are required")
	}
	customerID, err := s.Redis.Get(ctx, DownUserKey(req.Username))
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrDisconnectUserMissing
		}
		return fmt.Errorf("resolve disconnect customer: %w", err)
	}
	member := ComposeOnlineMember(customerID, req.Username, req.IP, req.Server)
	startedAt := int64(0)
	if raw, startErr := s.Redis.Get(ctx, OpenVPNStartKey(member)); startErr == nil {
		if parsed, parseErr := strconv.ParseInt(raw, 10, 64); parseErr == nil && parsed > 0 {
			startedAt = parsed
		}
	} else if !errors.Is(startErr, redis.Nil) {
		return fmt.Errorf("read OpenVPN start timestamp: %w", startErr)
	}
	if err := s.Redis.RemoveMember(ctx, req.ProfileName, member); err != nil {
		return fmt.Errorf("remove online membership: %w", err)
	}
	usage := UsageRecord{
		ProfileName: req.ProfileName,
		Server:      req.Server,
		CustomerID:  customerID,
		UsageType:   LegacyUsageType,
		BR:          req.BR,
		BS:          req.BS,
		Total:       UsageTotal(req.BR, req.BS),
		DateUpdate:  req.DateUpdate,
		StartedAt:   startedAt,
	}
	if err := s.SQL.PersistDisconnect(ctx, usage, req.DateDisconnect, customerID); err != nil {
		return fmt.Errorf("persist disconnect: %w", err)
	}
	// Best-effort cleanup only after SQL succeeds; a cleanup error must not trigger a retry of accounting.
	_ = s.Redis.Delete(ctx, OpenVPNStartKey(member))
	return nil
}
