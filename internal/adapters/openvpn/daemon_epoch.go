package openvpn

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var ErrInvalidOpenVPNDaemonEpoch = errors.New("invalid OpenVPN daemon epoch source")

// ReadOpenVPNDaemonEpoch derives the stable daemon epoch required by
// StatusClientIdentity from Linux boot_id and /proc/<pid>/stat starttime.
// procRoot is normally /proc and is injectable for deterministic tests.
// The target process must have comm "openvpn"; PID reuse or a process restart
// therefore yields a different epoch or a fail-closed error.
func ReadOpenVPNDaemonEpoch(procRoot string, pid int) (string, error) {
	if strings.TrimSpace(procRoot) == "" || pid <= 0 {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}

	bootIDBytes, err := os.ReadFile(filepath.Join(procRoot, "sys/kernel/random/boot_id"))
	if err != nil {
		return "", fmt.Errorf("%w: boot id unavailable", ErrInvalidOpenVPNDaemonEpoch)
	}
	bootID := strings.TrimSpace(string(bootIDBytes))
	if len(bootID) != 36 || strings.ToLower(bootID) != bootID {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}
	if _, err := parseNodeUUID(bootID); err != nil {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}

	processDir := filepath.Join(procRoot, strconv.Itoa(pid))
	commBytes, err := os.ReadFile(filepath.Join(processDir, "comm"))
	if err != nil || strings.TrimSpace(string(commBytes)) != "openvpn" {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}

	statBytes, err := os.ReadFile(filepath.Join(processDir, "stat"))
	if err != nil {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}
	stat := strings.TrimSpace(string(statBytes))
	prefix := strconv.Itoa(pid) + " ("
	if !strings.HasPrefix(stat, prefix) {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}
	closeParen := strings.LastIndexByte(stat, ')')
	if closeParen <= len(prefix) || stat[len(prefix):closeParen] != "openvpn" {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}

	// Fields after ')' start at proc stat field 3 (state); starttime is
	// field 22, hence index 19 in this suffix.
	fields := strings.Fields(stat[closeParen+1:])
	if len(fields) <= 19 {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}
	startTicks, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil || startTicks == 0 || strconv.FormatUint(startTicks, 10) != fields[19] {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}

	epoch := fmt.Sprintf("%s:%d", bootID, startTicks)
	if !validOpenVPNDaemonEpoch(epoch) {
		return "", ErrInvalidOpenVPNDaemonEpoch
	}
	return epoch, nil
}
