// Package appconfig loads explicit runtime settings for rebuilt OLV services.
// It intentionally has no embedded production credentials or implicit DSNs.
package appconfig

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

var ErrMissing = errors.New("required application setting is missing")

type Config struct {
	ListenAddr    string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	MySQLDSN      string
	AllowlistPath string
}

// Load reads a service-specific environment. No values are logged or included
// in returned errors, because the DSN and Redis password may be sensitive.
func Load(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Config{
		ListenAddr:    strings.TrimSpace(getenv("OVL_LISTEN_ADDR")),
		RedisAddr:     strings.TrimSpace(getenv("OVL_REDIS_ADDR")),
		RedisPassword: getenv("OVL_REDIS_PASSWORD"),
		MySQLDSN:      strings.TrimSpace(getenv("OVL_MYSQL_DSN")),
		AllowlistPath: strings.TrimSpace(getenv("OVL_ALLOWLIST_PATH")),
	}
	if c.ListenAddr == "" || c.RedisAddr == "" || c.AllowlistPath == "" {
		return Config{}, ErrMissing
	}
	if err := validateHostPort(c.ListenAddr); err != nil {
		return Config{}, fmt.Errorf("invalid listen address")
	}
	if err := validateHostPort(c.RedisAddr); err != nil {
		return Config{}, fmt.Errorf("invalid Redis address")
	}
	if raw := strings.TrimSpace(getenv("OVL_REDIS_DB")); raw != "" {
		db, err := strconv.Atoi(raw)
		if err != nil || db < 0 {
			return Config{}, fmt.Errorf("invalid Redis database number")
		}
		c.RedisDB = db
	}
	return c, nil
}

// RequireMySQL is used only by services that persist status data.
func (c Config) RequireMySQL() error {
	if c.MySQLDSN == "" {
		return ErrMissing
	}
	return nil
}

// validateHostPort rejects missing, non-numeric and out-of-range ports.
func validateHostPort(value string) error {
	host, portText, err := net.SplitHostPort(value)
	if err != nil || strings.TrimSpace(host) == "" {
		return errors.New("invalid host:port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("invalid port")
	}
	return nil
}
