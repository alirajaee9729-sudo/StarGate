package allowlist

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

const maxConfigBytes = 1 << 20

type fileConfig struct {
	AllowedIPs []string `json:"allowed_ips"`
}

type Snapshot struct {
	IPs       map[string]struct{}
	LoadedAt  time.Time
	SourceMod time.Time
}

type Store struct {
	path string
	mu   sync.RWMutex
	cur  Snapshot
}

func New(path string) (*Store, error) {
	s := &Store{path: path}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}

// readConfig parses and validates the entire document before any live state is changed.
// An empty list is valid and deliberately means deny all.
func readConfig(raw []byte) (map[string]struct{}, error) {
	if len(raw) == 0 || len(raw) > maxConfigBytes {
		return nil, errors.New("allowlist config has an invalid size")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var cfg fileConfig
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode allowlist config: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("allowlist config must contain exactly one JSON object")
	}
	next := make(map[string]struct{}, len(cfg.AllowedIPs))
	for _, value := range cfg.AllowedIPs {
		ip := net.ParseIP(value)
		if ip == nil || ip.To4() == nil || ip.String() != value {
			return nil, errors.New("allowlist contains an invalid or non-canonical IPv4 address")
		}
		if _, exists := next[value]; exists {
			return nil, errors.New("allowlist contains a duplicate IPv4 address")
		}
		next[value] = struct{}{}
	}
	return next, nil
}

// Reload replaces the complete snapshot only after the new file is fully validated.
func (s *Store) Reload() error {
	st, err := os.Stat(s.path)
	if err != nil {
		return err
	}
	if st.Size() <= 0 || st.Size() > maxConfigBytes {
		return errors.New("allowlist config has an invalid size")
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	next, err := readConfig(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cur = Snapshot{IPs: next, LoadedAt: time.Now(), SourceMod: st.ModTime()}
	s.mu.Unlock()
	return nil
}

func (s *Store) Allowed(ip string) bool {
	s.mu.RLock()
	_, ok := s.cur.IPs[ip]
	s.mu.RUnlock()
	return ok
}

func (s *Store) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || net.ParseIP(host) == nil || !s.Allowed(host) {
			http.Error(w, "Access Denied!", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
