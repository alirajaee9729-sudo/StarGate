package accounting

import "time"

type Account struct {
	UserID          int64
	Blocked         bool
	Trashed         bool
	ExpiresAt       int64
	SessionsEnabled bool
	QuotaGB         uint64
	BaseLimitMB     uint64
	TotalUsageBytes uint64
	ActiveSessions  uint64
	MaxSessions     uint64
}
type Denial string

const (
	Allowed             Denial = ""
	UnknownAccount      Denial = "unknown_account"
	AccountBlocked      Denial = "blocked"
	AccountTrashed      Denial = "trashed"
	AccountExpired      Denial = "expired"
	SessionsDisabled    Denial = "sessions_disabled"
	QuotaExceeded       Denial = "quota_exceeded"
	SessionLimitReached Denial = "session_limit_reached"
)

func Decide(a Account, now time.Time, openingNewSession bool) Denial {
	if a.UserID < 1 {
		return UnknownAccount
	}
	if a.Blocked {
		return AccountBlocked
	}
	if a.Trashed {
		return AccountTrashed
	}
	if a.ExpiresAt <= now.Unix() {
		return AccountExpired
	}
	if !a.SessionsEnabled {
		return SessionsDisabled
	}
	baseBytes := a.BaseLimitMB * 1_000_000
	quotaBytes := a.QuotaGB * 1_000_000_000
	if a.QuotaGB > 0 && a.TotalUsageBytes > baseBytes && a.TotalUsageBytes-baseBytes >= quotaBytes {
		return QuotaExceeded
	}
	if openingNewSession && a.MaxSessions > 0 && a.ActiveSessions >= a.MaxSessions {
		return SessionLimitReached
	}
	return Allowed
}
