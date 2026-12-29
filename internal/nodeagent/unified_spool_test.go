package nodeagent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestUnifiedSpoolStatusReportsQueueAgeAndCapacity(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174069", 900)
	event.EventTime = 1000
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	spool, err := NewUnifiedSpoolWithLimits(dir, SpoolLimits{MaxBytes: int64(len(payload)), MaxEvents: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	status, err := spool.Status(time.Unix(1100, 0))
	if err != nil {
		t.Fatal(err)
	}
	if status.QueuedEvents != 1 || status.QueuedBytes != int64(len(payload)) {
		t.Fatalf("wrong queue usage: %+v", status)
	}
	if status.OldestEventTime != 1000 || status.OldestEventAge != 100*time.Second {
		t.Fatalf("wrong oldest age: %+v", status)
	}
	if status.EventCapacityPct != 50 || status.ByteCapacityPct != 100 || !status.NearCapacity {
		t.Fatalf("wrong pressure metrics: %+v", status)
	}
}

func TestUnifiedSpoolStatusIsReadOnlyAndPreservesCrashArtifact(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, ".pending-preserve-for-recovery")
	if err := os.WriteFile(tmp, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := spool.Status(time.Unix(1000, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(tmp); err != nil {
		t.Fatalf("status mutated crash artifact: %v", err)
	}
	if _, err := spool.Pending(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(tmp); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pending recovery did not clean temp: %v", err)
	}
}

func TestUnifiedSpoolStatusClampsFutureSourceTimestampAge(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174068", 901)
	event.EventTime = 2000
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	status, err := spool.Status(time.Unix(1000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if status.OldestEventAge != 0 {
		t.Fatalf("future source timestamp produced negative age: %+v", status)
	}
}

func TestUnifiedSpoolCapacityLimitsFailClosedAndAllowIdempotentRetry(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	first := spoolTestEvent("323e4567-e89b-42d3-a456-426614174070", 970)
	second := spoolTestEvent("323e4567-e89b-42d3-a456-426614174071", 971)
	firstBytes, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	spool, err := NewUnifiedSpoolWithLimits(dir, SpoolLimits{MaxBytes: int64(len(firstBytes)), MaxEvents: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(first); err != nil {
		t.Fatal(err)
	}
	// Exact retry remains successful even when the queue is at capacity.
	if err := spool.Enqueue(first); err != nil {
		t.Fatalf("idempotent retry rejected at capacity: %v", err)
	}
	if err := spool.Enqueue(second); !errors.Is(err, ErrSpoolFull) {
		t.Fatalf("event limit not enforced: %v", err)
	}
	events, used, err := spool.Usage()
	if err != nil || events != 1 || used != int64(len(firstBytes)) {
		t.Fatalf("unexpected usage: events=%d bytes=%d err=%v", events, used, err)
	}
	if _, err := spool.Pending(); err != nil {
		t.Fatalf("capacity rejection damaged existing event: %v", err)
	}
}

func TestUnifiedSpoolByteLimitIndependentOfEventLimit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	first := spoolTestEvent("323e4567-e89b-42d3-a456-426614174072", 972)
	second := spoolTestEvent("323e4567-e89b-42d3-a456-426614174073", 973)
	firstBytes, _ := json.Marshal(first)
	secondBytes, _ := json.Marshal(second)
	spool, err := NewUnifiedSpoolWithLimits(dir, SpoolLimits{MaxBytes: int64(len(firstBytes) + len(secondBytes) - 1), MaxEvents: 10})
	if err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(first); err != nil {
		t.Fatal(err)
	}
	if err := spool.Enqueue(second); !errors.Is(err, ErrSpoolFull) {
		t.Fatalf("byte limit not enforced: %v", err)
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

func TestUnifiedSpoolConcurrentEnqueueAndAckRemainConsistent(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174060", 960)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; results <- spool.Enqueue(event) }()
	go func() { <-start; results <- spool.Ack(event) }()
	close(start)
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatalf("concurrent mutation failed: %v", err)
		}
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) > 1 {
		t.Fatalf("concurrent mutation produced duplicates: %+v", pending)
	}
	if len(pending) == 1 && pending[0] != event {
		t.Fatalf("concurrent mutation changed payload: %+v", pending[0])
	}
}

func TestUnifiedSpoolPendingCleansCrashLeftTemporaryFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, ".pending-crash-leftover")
	if err := os.WriteFile(tmp, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := spool.Pending(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(tmp); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary file not cleaned: %v", err)
	}
}

func TestUnifiedSpoolAckRejectsChangedStoredPayload(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174050", 950)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	changed := event
	changed.InputBytes++
	data, err := json.Marshal(changed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spool.eventPath(event), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := spool.Ack(event); !errors.Is(err, ErrSpoolConflict) {
		t.Fatalf("Ack accepted mismatched stored payload: %v", err)
	}
	pending, err := spool.Pending()
	if err != nil || len(pending) != 1 || pending[0].InputBytes != changed.InputBytes {
		t.Fatalf("changed event was deleted or lost: %+v %v", pending, err)
	}
}

func TestUnifiedSpoolKeepsSessionLifecycleWhenSourceClockRegresses(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	base := spoolTestEvent("323e4567-e89b-42d3-a456-426614174040", 900)
	start := base
	start.Type = "start"
	start.EventTime = 1000
	start.InputBytes, start.OutputBytes = 0, 0
	interim := base
	interim.EventID = "323e4567-e89b-42d3-a456-426614174041"
	interim.Type = "interim"
	interim.EventTime = 900 // source clock regressed after Start
	interim.InputBytes, interim.OutputBytes = 10, 20
	stop := base
	stop.EventID = "323e4567-e89b-42d3-a456-426614174042"
	stop.Type = "stop"
	stop.EventTime = 800 // Stop timestamp is even earlier
	stop.InputBytes, stop.OutputBytes = 12, 22
	for _, event := range []UnifiedEvent{stop, interim, start} {
		if err := spool.Enqueue(event); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 3 || pending[0].Type != "start" || pending[1].Type != "interim" || pending[2].Type != "stop" {
		t.Fatalf("clock regression broke lifecycle order: %+v", pending)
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
	var eventFiles []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			eventFiles = append(eventFiles, entry.Name())
		}
	}
	if len(eventFiles) != 1 {
		t.Fatalf("unexpected event files: %d", len(eventFiles))
	}
	info, err = os.Stat(filepath.Join(dir, eventFiles[0]))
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

func TestUnifiedSpoolOrdersSameTimeInterimsByCumulativeCounters(t *testing.T) {
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	base := spoolTestEvent("323e4567-e89b-42d3-a456-426614174020", 700)
	low := base
	low.EventID = "323e4567-e89b-42d3-a456-426614174029"
	low.InputBytes, low.OutputBytes = 10, 20
	high := base
	high.EventID = "323e4567-e89b-42d3-a456-426614174021"
	high.InputBytes, high.OutputBytes = 30, 40
	for _, event := range []UnifiedEvent{high, low} {
		if err := spool.Enqueue(event); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 || pending[0].InputBytes != 10 || pending[1].InputBytes != 30 {
		t.Fatalf("same-time interim counters ordered by event ID, not monotonic counters: %+v", pending)
	}
}

func TestUnifiedSpoolDrainLockRejectsSymlink(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, ".drain.lock")); err != nil {
		t.Fatal(err)
	}
	if _, err := spool.acquireDrainLock(); err != ErrInvalidSpoolLockPath {
		t.Fatalf("symlink lock error=%v, want ErrInvalidSpoolLockPath", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "keep" {
		t.Fatalf("outside target changed: %q, %v", data, err)
	}
}

func TestUnifiedSpoolDrainLockRejectsHardlink(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := NewUnifiedSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(target, filepath.Join(dir, ".drain.lock")); err != nil {
		t.Fatal(err)
	}
	if _, err := spool.acquireDrainLock(); err != ErrInvalidSpoolLockPath {
		t.Fatalf("hardlink lock error=%v, want ErrInvalidSpoolLockPath", err)
	}
}
