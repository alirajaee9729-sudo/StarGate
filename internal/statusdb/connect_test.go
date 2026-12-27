package statusdb

import (
	"context"
	"errors"
	redis "github.com/go-redis/redis/v8"
	"reflect"
	"testing"
)

type fakeConnectRedis struct {
	calls                 []string
	values                map[string]string
	count                 int64
	getErr                map[string]error
	cardErr, addErr       error
	addedKey, addedMember string
	startedAt             int64
}

func (f *fakeConnectRedis) Get(_ context.Context, k string) (string, error) {
	f.calls = append(f.calls, "GET "+k)
	return f.values[k], f.getErr[k]
}
func (f *fakeConnectRedis) SCard(_ context.Context, k string) (int64, error) {
	f.calls = append(f.calls, "SCARD "+k)
	return f.count, f.cardErr
}
func (f *fakeConnectRedis) AddMemberWithStart(_ context.Context, p, m string, startedAt int64) error {
	f.calls = append(f.calls, "SADD")
	f.addedKey = OnlineIDKey(p)
	f.addedMember = m
	f.startedAt = startedAt
	return f.addErr
}
func TestConnectServiceAcceptedAndOrdered(t *testing.T) {
	f := &fakeConnectRedis{values: map[string]string{UserKey("u"): "cid", UserDuplicateKey("cid"): "3"}, getErr: map[string]error{}, count: 2}
	err := (ConnectService{Redis: f}).Handle(context.Background(), ConnectRequest{Username: "u", ProfileName: "p", Server: "s", IP: "1.2.3.4"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"GET user:u", "SCARD on-id:p", "GET user-dup:cid", "SADD"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls %v want %v", f.calls, want)
	}
	if f.addedKey != "on-id:p" || f.addedMember != "cidu:1.2.3.4s" || f.startedAt <= 0 {
		t.Fatalf("bad member: %q %q", f.addedKey, f.addedMember)
	}
}
func TestConnectServiceRejectsLimitAndMissingData(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		getErr map[string]error
		count  int64
		want   error
	}{
		{"limit reached", map[string]string{UserKey("u"): "c", UserDuplicateKey("c"): "2"}, map[string]error{}, 2, ErrDuplicateLimitReached},
		{"user missing", map[string]string{}, map[string]error{UserKey("u"): redis.Nil}, 0, ErrConnectUserMissing},
		{"limit missing", map[string]string{UserKey("u"): "c"}, map[string]error{UserDuplicateKey("c"): redis.Nil}, 0, ErrDuplicateLimitMissing},
		{"bad limit", map[string]string{UserKey("u"): "c", UserDuplicateKey("c"): "bad"}, map[string]error{}, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeConnectRedis{values: tt.values, getErr: tt.getErr, count: tt.count}
			err := (ConnectService{Redis: f}).Handle(context.Background(), ConnectRequest{Username: "u", ProfileName: "p", Server: "s"})
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("got %v want %v", err, tt.want)
			}
			if tt.want == nil && err == nil {
				t.Fatal("expected parse error")
			}
			if f.addedMember != "" {
				t.Fatal("member added on rejected request")
			}
		})
	}
}
func TestConnectServiceStopsOnRedisErrors(t *testing.T) {
	f := &fakeConnectRedis{values: map[string]string{UserKey("u"): "c"}, getErr: map[string]error{}, cardErr: errors.New("scard failed")}
	if err := (ConnectService{Redis: f}).Handle(context.Background(), ConnectRequest{Username: "u", ProfileName: "p", Server: "s"}); err == nil {
		t.Fatal("expected error")
	}
	if len(f.calls) != 2 {
		t.Fatalf("unexpected calls %v", f.calls)
	}
}
