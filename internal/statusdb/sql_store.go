package statusdb

import (
	"context"
	"database/sql"
	"errors"
)

// SQLStore wraps the recovered usage/disconnect statements. It deliberately
// does not open or mutate a production database by itself.
type SQLStore struct{ DB *sql.DB }

func (s SQLStore) PersistDisconnect(ctx context.Context, v UsageRecord, disconnectAt int64, customerID string) error {
	if s.DB == nil {
		return errors.New("sql database is nil")
	}
	var count int64
	if err := s.DB.QueryRowContext(ctx, CountUsageByProfileAndServer, v.ProfileName, v.Server, customerID, LegacyUsageType).Scan(&count); err != nil {
		return err
	}
	var err error
	if count == 0 {
		_, err = s.DB.ExecContext(ctx, InsertUsage, InsertUsageArgs(v)...)
	} else {
		_, err = s.DB.ExecContext(ctx, UpdateUsage, UpdateUsageArgs(v)...)
	}
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, InsertStateConnect, StateDisconnectArgs(v.ProfileName, customerID, v.Server, v.BR, v.BS, disconnectAt, v.StartedAt)...)
	return err
}
