package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testNodeUUID = "123e4567-e89b-42d3-a456-426614174000"

const testStatus = "TITLE\tOpenVPN 2.6.19\n" +
	"TIME\tSun Dec 27 04:24:20 2026\t1798345460\n" +
	"HEADER\tCLIENT_LIST\tCommon Name\tReal Address\tVirtual Address\tVirtual IPv6 Address\tBytes Received\tBytes Sent\tConnected Since\tConnected Since (time_t)\tUsername\tClient ID\tPeer ID\tData Channel Cipher\n" +
	"CLIENT_LIST\tprivate-user\t198.51.100.10:54321\t10.1.0.10\tfd42::10\t1024\t2048\tSun Dec 27 04:20:00 2026\t1798345200\tprivate-user\t41\t17\tAES-256-GCM\n" +
	"END\n"

func writeProcFixture(t *testing.T, root string, pid int, comm string, ticks string) {
	t.Helper()
	proc := filepath.Join(root, "sys", "kernel", "random")
	if err := os.MkdirAll(proc, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proc, "boot_id"), []byte("123e4567-e89b-42d3-a456-426614174001\n"), 0600); err != nil {
		t.Fatal(err)
	}
	proc = filepath.Join(root, stringInt(pid))
	if err := os.MkdirAll(proc, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proc, "comm"), []byte(comm+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fields := []string{"S", "1", "1", "1", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", "0", ticks}
	stat := stringInt(pid) + " (" + comm + ") " + strings.Join(fields, " ")
	if err := os.WriteFile(filepath.Join(proc, "stat"), []byte(stat), 0600); err != nil {
		t.Fatal(err)
	}
}

func stringInt(v int) string {
	const digits = "0123456789"
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = digits[v%10]
		v /= 10
	}
	return string(b[i:])
}

func runFixture(t *testing.T, status string, comm string) (summary, string, error) {
	t.Helper()
	dir := t.TempDir()
	statusPath := filepath.Join(dir, "server.status")
	procRoot := filepath.Join(dir, "proc")
	if err := os.WriteFile(statusPath, []byte(status), 0600); err != nil {
		t.Fatal(err)
	}
	writeProcFixture(t, procRoot, 4242, comm, "98765")
	args := []string{
		"--node-uuid=" + testNodeUUID,
		"--node-slug=ger1-node-01",
		"--status-file=" + statusPath,
		"--proc-root=" + procRoot,
		"--pid=4242",
		"--attempts=2",
		"--retry-delay=0",
	}
	var stdout, stderr bytes.Buffer
	err := run(args, &stdout, &stderr)
	var got summary
	if err == nil {
		if decodeErr := json.Unmarshal(stdout.Bytes(), &got); decodeErr != nil {
			t.Fatalf("invalid JSON summary: %v; output=%q", decodeErr, stdout.String())
		}
	}
	return got, stdout.String(), err
}

func TestRunDryRunMapsOnlyCountsAndDoesNotExposeClientIdentity(t *testing.T) {
	got, output, err := runFixture(t, testStatus, "openvpn")
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != "dry-run" || got.Protocol != "openvpn" || got.NodeUUID != testNodeUUID ||
		got.SnapshotTime != 1798345460 || got.ObservedClients != 1 || got.MappedInterim != 1 || got.Delivery {
		t.Fatalf("unexpected dry-run summary: %+v", got)
	}
	if strings.Contains(output, "private-user") || strings.Contains(output, "198.51.100.10") {
		t.Fatal("dry-run output leaked client identity")
	}
}

func TestRunEmptySnapshotMapsNoLifecycleEvents(t *testing.T) {
	empty := strings.Replace(testStatus,
		"CLIENT_LIST\tprivate-user\t198.51.100.10:54321\t10.1.0.10\tfd42::10\t1024\t2048\tSun Dec 27 04:20:00 2026\t1798345200\tprivate-user\t41\t17\tAES-256-GCM\n", "", 1)
	got, _, err := runFixture(t, empty, "openvpn")
	if err != nil {
		t.Fatal(err)
	}
	if got.ObservedClients != 0 || got.MappedInterim != 0 || got.Delivery {
		t.Fatalf("empty snapshot produced observations: %+v", got)
	}
}

func TestRunRejectsWrongProcessIdentity(t *testing.T) {
	if _, _, err := runFixture(t, testStatus, "not-openvpn"); err == nil {
		t.Fatal("non-OpenVPN process accepted")
	}
}

func TestRunRejectsInvalidArgumentsAndUnknownFlags(t *testing.T) {
	for _, args := range [][]string{
		{"--node-uuid=" + testNodeUUID, "--node-slug=bad slug", "--pid=10"},
		{"--node-uuid=" + testNodeUUID, "--node-slug=ger1", "--pid=10", "--attempts=11"},
		{"--node-uuid=" + testNodeUUID, "--node-slug=ger1", "--pid=10", "--unknown"},
		{"--node-uuid=" + testNodeUUID, "--node-slug=ger1", "--pid=10", "extra"},
	} {
		var stdout, stderr bytes.Buffer
		if err := run(args, &stdout, &stderr); err == nil {
			t.Fatalf("invalid args accepted: %v", args)
		}
	}
}

func TestLifecycleRestart(t *testing.T) {
	d := t.TempDir()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	writeProcFixture(t, d, 4242, "openvpn", "98765")
	path := filepath.Join(d, "status")
	args := []string{"--state-dir=" + d, "--missed-before-stop=1", "--max-gap-seconds=30", "--node-uuid=" + testNodeUUID, "--node-slug=test-node", "--pid=4242", "--status-file=" + path, "--proc-root=" + d, "--attempts=2", "--retry-delay=0"}
	empty := strings.Split(testStatus, "\nCLIENT_LIST")[0] + "\nEND\n"
	for i, status := range []string{testStatus, testStatus, strings.Replace(testStatus, "1798345460", "1798345461", 1), strings.Replace(empty, "1798345460", "1798345462", 1)} {
		if err := os.WriteFile(path, []byte(status), 0600); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		if err := run(args, &out, &stderr); err != nil {
			t.Fatal(i, err)
		}
		var got summary
		if json.Unmarshal(out.Bytes(), &got) != nil || got.Delivery || got.Mode != "spool-only" || got.Enqueued != []int{1, 0, 1, 1}[i] {
			t.Fatal(i, out.String())
		}
	}
	files, _ := filepath.Glob(filepath.Join(d, "spool", "*.json"))
	if len(files) != 3 {
		t.Fatal(len(files))
	}
}
