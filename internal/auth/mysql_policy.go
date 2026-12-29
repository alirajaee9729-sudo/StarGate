package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type MySQLPolicy struct{ DB *sql.DB }

func (p MySQLPolicy) Allows(ctx context.Context, username string) (bool, error) {
	if p.DB == nil || strings.TrimSpace(username) == "" {
		return false, errors.New("account policy database unavailable")
	}
	var id, quota, base, dateEnd, onSession int64
	var totalUsage float64
	var blocked, trash string
	err := p.DB.QueryRowContext(ctx, `
		SELECT id, `+"`limit`"+`, base_limit, date_end, blocked, trash, onsession,
		       COALESCE((SELECT SUM(total) FROM data_usage
		                 WHERE cust_id=users.id AND LOWER(type) IN ('main','swap','openvpn','ovpn')),0)
		       + COALESCE((SELECT SUM(total_input_bytes + total_output_bytes) / 1000000.0
		                   FROM ovl_vpn_sessions
		                   WHERE user_id=users.id AND protocol IN ('ocserv','ikev2','l2tp','wireguard')),0)
		FROM users WHERE profile_name=? LIMIT 1`, username).
		Scan(&id, &quota, &base, &dateEnd, &blocked, &trash, &onSession, &totalUsage)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if id < 1 || blocked != "no" || trash != "no" || dateEnd <= time.Now().Unix() || onSession < 1 {
		return false, nil
	}
	if quota > 0 && max64(0, int64(totalUsage)-base) >= quota*1000 {
		return false, nil
	}
	return true, nil
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
