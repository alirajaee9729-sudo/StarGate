package epoch

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
)

// OpenExistingOutbox never bootstraps a database, changes permissions,
// or migrates schema. Caller holds the directory writer lock.
func OpenExistingOutbox(path, node, server string) (*Journal, error) {
	info, err := os.Lstat(path)
	if err != nil || !filepath.IsAbs(path) || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || !uuidRE.MatchString(node) || !uuidRE.MatchString(server) {
		return nil, ErrInvalidJournal
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_synchronous=FULL&_foreign_keys=on&_busy_timeout=5000"}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	var n, s, mode string
	if db.QueryRow("SELECT node_uuid,server_uuid FROM node_state WHERE id=1").Scan(&n, &s) != nil || n != node || s != server || db.QueryRow("PRAGMA journal_mode").Scan(&mode) != nil || mode != "wal" {
		db.Close()
		return nil, ErrInvalidJournal
	}
	return &Journal{db: db, path: path}, nil
}
