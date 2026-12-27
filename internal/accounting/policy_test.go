package accounting

import (
	"testing"
	"time"
)

func baseAccount() Account {
	return Account{UserID: 1, ExpiresAt: 2000000000, SessionsEnabled: true, QuotaGB: 1, BaseLimitMB: 1000, TotalUsageBytes: 1500000000}
}
func TestDecideCommonPolicy(t *testing.T) {
	now := time.Unix(1800000000, 0)
	cases := []struct {
		name   string
		mutate func(*Account)
		want   Denial
	}{
		{"allowed", func(a *Account) {}, Allowed},
		{"blocked", func(a *Account) { a.Blocked = true }, AccountBlocked},
		{"trashed", func(a *Account) { a.Trashed = true }, AccountTrashed},
		{"expired", func(a *Account) { a.ExpiresAt = now.Unix() }, AccountExpired},
		{"disabled", func(a *Account) { a.SessionsEnabled = false }, SessionsDisabled},
		{"quota", func(a *Account) { a.TotalUsageBytes = 2000000000 }, QuotaExceeded},
		{"session cap", func(a *Account) { a.MaxSessions = 2; a.ActiveSessions = 2 }, SessionLimitReached},
	}
	for _, tc := range cases {
		a := baseAccount()
		tc.mutate(&a)
		if got := Decide(a, now, true); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}
func TestExistingSessionDoesNotConsumeNewSlot(t *testing.T) {
	a := baseAccount()
	a.MaxSessions = 1
	a.ActiveSessions = 1
	if got := Decide(a, time.Unix(1800000000, 0), false); got != Allowed {
		t.Fatalf("existing session should not be denied by new-session cap: %q", got)
	}
}
