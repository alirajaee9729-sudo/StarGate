package nodeagent_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/adapters/radius"
	"ovl-rebuilt-api/internal/nodeagent"
	"ovl-rebuilt-api/internal/unifiedsession"
	"ovl-rebuilt-api/internal/unifiedshadowapi"
)

const (
	radiusNode   = "123e4567-e89b-42d3-a456-426614174000"
	radiusServer = "223e4567-e89b-42d3-a456-426614174000"
)

func radiusFixtures(t *testing.T, now int64) []nodeagent.UnifiedEvent {
	t.Helper()
	var sources []radius.SourceBinding
	// Same NAS name and external session ID, including two ocserv endpoints.
	for i, p := range []accounting.Protocol{accounting.Cisco, accounting.Cisco, accounting.L2TP, accounting.IKEv2} {
		sources = append(sources, radius.SourceBinding{
			EndpointUUID: fmt.Sprintf("323e4567-e89b-42d3-a456-%012d", i+1),
			Protocol:     p, NASIdentifier: "test-nas", NASIP: fmt.Sprintf("192.0.2.%d", i+1),
			NodeUUID: radiusNode, ServerUUID: radiusServer, Enabled: true,
		})
	}
	b, err := json.Marshal(sources)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := radius.LoadSourceRegistry(b)
	if err != nil {
		t.Fatal(err)
	}
	var events []nodeagent.UnifiedEvent
	sessions := map[string]bool{}
	ids := map[string]bool{}
	for i, s := range sources {
		var session string
		for step, typ := range []string{"start", "interim", "stop"} {
			args := []string{[]string{"1", "Interim-Update", "2"}[step], "shadow-user", "same-id", s.NASIP}
			if s.Protocol != accounting.Cisco {
				args = append(args, "17")
			}
			args = append(args, "198.51.100.1")
			in, out := uint64(0), uint64(0)
			if step == 0 {
				args = append(args, "", "", "", "")
			} else {
				in = 1<<32 + uint64(10*step+i)
				out = 2<<32 + uint64(100*step+i)
				args = append(args, strconv.Itoa(10*step+i), strconv.Itoa(100*step+i), "1", "2")
			}
			highWord := len(args) - 1
			at := now - 2 + int64(step)
			args = append(args, strconv.Itoa(step), strconv.FormatInt(at, 10))
			if s.Protocol == accounting.Cisco {
				args = append(args, "test-caller")
			}
			args = append(args, s.NASIdentifier)
			if step > 0 {
				invalid := append([]string(nil), args...)
				invalid[highWord] = ""
				if _, err := radius.DecodeAndMapFreeRADIUSExecArgs(radiusNode, registry, s.Protocol, invalid); err == nil {
					t.Fatalf("%s accepted missing high word", s.Protocol)
				}
			}
			unknown := append([]string(nil), args...)
			unknown[3] = "192.0.2.250"
			if _, err := radius.DecodeAndMapFreeRADIUSExecArgs(radiusNode, registry, s.Protocol, unknown); !errors.Is(err, radius.ErrUnknownSource) {
				t.Fatalf("unregistered NAS: %v", err)
			}
			e, err := radius.DecodeAndMapFreeRADIUSExecArgs(radiusNode, registry, s.Protocol, args)
			if err != nil {
				t.Fatalf("source %d %s: %v", i, typ, err)
			}
			if step == 0 {
				session = e.SessionUUID
				if sessions[session] {
					t.Fatalf("endpoint %d reused a session", i)
				}
				sessions[session] = true
			}
			if e.SessionUUID != session || ids[e.EventID] || e.Protocol != string(s.Protocol) || e.ExternalSessionID != "same-id" || e.Username != "shadow-user" || e.Type != typ || e.EventTime != at || e.InputBytes != in || e.OutputBytes != out {
				t.Fatalf("source %d %s mapping: %+v", i, typ, e)
			}
			ids[e.EventID] = true
			events = append(events, e)
		}
	}
	return events
}

func TestRadiusShadowLifecycle(t *testing.T) { runRadiusShadow(t, nil, nil) }

// Only the private sockets created by scripts/test-radius-shadow.py are used.
// Never inherit the normal application or integration test DSN.
func TestRadiusShadowSQL(t *testing.T) {
	dir := os.Getenv("OVL_RADIUS_FIXTURE_DIR")
	if dir == "" {
		t.Skip("run scripts/test-radius-shadow.py for isolated SQL and Redis")
	}
	if !regexp.MustCompile("^/tmp/ovl-radius-[a-zA-Z0-9_-]+$").MatchString(dir) {
		t.Fatal("expected disposable radius fixture directory")
	}
	db, err := sql.Open("mysql", "ovl_fixture@unix("+filepath.Join(dir, "db.sock")+")/ovl_radius_fixture?timeout=3s&readTimeout=5s&writeTimeout=5s")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cache := redis.NewClient(&redis.Options{Network: "unix", Addr: filepath.Join(dir, "cache.sock")})
	defer cache.Close()
	runRadiusShadow(t, db, cache)
}

func runRadiusShadow(t *testing.T, db *sql.DB, cache *redis.Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	now := time.Now().Unix()
	events := append(radiusFixtures(t, now), vpnFixtures(t, now)...)
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	public := base64.StdEncoding.EncodeToString(pub)
	memory := &e2eStore{}
	handler := unifiedshadowapi.Handler{
		Nodes: e2eNodes{node: unifiedshadowapi.Node{Slug: "test-node", ServerUUID: radiusServer, Status: "active", ServerStatus: "active", PublicKey: public, SourceCIDRs: []string{"127.0.0.1/32"}, Capabilities: map[string]bool{"cisco": true, "l2tp": true, "ikev2": true, "wireguard": true, "openvpn": true}}},
		Users: e2eUsers{}, Nonces: &e2eNonces{}, Store: memory,
	}
	if db != nil {
		_, err := db.ExecContext(ctx, `INSERT INTO ovl_nodes(node_uuid,server_uuid,slug,display_name,signing_public_key,source_cidrs_json,capabilities_json,status)
   VALUES(?,?,'test-node','Fixture',?,'["127.0.0.1/32"]','["cisco","l2tp","ikev2","wireguard","openvpn"]','active')`, radiusNode, radiusServer, public)
		if err != nil {
			t.Fatal(err)
		}
		handler.Nodes = unifiedshadowapi.SQLNodeLookup{DB: db}
		handler.Users = unifiedshadowapi.SQLUserResolver{DB: db}
		handler.Nonces = unifiedshadowapi.RedisNonceStore{Client: cache}
		handler.Store = unifiedsession.Store{DB: db}
	}
	api := httptest.NewTLSServer(handler)
	defer api.Close()
	dir := t.TempDir()
	cfg := nodeagent.UnifiedConfig{NodeUUID: radiusNode, Endpoint: api.URL + nodeagent.UnifiedEndpointPath, CAFile: filepath.Join(dir, "ca.pem"), PrivateKeyFile: filepath.Join(dir, "key")}
	if err := os.WriteFile(cfg.CAFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: api.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.PrivateKeyFile, []byte(base64.StdEncoding.EncodeToString(key)), 0600); err != nil {
		t.Fatal(err)
	}
	openSpool := func() *nodeagent.UnifiedSpool {
		sp, err := nodeagent.NewUnifiedSpool(filepath.Join(dir, "queue"))
		if err != nil {
			t.Fatal(err)
		}
		return sp
	}
	sp := openSpool()
	// Restart from disk with reversed arrival order. Replay the entire batch
	// after all sessions have stopped to simulate lost acknowledgements.
	for pass := 1; pass <= 2; pass++ {
		for i := len(events) - 1; i >= 0; i-- {
			if err := sp.Enqueue(events[i]); err != nil {
				t.Fatal(err)
			}
		}
		sp = openSpool()
		if n, err := nodeagent.DrainUnified(ctx, cfg, sp); err != nil || n != len(events) {
			t.Fatalf("pass %d: acked=%d err=%v", pass, n, err)
		}
		if pending, err := sp.Pending(); err != nil || len(pending) != 0 {
			t.Fatalf("pending after pass %d: %d %v", pass, len(pending), err)
		}
	}
	conflict := events[2]
	conflict.OutputBytes++
	if err := sp.Enqueue(conflict); err != nil {
		t.Fatal(err)
	}
	n, err := nodeagent.DrainUnified(ctx, cfg, sp)
	var status *nodeagent.UnifiedHTTPStatusError
	if n != 0 || !errors.As(err, &status) || status.StatusCode != http.StatusConflict {
		t.Fatalf("conflict acked=%d err=%v", n, err)
	}
	pending, err := openSpool().Pending()
	if err != nil || len(pending) != 1 || pending[0] != conflict {
		t.Fatalf("conflict lost: %v %v", pending, err)
	}
	if db != nil {
		// A new key for an old Start must not reopen a stopped session.
		restart := events[0]
		restart.EventID = "423e4567-e89b-42d3-a456-426614174000"
		_, err := nodeagent.SendUnified(ctx, cfg, restart)
		var second *nodeagent.UnifiedHTTPStatusError
		if !errors.As(err, &second) || second.StatusCode != http.StatusConflict {
			t.Fatalf("new Start key on stopped session: %v", err)
		}
		checkUnifiedLedger(t, ctx, db, events)
		if count, err := cache.DBSize(ctx).Result(); err != nil || count != int64(2*len(events)+2) {
			t.Fatalf("nonce count=%d err=%v", count, err)
		}
		return
	}
	if len(memory.events) != len(events) {
		t.Fatalf("applied %d events", len(memory.events))
	}
	for _, e := range events {
		got := memory.seen[radiusNode+":"+nodeagent.StableEventDigest(radiusNode, e.EventID)]
		if got.SessionUUID != e.SessionUUID || got.ServerUUID != radiusServer || got.UserID != 42 || got.ExternalSessionID != e.ExternalSessionID || string(got.Protocol) != e.Protocol || string(got.Type) != e.Type || got.InputBytes != e.InputBytes || got.OutputBytes != e.OutputBytes || got.EventTime != e.EventTime {
			t.Fatalf("unexpected stored event: %+v", got)
		}
	}
}

func checkUnifiedLedger(t *testing.T, ctx context.Context, db *sql.DB, events []nodeagent.UnifiedEvent) {
	t.Helper()
	var total int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ovl_unified_event_ledger WHERE node_uuid=?", radiusNode).Scan(&total); err != nil || total != len(events) {
		t.Fatalf("ledger rows=%d err=%v", total, err)
	}
	for _, e := range events {
		var count int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_event_ledger WHERE node_uuid=? AND event_key=? AND session_uuid=? AND event_type=? AND event_time=? AND processing_status='applied'`,
			radiusNode, nodeagent.StableEventDigest(radiusNode, e.EventID), e.SessionUUID, e.Type, e.EventTime).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("ledger mismatch %s %s: %d %v", e.Protocol, e.Type, count, err)
		}
		if e.Type != "stop" {
			continue
		}
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_shadow_sessions s JOIN ovl_unified_capacity_reservations r USING(session_uuid,user_id)
   WHERE s.session_uuid=? AND s.server_uuid=? AND s.node_uuid=? AND s.protocol=? AND s.external_session_id=? AND s.user_id=42 AND s.username='shadow-user'
   AND s.state='stopped' AND s.stopped_at=? AND s.total_input_bytes=? AND s.total_output_bytes=? AND r.reservation_state='committed'`,
			e.SessionUUID, radiusServer, radiusNode, e.Protocol, e.ExternalSessionID, e.EventTime, e.InputBytes, e.OutputBytes).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("final session mismatch %+v: %d %v", e, count, err)
		}
	}
}
