package statusdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sync"
	"testing"
)

type recordedCall struct {
	query string
	args  []driver.NamedValue
}
type fakeSQLState struct {
	mu     sync.Mutex
	count  int64
	calls  []recordedCall
	failAt int
}
type fakeSQLDriver struct{ state *fakeSQLState }
type fakeSQLConn struct{ state *fakeSQLState }
type fakeSQLRows struct {
	values []driver.Value
	sent   bool
}

func (d fakeSQLDriver) Open(string) (driver.Conn, error) { return fakeSQLConn{d.state}, nil }
func (c fakeSQLConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported")
}
func (c fakeSQLConn) Close() error              { return nil }
func (c fakeSQLConn) Begin() (driver.Tx, error) { return nil, errors.New("transactions not supported") }
func (c fakeSQLConn) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.calls = append(c.state.calls, recordedCall{q, append([]driver.NamedValue(nil), args...)})
	if c.state.failAt == len(c.state.calls) {
		return nil, errors.New("injected query failure")
	}
	return &fakeSQLRows{values: []driver.Value{c.state.count}}, nil
}
func (c fakeSQLConn) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.calls = append(c.state.calls, recordedCall{q, append([]driver.NamedValue(nil), args...)})
	if c.state.failAt == len(c.state.calls) {
		return nil, errors.New("injected exec failure")
	}
	return driver.RowsAffected(1), nil
}
func (r *fakeSQLRows) Columns() []string { return []string{"count"} }
func (r *fakeSQLRows) Close() error      { return nil }
func (r *fakeSQLRows) Next(dst []driver.Value) error {
	if r.sent {
		return io.EOF
	}
	r.sent = true
	copy(dst, r.values)
	return nil
}

var fakeDriverSequence int
var fakeDriverMu sync.Mutex

func openFakeDB(t *testing.T, state *fakeSQLState) *sql.DB {
	t.Helper()
	fakeDriverMu.Lock()
	fakeDriverSequence++
	driverName := fmt.Sprintf("ovl-statusdb-test-%d", fakeDriverSequence)
	fakeDriverMu.Unlock()
	sql.Register(driverName, fakeSQLDriver{state: state})
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPersistDisconnectInsertAndUpdateOrder(t *testing.T) {
	for _, tc := range []struct {
		name               string
		count              int64
		expectedUsageQuery string
	}{
		{"insert", 0, InsertUsage}, {"update", 3, UpdateUsage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &fakeSQLState{count: tc.count}
			store := SQLStore{DB: openFakeDB(t, state)}
			usage := UsageRecord{ProfileName: "profile-x", Server: "srv-y", CustomerID: "cust-z", UsageType: LegacyUsageType, BR: 11, BS: 22, Total: 999, DateUpdate: 1700000000, StartedAt: 1699999900}
			if err := store.PersistDisconnect(context.Background(), usage, 1700000001, "cust-z"); err != nil {
				t.Fatal(err)
			}
			state.mu.Lock()
			calls := append([]recordedCall(nil), state.calls...)
			state.mu.Unlock()
			if len(calls) != 3 {
				t.Fatalf("got %d SQL calls, want 3", len(calls))
			}
			if calls[0].query != CountUsageByProfileAndServer {
				t.Fatalf("first query = %q", calls[0].query)
			}
			if calls[1].query != tc.expectedUsageQuery {
				t.Fatalf("usage query = %q, want %q", calls[1].query, tc.expectedUsageQuery)
			}
			if calls[2].query != InsertStateConnect {
				t.Fatalf("third query = %q", calls[2].query)
			}
			wantCount := []driver.NamedValue{{Ordinal: 1, Value: "profile-x"}, {Ordinal: 2, Value: "srv-y"}, {Ordinal: 3, Value: "cust-z"}, {Ordinal: 4, Value: LegacyUsageType}}
			if !reflect.DeepEqual(calls[0].args, wantCount) {
				t.Fatalf("count args = %#v", calls[0].args)
			}
			wantState := []driver.NamedValue{{Ordinal: 1, Value: "profile-x"}, {Ordinal: 2, Value: "cust-z"}, {Ordinal: 3, Value: "srv-y"}, {Ordinal: 4, Value: int64(11)}, {Ordinal: 5, Value: int64(22)}, {Ordinal: 6, Value: int64(33)}, {Ordinal: 7, Value: int64(1700000001)}, {Ordinal: 8, Value: int64(1699999900)}}
			if !reflect.DeepEqual(calls[2].args, wantState) {
				t.Fatalf("state args = %#v", calls[2].args)
			}
			if tc.count == 0 && len(calls[1].args) != 8 {
				t.Fatalf("insert args count = %d", len(calls[1].args))
			}
			if tc.count > 0 {
				wantUpdate := []driver.NamedValue{{Ordinal: 1, Value: int64(11)}, {Ordinal: 2, Value: int64(22)}, {Ordinal: 3, Value: int64(33)}, {Ordinal: 4, Value: int64(1700000000)}, {Ordinal: 5, Value: "profile-x"}, {Ordinal: 6, Value: "srv-y"}, {Ordinal: 7, Value: "cust-z"}, {Ordinal: 8, Value: LegacyUsageType}}
				if !reflect.DeepEqual(calls[1].args, wantUpdate) {
					t.Fatalf("update args = %#v, want %#v", calls[1].args, wantUpdate)
				}
			}
		})
	}
}

func TestPersistDisconnectStopsAfterUsageFailure(t *testing.T) {
	state := &fakeSQLState{count: 0, failAt: 2}
	store := SQLStore{DB: openFakeDB(t, state)}
	err := store.PersistDisconnect(context.Background(), UsageRecord{ProfileName: "p", Server: "s", CustomerID: "c", UsageType: LegacyUsageType}, 1, "c")
	if err == nil {
		t.Fatal("expected injected failure")
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if len(state.calls) != 2 {
		t.Fatalf("got %d calls; state insert must not run after usage failure", len(state.calls))
	}
}

func TestPersistDisconnectStopsAfterCountFailure(t *testing.T) {
	state := &fakeSQLState{count: 0, failAt: 1}
	store := SQLStore{DB: openFakeDB(t, state)}
	err := store.PersistDisconnect(context.Background(), UsageRecord{ProfileName: "p", Server: "s", CustomerID: "c", BR: 2, BS: 3}, 10, "c")
	if err == nil {
		t.Fatal("expected injected count-query failure")
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if len(state.calls) != 1 || state.calls[0].query != CountUsageByProfileAndServer {
		t.Fatalf("unexpected SQL calls after count failure: %#v", state.calls)
	}
}

func TestPersistDisconnectPropagatesStateInsertFailure(t *testing.T) {
	state := &fakeSQLState{count: 1, failAt: 3}
	store := SQLStore{DB: openFakeDB(t, state)}
	err := store.PersistDisconnect(context.Background(), UsageRecord{ProfileName: "p", Server: "s", CustomerID: "c", BR: 2, BS: 3, DateUpdate: 9}, 10, "c")
	if err == nil {
		t.Fatal("expected injected state_connect failure")
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if len(state.calls) != 3 || state.calls[2].query != InsertStateConnect {
		t.Fatalf("unexpected SQL calls after state insert failure: %#v", state.calls)
	}
}
