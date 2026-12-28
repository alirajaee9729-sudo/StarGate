package openvpn

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func writeProcFixture(t *testing.T, root string, pid int, bootID, comm string, startTicks string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "sys/kernel/random"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sys/kernel/random/boot_id"), []byte(bootID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	processDir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(processDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(processDir, "comm"), []byte(comm+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fields := make([]string, 20)
	fields[0] = "S" // proc stat field 3: state
	for i := 1; i < len(fields); i++ {
		fields[i] = "0"
	}
	fields[19] = startTicks // proc stat field 22: starttime
	stat := strconv.Itoa(pid) + " (openvpn) " + strings.Join(fields, " ") + "\n"
	if err := os.WriteFile(filepath.Join(processDir, "stat"), []byte(stat), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReadOpenVPNDaemonEpoch(t *testing.T) {
	root := t.TempDir()
	writeProcFixture(t, root, 1234, "123e4567-e89b-42d3-a456-426614174001", "openvpn", "10001")

	epoch, err := ReadOpenVPNDaemonEpoch(root, 1234)
	if err != nil {
		t.Fatal(err)
	}
	if epoch != "123e4567-e89b-42d3-a456-426614174001:10001" {
		t.Fatalf("unexpected daemon epoch: %q", epoch)
	}
}

func TestReadOpenVPNDaemonEpochRejectsInvalidSources(t *testing.T) {
	for _, tc := range []struct {
		name      string
		bootID    string
		comm      string
		startTick string
	}{
		{"uppercase-boot-id", "123E4567-E89B-42D3-A456-426614174001", "openvpn", "10001"},
		{"invalid-boot-id", "not-a-uuid", "openvpn", "10001"},
		{"wrong-process", "123e4567-e89b-42d3-a456-426614174001", "sshd", "10001"},
		{"zero-start-ticks", "123e4567-e89b-42d3-a456-426614174001", "openvpn", "0"},
		{"noncanonical-start-ticks", "123e4567-e89b-42d3-a456-426614174001", "openvpn", "010"},
		{"invalid-start-ticks", "123e4567-e89b-42d3-a456-426614174001", "openvpn", "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProcFixture(t, root, 4321, tc.bootID, tc.comm, tc.startTick)
			if _, err := ReadOpenVPNDaemonEpoch(root, 4321); !errors.Is(err, ErrInvalidOpenVPNDaemonEpoch) {
				t.Fatalf("invalid process identity accepted: %v", err)
			}
		})
	}
}

func TestReadOpenVPNDaemonEpochRejectsInvalidPID(t *testing.T) {
	if _, err := ReadOpenVPNDaemonEpoch(t.TempDir(), 0); !errors.Is(err, ErrInvalidOpenVPNDaemonEpoch) {
		t.Fatalf("invalid PID accepted: %v", err)
	}
}
