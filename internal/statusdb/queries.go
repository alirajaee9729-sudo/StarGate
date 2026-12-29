// Package statusdb contains SQL statements recovered verbatim from status_api.
package statusdb

const (
	CountUsageByProfileAndServer = "SELECT COUNT(*) FROM data_usage WHERE profile_name = ? AND server = ? AND cust_id = ? AND type = ?"

	UpdateUsage = "UPDATE data_usage SET br = ?, bs = ?, total = total + ?, date_update = ? WHERE profile_name = ? AND server = ? AND cust_id = ? AND type = ?"

	InsertUsage = "INSERT INTO data_usage (profile_name, server, cust_id, type, br, bs, total, date_update) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"

	InsertStateConnect = "INSERT INTO state_connect (profile_name, cust_id, server, br, bs, data_usage, date_disconnect, started_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
)
