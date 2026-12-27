package statusdb

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	redis "github.com/go-redis/redis/v8"
)

type fakeDisconnectRedis struct {
	calls     []string
	id        string
	start     string
	getErr    error
	getErrors map[string]error
	deleted   string
	removeErr error
	key       string
	member    string
}

func (f *fakeDisconnectRedis) Get(_ context.Context, key string) (string, error) {
	f.calls = append(f.calls, "get:"+key)
	f.key = key
	if strings.HasPrefix(key, DownUserPrefix) {
		return f.id, f.getErr
	}
	if f.getErrors != nil && f.getErrors[key] != nil {
		return "", f.getErrors[key]
	}
	if f.start != "" {
		return f.start, nil
	}
	return "", redis.Nil
}
func (f *fakeDisconnectRedis) Delete(_ context.Context, key string) error {
	f.calls = append(f.calls, "del")
	f.deleted = key
	return nil
}
func (f *fakeDisconnectRedis) RemoveMember(_ context.Context, profile, member string) error {
	f.calls = append(f.calls, "srem")
	f.key = OnlineIDKey(profile)
	f.member = member
	return f.removeErr
}

type fakeDisconnectSQL struct {
	calls    *[]string
	capture  *UsageRecord
	got      UsageRecord
	at       int64
	customer string
	err      error
}

func (f fakeDisconnectSQL) PersistDisconnect(_ context.Context, v UsageRecord, at int64, customer string) error {
	*f.calls = append(*f.calls, "sql")
	f.got, f.at, f.customer = v, at, customer
	if f.capture != nil {
		*f.capture = v
	}
	return f.err
}
func TestDisconnectServiceOrderingAndValues(t *testing.T) {
	calls := []string{}
	r := &fakeDisconnectRedis{id: "customer-9", start: "99"}
	var saved UsageRecord
	s := DisconnectService{Redis: r, SQL: fakeDisconnectSQL{calls: &calls, capture: &saved}}
	req := DisconnectRequest{Username: "user-x", ProfileName: "profile-y", Server: "ger2", IP: "10.0.0.2", BR: 12, BS: 34, DateUpdate: 100, DateDisconnect: 101}
	if err := s.Handle(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.calls, []string{"get:down-user:user-x", "get:ovl:openvpn:start:customer-9user-x:10.0.0.2ger2", "srem", "del"}) || !reflect.DeepEqual(calls, []string{"sql"}) {
		t.Fatalf("unexpected sequence: redis=%v sql=%v", r.calls, calls)
	}
	if r.key != "on-id:profile-y" || r.member != "customer-9user-x:10.0.0.2ger2" || r.deleted != OpenVPNStartKey(r.member) || !reflect.DeepEqual(calls, []string{"sql"}) || saved.StartedAt != 99 {
		t.Fatalf("unexpected SRem: key=%q member=%q", r.key, r.member)
	}
}
func TestDisconnectServiceStopsOnMissingUser(t *testing.T) {
	r := &fakeDisconnectRedis{getErr: redis.Nil}
	calls := []string{}
	s := DisconnectService{Redis: r, SQL: fakeDisconnectSQL{calls: &calls}}
	err := s.Handle(context.Background(), DisconnectRequest{Username: "u", ProfileName: "p", Server: "s"})
	if !errors.Is(err, ErrDisconnectUserMissing) {
		t.Fatalf("got %v", err)
	}
	if len(r.calls) != 1 || len(calls) != 0 {
		t.Fatalf("unexpected calls: %v %v", r.calls, calls)
	}
}
func TestDisconnectServiceStopsOnRedisGetError(t *testing.T) {
	r := &fakeDisconnectRedis{getErr: errors.New("redis down")}
	calls := []string{}
	s := DisconnectService{Redis: r, SQL: fakeDisconnectSQL{calls: &calls}}
	if err := s.Handle(context.Background(), DisconnectRequest{Username: "u", ProfileName: "p", Server: "s"}); err == nil {
		t.Fatal("expected error")
	}
	if len(r.calls) != 1 || len(calls) != 0 {
		t.Fatalf("unexpected calls: %v %v", r.calls, calls)
	}
}
func TestDisconnectServiceStopsOnSRemError(t *testing.T) {
	r := &fakeDisconnectRedis{id: "c", removeErr: errors.New("srem failed")}
	calls := []string{}
	s := DisconnectService{Redis: r, SQL: fakeDisconnectSQL{calls: &calls}}
	if err := s.Handle(context.Background(), DisconnectRequest{Username: "u", ProfileName: "p", Server: "s"}); err == nil {
		t.Fatal("expected error")
	}
	if !reflect.DeepEqual(r.calls, []string{"get:down-user:u", "get:ovl:openvpn:start:cu:s", "srem"}) || len(calls) != 0 {
		t.Fatalf("unexpected calls: %v %v", r.calls, calls)
	}
}
func TestDisconnectServicePropagatesSQLFailureAfterRedis(t *testing.T) {
	r := &fakeDisconnectRedis{id: "c"}
	calls := []string{}
	s := DisconnectService{Redis: r, SQL: fakeDisconnectSQL{calls: &calls, err: errors.New("sql failed")}}
	if err := s.Handle(context.Background(), DisconnectRequest{Username: "u", ProfileName: "p", Server: "s"}); err == nil {
		t.Fatal("expected error")
	}
	if !reflect.DeepEqual(r.calls, []string{"get:down-user:u", "get:ovl:openvpn:start:cu:s", "srem"}) || !reflect.DeepEqual(calls, []string{"sql"}) {
		t.Fatalf("unexpected calls: %v %v", r.calls, calls)
	}
}
