package epoch

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"
)

var ErrInvalidKernelDump = errors.New("invalid WireGuard kernel dump")

// KernelSnapshot is a canonical, secret-free projection of wg show dump.
// Private and preshared keys are validated but never retained in output.
type KernelSnapshot struct {
	InterfacePublicKey string       `json:"interface_public_key"`
	ListenPort         uint16       `json:"listen_port"`
	FirewallMark       uint32       `json:"firewall_mark"`
	Peers              []KernelPeer `json:"peers"`
}
type KernelPeer struct {
	PublicKey           string   `json:"public_key"`
	Endpoint            string   `json:"endpoint,omitempty"`
	AllowedIPs          []string `json:"allowed_ips"`
	LatestHandshakeUnix uint64   `json:"latest_handshake_unix"`
	RXBytes             uint64   `json:"rx_bytes"`
	TXBytes             uint64   `json:"tx_bytes"`
	PersistentKeepalive uint16   `json:"persistent_keepalive"`
}

func ParseKernelDump(dump string) (KernelSnapshot, error) {
	var snapshot KernelSnapshot
	lines := strings.Split(strings.TrimSuffix(dump, "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return snapshot, ErrInvalidKernelDump
	}
	iface := strings.Split(lines[0], "\t")
	if len(iface) != 4 || !validWGKey(iface[0]) || !validWGKey(iface[1]) {
		return snapshot, ErrInvalidKernelDump
	}
	port, err := parseBoundedUint(iface[2], 16)
	if err != nil {
		return snapshot, ErrInvalidKernelDump
	}
	mark, err := parseFirewallMark(iface[3])
	if err != nil {
		return snapshot, ErrInvalidKernelDump
	}
	snapshot.InterfacePublicKey = iface[1]
	snapshot.ListenPort = uint16(port)
	snapshot.FirewallMark = mark
	seen := make(map[string]struct{})
	for _, line := range lines[1:] {
		if line == "" {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		f := strings.Split(line, "\t")
		if len(f) != 8 || !validWGKey(f[0]) || !validOptionalWGKey(f[1]) {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		if _, ok := seen[f[0]]; ok {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		seen[f[0]] = struct{}{}
		endpoint, e := canonicalEndpoint(f[2])
		if e != nil {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		allowed, e := canonicalAllowedIPs(f[3])
		if e != nil {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		hs, e1 := strconv.ParseUint(f[4], 10, 64)
		rx, e2 := strconv.ParseUint(f[5], 10, 64)
		tx, e3 := strconv.ParseUint(f[6], 10, 64)
		keep, e4 := parseBoundedUint(f[7], 16)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		snapshot.Peers = append(snapshot.Peers, KernelPeer{PublicKey: f[0], Endpoint: endpoint, AllowedIPs: allowed, LatestHandshakeUnix: hs, RXBytes: rx, TXBytes: tx, PersistentKeepalive: uint16(keep)})
	}
	sort.Slice(snapshot.Peers, func(i, j int) bool { return snapshot.Peers[i].PublicKey < snapshot.Peers[j].PublicKey })
	return snapshot, nil
}

func (s KernelSnapshot) CanonicalBytes() ([]byte, error) {
	peers := append([]KernelPeer(nil), s.Peers...)
	sort.Slice(peers, func(i, j int) bool { return peers[i].PublicKey < peers[j].PublicKey })
	s.Peers = peers
	return json.Marshal(s)
}
func (s KernelSnapshot) SHA256() (string, error) {
	b, err := s.CanonicalBytes()
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func validWGKey(v string) bool {
	d, e := base64.StdEncoding.DecodeString(v)
	if e != nil || len(d) != 32 || base64.StdEncoding.EncodeToString(d) != v {
		return false
	}
	for _, b := range d {
		if b != 0 {
			return true
		}
	}
	return false
}
func validOptionalWGKey(v string) bool { return v == "(none)" || validWGKey(v) }
func parseBoundedUint(v string, bits int) (uint64, error) {
	if v == "" || strings.TrimSpace(v) != v {
		return 0, fmt.Errorf("invalid number")
	}
	return strconv.ParseUint(v, 10, bits)
}
func parseFirewallMark(v string) (uint32, error) {
	if v == "off" {
		return 0, nil
	}
	n, e := strconv.ParseUint(v, 0, 32)
	return uint32(n), e
}
func canonicalEndpoint(v string) (string, error) {
	if v == "(none)" {
		return "", nil
	}
	a, e := netip.ParseAddrPort(v)
	if e != nil || a.Port() == 0 {
		return "", ErrInvalidKernelDump
	}
	return a.String(), nil
}
func canonicalAllowedIPs(v string) ([]string, error) {
	if v == "" || v == "(none)" {
		return []string{}, nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		p, e := netip.ParsePrefix(part)
		if e != nil {
			return nil, ErrInvalidKernelDump
		}
		c := p.Masked().String()
		if _, ok := seen[c]; ok {
			return nil, ErrInvalidKernelDump
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	sort.Strings(out)
	return out, nil
}
