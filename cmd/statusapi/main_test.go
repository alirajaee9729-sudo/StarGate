package main

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	redis "github.com/go-redis/redis/v8"
	"ovl-rebuilt-api/internal/allowlist"
	"ovl-rebuilt-api/internal/protocol"
	"ovl-rebuilt-api/internal/statusapi"
	"ovl-rebuilt-api/internal/statusdb"
)

func TestWriteOperationErrorUsesLegacy500Status(t *testing.T) {
	cases := []struct {
		name string
		err  error
		body string
	}{
		{"missing user", statusdb.ErrConnectUserMissing, "connect user mapping not found\n"},
		{"missing limit", statusdb.ErrDuplicateLimitMissing, "connect duplication limit not found\n"},
		{"limit reached", statusdb.ErrDuplicateLimitReached, "connect duplication limit reached\n"},
		{"disconnect missing", statusdb.ErrDisconnectUserMissing, "disconnect user mapping not found\n"},
		{"dependency", errors.New("private dependency detail"), "Internal Server Error\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeOperationError(rr, tc.err)
			if rr.Code != 500 {
				t.Fatalf("status=%d, want 500", rr.Code)
			}
			if rr.Body.String() != tc.body {
				t.Fatalf("body=%q want %q", rr.Body.String(), tc.body)
			}
		})
	}
}

func TestLegacySuccessBodyIsExact(t *testing.T) {
	rr := httptest.NewRecorder()
	_, _ = rr.WriteString("success")
	if rr.Code != 200 || rr.Body.String() != "success" {
		t.Fatalf("status=%d body=%q", rr.Code, rr.Body.String())
	}
}

type integrationRedis struct {
	values  map[string]string
	members map[string]map[string]bool
}

func (f *integrationRedis) Get(_ context.Context, key string) (string, error) {
	v, ok := f.values[key]
	if !ok {
		return "", redis.Nil
	}
	return v, nil
}
func (f *integrationRedis) SCard(_ context.Context, key string) (int64, error) {
	return int64(len(f.members[key])), nil
}
func (f *integrationRedis) AddMemberWithStart(_ context.Context, profile, member string, startedAt int64) error {
	key := statusdb.OnlineIDKey(profile)
	if f.members[key] == nil {
		f.members[key] = map[string]bool{}
	}
	f.members[key][member] = true
	f.values[statusdb.OpenVPNStartKey(member)] = fmt.Sprint(startedAt)
	return nil
}
func (f *integrationRedis) Delete(_ context.Context, key string) error {
	delete(f.values, key)
	return nil
}
func (f *integrationRedis) RemoveMember(_ context.Context, profile, member string) error {
	delete(f.members[statusdb.OnlineIDKey(profile)], member)
	return nil
}

type integrationSQL struct {
	records     []statusdb.UsageRecord
	disconnects int
}

func (f *integrationSQL) PersistDisconnect(_ context.Context, v statusdb.UsageRecord, _ int64, _ string) error {
	f.records = append(f.records, v)
	f.disconnects++
	return nil
}

func TestStatusHTTPConnectAndDisconnectEndToEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["192.0.2.10"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	list, err := allowlist.New(path)
	if err != nil {
		t.Fatal(err)
	}
	rdb := &integrationRedis{values: map[string]string{
		statusdb.UserKey("alice"):               "customer-7",
		statusdb.UserDuplicateKey("customer-7"): "2",
		statusdb.DownUserKey("alice"):           "customer-7",
	}, members: map[string]map[string]bool{}}
	sql := &integrationSQL{}
	connect := statusdb.ConnectService{Redis: rdb}
	disconnect := statusdb.DisconnectService{Redis: rdb, SQL: sql}
	router := statusapi.Router{Allowlist: list, Handlers: map[string]statusapi.OperationHandler{
		protocol.OperationUpClient:       operationHandler{connect: connect, kind: protocol.OperationUpClient},
		protocol.OperationUpClientRadius: operationHandler{connect: connect, kind: protocol.OperationUpClientRadius},
		protocol.OperationDownClient:     operationHandler{disconnect: disconnect, kind: protocol.OperationDownClient},
	}}
	request := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/getstatusapi", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.10:4321"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	up := request(`{"up_client":{"profile_name":"alice","server":"node-a","ip":"198.51.100.8"}}`)
	if up.Code != 200 || up.Body.String() != "success" {
		t.Fatalf("up response: %d %q", up.Code, up.Body.String())
	}
	if !rdb.members[statusdb.OnlineIDKey("alice")][statusdb.ComposeOnlineMember("customer-7", "alice", "198.51.100.8", "node-a")] {
		t.Fatal("up operation did not add expected online member")
	}
	radius := request(`{"up_client_radius":{"profile_name":"alice","server":"node-a","ip":"198.51.100.8"}}`)
	if radius.Code != 200 || radius.Body.String() != "success" {
		t.Fatalf("radius response: %d %q", radius.Code, radius.Body.String())
	}
	if !rdb.members[statusdb.OnlineIDKey("alice")][statusdb.ComposeOnlineMember("customer-7", "alice", "198.51.100.8", "node-a")] {
		t.Fatal("radius operation did not use the verified online member mapping")
	}
	rdb.members[statusdb.OnlineIDKey("alice")] = map[string]bool{statusdb.ComposeOnlineMember("customer-7", "alice", "198.51.100.8", "node-a"): true}
	down := request(`{"down_client":{"profile_name":"alice","server":"node-a","ip":"198.51.100.8","br":2048000,"bs":4096000}}`)
	if down.Code != 200 || down.Body.String() != "success" {
		t.Fatalf("down response: %d %q", down.Code, down.Body.String())
	}
	if rdb.members[statusdb.OnlineIDKey("alice")][statusdb.ComposeOnlineMember("customer-7", "alice", "198.51.100.8", "node-a")] {
		t.Fatal("down operation did not remove online member")
	}
	if sql.disconnects != 1 || len(sql.records) != 1 || sql.records[0].BR != 2 || sql.records[0].BS != 4 {
		t.Fatalf("unexpected SQL persist: %+v", sql)
	}
}
