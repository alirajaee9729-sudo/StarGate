package nodeagent

import (
	"os"
	"path/filepath"
	"testing"
)

func spoolTestEvent(id string, eventTime int64) UnifiedEvent {
	return UnifiedEvent{
		EventID: id, SessionUUID: "223e4567-e89b-42d3-a456-426614174000",
		Protocol: "wireguard", ExternalSessionID: "peer-generation-1",
		Username: "test.profile", Type: "interim", EventTime: eventTime,
		InputBytes: 123, OutputBytes: 456,
	}
}

func TestUnifiedSpoolPersistsAcrossReopenAndAcknowledges(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := spoolTestEvent("323e4567-e89b-42d3-a456-426614174001", 200)
	second := spoolTestEvent("323e4567-e89b-42d3-a456-426614174002", 100)
	if err := spool.Enqueue(first); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(second); err != nil {
		t.Fatal(err)
	}

	// Reopening models process restart: the durable queue is reconstructed
	// exclusively from files already committed to the spool directory.
	reopened, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := reopened.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 || pending[0].EventID != second.EventID || pending[1].EventID != first.EventID {
		t.Fatalf("unexpected recovered order: %+v", pending)
	}
	if err := reopened.Ack(second); err != nil {
		t.Fatal(err)
	}
	pending, err = reopened.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != first.EventID {
		t.Fatalf("ack did not remove only acknowledged event: %+v", pending)
	}
}

func TestUnifiedSpoolEnqueueIsIdempotentAndDetectsConflict(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174003", 300)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(event); err != nil {
		t.Fatalf("identical retry should be idempotent: %v", err)
	}
	conflict := event
	conflict.InputBytes++
	conflict.EventTime++ // identity is event_id, not a timestamp-derived filename
	if err := spool.Enqueue(conflict); err != ErrSpoolConflict {
		t.Fatalf("conflicting event retry error=%v", err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].InputBytes != event.InputBytes {
		t.Fatalf("conflict changed persisted event: %+v", pending)
	}
}

func TestUnifiedSpoolFailsClosedOnCorruptEntry(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174004", 400)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "323e4567-e89b-42d3-a456-426614174005.json"), []byte("{partial"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := spool.Pending(); err == nil {
		t.Fatal("corrupt event was silently skipped")
	}
}

func TestUnifiedSpoolOrdersLifecycleEventsAtSameTimestamp(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	base := spoolTestEvent("323e4567-e89b-42d3-a456-426614174007", 600)
	stop := base
	stop.EventID = "323e4567-e89b-42d3-a456-426614174008"
	stop.Type = "stop"
	start := base
	start.EventID = "323e4567-e89b-42d3-a456-426614174009"
	start.Type = "start"
	if err := spool.Enqueue(stop); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(base); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(start); err != nil {
		t.Fatal(err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 3 || pending[0].Type != "start" || pending[1].Type != "interim" || pending[2].Type != "stop" {
		t.Fatalf("lifecycle ordering is unsafe: %+v", pending)
	}
}

func TestUnifiedSpoolDrainLockIsExclusiveAndReleasable(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	release, err := spool.acquireDrainLock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := spool.acquireDrainLock(); err != ErrSpoolLocked {
		t.Fatalf("second drainer lock error=%v, want ErrSpoolLocked", err)
	}
	release()
	releaseAgain, err := spool.acquireDrainLock()
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	releaseAgain()
}

func TestUnifiedSpoolUsesPrivatePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174006", 500)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0700 {
		t.Fatalf("directory mode=%o", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("unexpected spool entries: %d", len(entries))
	}
	info, err = os.Stat(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("event mode=%o", info.Mode().Perm())
	}
}

func TestUnifiedSpoolReplayAfterCrashBeforeProgressIsIdempotent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	firstProcess, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	events := []UnifiedEvent{
		spoolTestEvent("323e4567-e89b-42d3-a456-426614174030", 800),
		spoolTestEvent("323e4567-e89b-42d3-a456-426614174031", 801),
		spoolTestEvent("323e4567-e89b-42d3-a456-426614174032", 802),
	}
	// Model a process stopping after durable enqueue but before any external
	// page-progress marker is recorded. The next run starts its full rescan.
	for _, event := range events {
		if err := firstProcess.Enqueue(event); err != nil {
			t.Fatal(err)
		}
	}

	restartedProcess, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := restartedProcess.Enqueue(event); err != nil {
			t.Fatalf("full-rescan replay was not idempotent for %s: %v", event.EventID, err)
		}
	}
	pending, err := restartedProcess.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != len(events) {
		t.Fatalf("replay created duplicates or lost events: got %d want %d", len(pending), len(events))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	jsonFiles := 0
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			jsonFiles++
		}
	}
	if jsonFiles != len(events) {
		t.Fatalf("unique durable event files=%d want=%d", jsonFiles, len(events))
	}
}

func TestUnifiedSpoolRetriesAfterFilesystemUnavailable(t *testing.T) {
	root := t.TempDir()
	validDir := filepath.Join(root, "spool")
	spool, err := NewUnifiedSpool(validDir)
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174033", 803)
	spool.Dir = filepath.Join(root, "not-created-yet")
	if err := spool.Enqueue(event); err == nil {
		t.Fatal("enqueue unexpectedly succeeded while spool path was unavailable")
	}
	if err := os.Mkdir(spool.Dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(event); err != nil {
		t.Fatalf("enqueue did not recover after filesystem became available: %v", err)
	}
	pending, err := spool.Pending()
	if err != nil || len(pending) != 1 || pending[0].EventID != event.EventID {
		t.Fatalf("retry did not persist exactly one event: pending=%+v err=%v", pending, err)
	}
}

func TestUnifiedSpoolIgnoresIncompleteTemporaryFileAfterCrash(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	// A crash before hard-link publication can leave a partial temp file.
	// Pending must ignore it; only the final .json name is a committed event.
	if err := os.WriteFile(filepath.Join(dir, ".pending-crash-fragment"), []byte("{partial"), 0600); err != nil {
		t.Fatal(err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatalf("incomplete unpublished temp file blocked recovery: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("unpublished temporary data was treated as an event: %+v", pending)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174034", 804)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	pending, err = spool.Pending()
	if err != nil || len(pending) != 1 || pending[0].EventID != event.EventID {
		t.Fatalf("valid event did not recover alongside stale temp file: pending=%+v err=%v", pending, err)
	}
}
