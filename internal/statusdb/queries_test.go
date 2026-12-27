package statusdb

import (
	"strings"
	"testing"
)

func TestRecoveredQueries(t *testing.T) {
	cases := []struct {
		name     string
		query    string
		wantArgs int
	}{
		{"count", CountUsageByProfileAndServer, 2},
		{"update", UpdateUsage, 6},
		{"insert_usage", InsertUsage, 8},
		{"insert_state_connect", InsertStateConnect, 8},
	}
	for _, tc := range cases {
		if got := strings.Count(tc.query, "?"); got != tc.wantArgs {
			t.Errorf("%s has %d placeholders, want %d", tc.name, got, tc.wantArgs)
		}
	}
}
