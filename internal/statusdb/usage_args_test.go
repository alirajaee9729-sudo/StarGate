package statusdb

import (
	"reflect"
	"testing"
)

func TestStateDisconnectArgsIncludesStartAndEndTimes(t *testing.T) {
	got := StateDisconnectArgs("profile-a", "customer-b", "server-c", 12, 34, 567, 123)
	want := []any{"profile-a", "customer-b", "server-c", int64(12), int64(34), int64(46), int64(567), int64(123)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state_connect args mismatch: got %#v want %#v", got, want)
	}
}

func TestInsertUsageArgsUsesLegacyTypeAndTotal(t *testing.T) {
	got := InsertUsageArgs(UsageRecord{ProfileName: "profile-a", Server: "server-c", CustomerID: "customer-b", BR: 12, BS: 34, DateUpdate: 456})
	want := []any{"profile-a", "server-c", "customer-b", "true", int64(12), int64(34), int64(46), int64(456)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("data_usage insert args mismatch: got %#v want %#v", got, want)
	}
}

func TestStateDisconnectDataReconstructsLegacyMapKeysAndValues(t *testing.T) {
	got := StateDisconnectData("profile-a", "customer-b", "server-c", 12, 34, 567, 123)
	want := map[string]any{
		"profile_name": "profile-a", "cust_id": "customer-b", "server": "server-c",
		"br": int64(12), "bs": int64(34), "data_usage": int64(46), "date_disconnect": int64(567), "started_at": int64(123),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state_disconnect map mismatch: got %#v want %#v", got, want)
	}
}
