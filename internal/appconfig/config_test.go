package appconfig

import (
	"errors"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(k string) string { return values[k] }
}

func TestLoadValidSettings(t *testing.T) {
	c, err := Load(env(map[string]string{
		"OVL_LISTEN_ADDR": "127.0.0.1:8080", "OVL_REDIS_ADDR": "127.0.0.1:6379",
		"OVL_ALLOWLIST_PATH": "/etc/ovs/api-allowlist-runtime.json", "OVL_REDIS_DB": "2",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != "127.0.0.1:8080" || c.RedisAddr != "127.0.0.1:6379" || c.RedisDB != 2 {
		t.Fatalf("unexpected non-secret config: %+v", c)
	}
}

func TestLoadRejectsMissingAndInvalidValues(t *testing.T) {
	if _, err := Load(env(map[string]string{})); !errors.Is(err, ErrMissing) {
		t.Fatalf("missing: %v", err)
	}
	base := map[string]string{"OVL_LISTEN_ADDR": "127.0.0.1:8080", "OVL_REDIS_ADDR": "127.0.0.1:6379", "OVL_ALLOWLIST_PATH": "/tmp/a"}
	for key, value := range map[string]string{"OVL_LISTEN_ADDR": "bad", "OVL_REDIS_ADDR": "bad", "OVL_REDIS_DB": "-1"} {
		copy := map[string]string{}
		for k, v := range base {
			copy[k] = v
		}
		copy[key] = value
		if _, err := Load(env(copy)); err == nil {
			t.Errorf("accepted %s=%q", key, value)
		}
	}
}

func TestRequireMySQL(t *testing.T) {
	if (Config{}).RequireMySQL() == nil {
		t.Fatal("expected missing DSN error")
	}
	if (Config{MySQLDSN: "configured"}).RequireMySQL() != nil {
		t.Fatal("unexpected error")
	}
}

func TestLoadRejectsTrailingRedisDBAndInvalidPorts(t *testing.T) {
	cases := []struct{ key, value string }{
		{"OVL_REDIS_DB", "2oops"},
		{"OVL_LISTEN_ADDR", "127.0.0.1:70000"},
		{"OVL_REDIS_ADDR", "127.0.0.1:abc"},
		{"OVL_REDIS_ADDR", "127.0.0.1:0"},
	}
	for _, tc := range cases {
		base := map[string]string{"OVL_LISTEN_ADDR": "127.0.0.1:8080", "OVL_REDIS_ADDR": "127.0.0.1:6379", "OVL_ALLOWLIST_PATH": "/tmp/a"}
		base[tc.key] = tc.value
		if _, err := Load(env(base)); err == nil {
			t.Errorf("accepted %s=%q", tc.key, tc.value)
		}
	}
}
