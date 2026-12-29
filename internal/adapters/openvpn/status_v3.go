package openvpn

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var ErrInvalidOpenVPNStatusV3 = errors.New("invalid OpenVPN status v3 snapshot")

type StatusClient struct {
	CommonName       string
	RealAddress      string
	VirtualAddress   string
	VirtualIPv6      string
	BytesReceived    uint64
	BytesSent        uint64
	ConnectedSince   string
	ConnectedSinceAt int64
	Username         string
	ClientID         uint64
	PeerID           uint64
	HasClientID      bool
	HasPeerID        bool
	Cipher           string
}

type StatusSnapshot struct {
	ServerTime int64
	Clients    []StatusClient
}

// ParseStatusV3 parses only OpenVPN's tab-delimited status format 3. It uses
// the HEADER row to locate fields, so additional future columns are harmless.
// Status formats 1/2 are intentionally rejected: format 1 lacks client IDs,
// and format 2 is comma-delimited with ambiguous names containing commas.
func ParseStatusV3(r io.Reader) (StatusSnapshot, error) {
	s := StatusSnapshot{Clients: make([]StatusClient, 0)}
	var clientColumns map[string]int
	seenClientPeer := make(map[string]struct{})
	foundEnd := false
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		switch fields[0] {
		case "TIME":
			if len(fields) >= 3 {
				v, err := strconv.ParseInt(fields[len(fields)-1], 10, 64)
				if err == nil && v > 0 {
					s.ServerTime = v
				}
			}
		case "HEADER":
			if len(fields) >= 3 && fields[1] == "CLIENT_LIST" {
				clientColumns = make(map[string]int, len(fields)-2)
				for i, name := range fields[2:] {
					if name == "" {
						return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
					}
					if _, exists := clientColumns[name]; exists {
						return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
					}
					clientColumns[name] = i
				}
			}
		case "CLIENT_LIST":
			if clientColumns == nil {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			var err error
			value := func(name string) (string, bool) {
				i, ok := clientColumns[name]
				if !ok || i+1 >= len(fields) {
					return "", false
				}
				return fields[i+1], true
			}
			var c StatusClient
			var ok bool
			if c.CommonName, ok = value("Common Name"); !ok || c.CommonName == "" {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.RealAddress, ok = value("Real Address"); !ok {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.VirtualAddress, ok = value("Virtual Address"); !ok {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			c.VirtualIPv6, _ = value("Virtual IPv6 Address")
			if c.Username, ok = value("Username"); !ok || c.Username == "" {
				c.Username = c.CommonName
			}
			if c.ConnectedSince, ok = value("Connected Since"); !ok {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.Cipher, ok = value("Data Channel Cipher"); !ok {
				c.Cipher = ""
			}
			parseUint := func(name string) (uint64, error) {
				v, exists := value(name)
				if !exists || v == "" {
					return 0, ErrInvalidOpenVPNStatusV3
				}
				return strconv.ParseUint(v, 10, 64)
			}
			if c.BytesReceived, err = parseUint("Bytes Received"); err != nil {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.BytesSent, err = parseUint("Bytes Sent"); err != nil {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			connectedSinceUnix, exists := value("Connected Since (time_t)")
			if !exists {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.ConnectedSinceAt, err = strconv.ParseInt(connectedSinceUnix, 10, 64); err != nil || c.ConnectedSinceAt < 1 {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			if c.ClientID, err = parseUint("Client ID"); err != nil {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			c.HasClientID = true
			if c.PeerID, err = parseUint("Peer ID"); err != nil {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			c.HasPeerID = true
			clientPeerKey := fmt.Sprintf("%d:%d", c.ClientID, c.PeerID)
			if _, exists := seenClientPeer[clientPeerKey]; exists {
				return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
			}
			seenClientPeer[clientPeerKey] = struct{}{}
			s.Clients = append(s.Clients, c)
		case "END":
			foundEnd = true
		}
	}
	if err := scanner.Err(); err != nil {
		return StatusSnapshot{}, err
	}
	if !foundEnd || s.ServerTime < 1 || clientColumns == nil {
		return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
	}
	for _, required := range []string{"Common Name", "Real Address", "Virtual Address", "Bytes Received", "Bytes Sent", "Connected Since", "Connected Since (time_t)", "Username", "Client ID", "Peer ID"} {
		if _, ok := clientColumns[required]; !ok {
			return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
		}
	}
	return s, nil
}

// StatusClientIdentity combines the immutable node UUID with the OS boot ID,
// OpenVPN process start ticks, Client ID, Peer ID and connection start epoch.
// This distinguishes duplicate-CN clients and separates daemon restarts.
// daemonEpoch must be formed by the producer as "<boot-id>:<proc-start-ticks>".
// The returned identity intentionally has no EventID; callers create one for
// each snapshot with StatusClientEventID and then ToUnifiedIdentity.
func StatusClientIdentity(nodeUUID, daemonEpoch string, c StatusClient) (UnifiedIdentity, error) {
	if !validOpenVPNDaemonEpoch(daemonEpoch) || !c.HasClientID || !c.HasPeerID || c.ConnectedSinceAt < 1 {
		return UnifiedIdentity{}, ErrInvalidUnifiedOpenVPNIdentity
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d", daemonEpoch, c.ClientID, c.PeerID, c.ConnectedSinceAt)))
	sessionID := "openvpn:" + hex.EncodeToString(h[:])
	namespace, err := parseNodeUUID(nodeUUID)
	if err != nil {
		return UnifiedIdentity{}, ErrInvalidUnifiedOpenVPNIdentity
	}
	return UnifiedIdentity{
		SessionUUID:       uuidV5(namespace, "ovl-openvpn-session\x00"+sessionID),
		ExternalSessionID: sessionID,
	}, nil
}

// StatusClientEventID is stable across repeated reads of the same cumulative
// counters. A new counter snapshot or lifecycle type produces a new event ID.
func StatusClientEventID(sessionID, eventType string, rx, tx uint64) (string, error) {
	if strings.TrimSpace(sessionID) == "" || len(sessionID) > 128 ||
		(eventType != "start" && eventType != "interim" && eventType != "stop") {
		return "", ErrInvalidUnifiedOpenVPNIdentity
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%d", sessionID, eventType, rx, tx)))
	return hex.EncodeToString(h[:]), nil
}

// validOpenVPNDaemonEpoch requires the exact producer contract:
// lowercase Linux boot_id UUID plus positive /proc/<pid>/stat start-time ticks.
// This prevents a caller from substituting a mutable label or wall-clock time.
func validOpenVPNDaemonEpoch(value string) bool {
	if len(value) < 38 || len(value) > 64 || strings.TrimSpace(value) != value {
		return false
	}
	parts := strings.Split(value, ":")
	if len(parts) != 2 || len(parts[0]) != 36 || strings.ToLower(parts[0]) != parts[0] {
		return false
	}
	if _, err := parseNodeUUID(parts[0]); err != nil {
		return false
	}
	ticks, err := strconv.ParseUint(parts[1], 10, 64)
	return err == nil && ticks > 0 && strconv.FormatUint(ticks, 10) == parts[1]
}

// StatusClientObservationEventID includes the source snapshot time so each
// distinct observation can renew the shadow lease, while a retry of the same
// snapshot remains idempotent. Event time is the OpenVPN TIME row, never local
// producer wall-clock time.
func StatusClientObservationEventID(sessionID, eventType string, snapshotTime, rx, tx uint64) (string, error) {
	if strings.TrimSpace(sessionID) == "" || len(sessionID) > 128 || snapshotTime < 1 ||
		(eventType != "interim") {
		return "", ErrInvalidUnifiedOpenVPNIdentity
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%d|%d", sessionID, eventType, snapshotTime, rx, tx)))
	return hex.EncodeToString(h[:]), nil
}
