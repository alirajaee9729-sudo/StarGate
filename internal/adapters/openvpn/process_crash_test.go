package openvpn

import (
	"context"
	"os"
	"os/exec"
	"ovl-rebuilt-api/internal/nodeagent"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestLifecycleProcessCrash(t *testing.T) {
	root := os.Getenv("OVL_CHILD_TEST_STATE")
	child := root != ""
	if !child {
		root = t.TempDir()
	}
	path := filepath.Join(root, "checkpoint.json")
	snapshot := lifecycleSnapshot(t, 1700000100, lifecycleClient(t, 0))
	if !child {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLifecycleProcessCrash$")
		cmd.Env = append(os.Environ(), "OVL_CHILD_TEST_STATE="+root)
		err := cmd.Run()
		if ctx.Err() != nil || err == nil || cmd.ProcessState == nil || cmd.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			t.Fatal("child did not reach crash point", err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("checkpoint advanced before crash")
		}
	}
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewLifecycleStore(path, spool)
	if err != nil {
		t.Fatal(err)
	}
	process := func() ([]UnifiedEvent, error) {
		return store.Process(openVPNTestNode, "node-01", lifecycleEpoch, snapshot, lifecyclePolicy)
	}
	if child {
		store.saveCheckpoint = func(LifecycleCheckpoint) error { return syscall.Kill(os.Getpid(), syscall.SIGKILL) }
		process()
		t.Fatal("crash point missed")
	}
	before, err := spool.Pending()
	if err != nil || len(before) != 1 || before[0].Type != "start" {
		t.Fatal("missing durable Start", err)
	}
	if events, err := process(); err != nil || len(events) != 1 || events[0].EventID != before[0].EventID {
		t.Fatal("retry changed identity", err)
	}
	if events, err := process(); err != nil || len(events) != 0 {
		t.Fatal("duplicate snapshot", err)
	}
	if after, err := spool.Pending(); err != nil || len(after) != 1 || after[0] != before[0] {
		t.Fatal("unexpected outbox change", err)
	}
}
