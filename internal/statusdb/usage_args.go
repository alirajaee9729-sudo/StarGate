package statusdb

// UsageRecord contains values recovered from the legacy down_client SQL callsites.
// The legacy executable passes Unix-second timestamps to BIGINT columns.
const LegacyUsageType = "true"

type UsageRecord struct {
	ProfileName string
	Server      string
	CustomerID  string
	UsageType   string
	BR          int64
	BS          int64
	// Total is retained for compatibility with callers, but SQL arguments
	// derive the legacy total from BR+BS to prevent stale/inconsistent values.
	Total      int64
	DateUpdate int64
	StartedAt  int64
}

// UsageTotal mirrors the legacy byte-counter sum.
func UsageTotal(br, bs int64) int64 { return br + bs }

// InsertUsageArgs preserves the eight-argument order at the legacy INSERT.
func InsertUsageArgs(v UsageRecord) []any {
	return []any{v.ProfileName, v.Server, v.CustomerID, LegacyUsageType, v.BR, v.BS, UsageTotal(v.BR, v.BS), v.DateUpdate}
}

// UpdateUsageArgs preserves the six-argument order at the legacy UPDATE.
func UpdateUsageArgs(v UsageRecord) []any {
	return []any{v.BR, v.BS, UsageTotal(v.BR, v.BS), v.DateUpdate, v.ProfileName, v.Server, v.CustomerID, LegacyUsageType}
}

// StateDisconnectArgs preserves the state_connect INSERT argument order, including both connection timestamps.
func StateDisconnectArgs(profileName, customerID, server string, br, bs, dateDisconnect, startedAt int64) []any {
	return []any{profileName, customerID, server, br, bs, UsageTotal(br, bs), dateDisconnect, startedAt}
}

// StateDisconnectData reconstructs the fields written to the state_connect record.
func StateDisconnectData(profileName, customerID, server string, br, bs, dateDisconnect, startedAt int64) map[string]any {
	return map[string]any{
		"profile_name":    profileName,
		"cust_id":         customerID,
		"server":          server,
		"br":              br,
		"bs":              bs,
		"data_usage":      UsageTotal(br, bs),
		"date_disconnect": dateDisconnect,
		"started_at":      startedAt,
	}
}
