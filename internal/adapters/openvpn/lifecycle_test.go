package openvpn

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/nodeagent"
)

const lifecycleEpoch = "123e4567-e89b-42d3-a456-426614174001:10001"

var lifecyclePolicy = LifecyclePolicy{MissedSnapshotsBeforeStop: 2, MaxSnapshotGapSeconds: 30}

func lifecycleSnapshot(t *testing.T, at int64, clients ...StatusClient) StatusSnapshot {
	t.Helper()
	return StatusSnapshot{ServerTime: at, Clients: clients}
}
func lifecycleClient(t *testing.T, index int) StatusClient {
	t.Helper()
	s, err := ParseStatusV3(strings.NewReader(statusV3Fixture))
	if err != nil {
		t.Fatal(err)
	}
	c := s.Clients[index]
	c.ConnectedSinceAt = 1700000000
	return c
}

func TestLifecycleStartInterimAndStableCheckpoint(t *testing.T) {
	client := lifecycleClient(t, 0)
	start, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(start) != 1 || start[0].Type != "start" || start[0].EventTime != client.ConnectedSinceAt {
		t.Fatalf("expected one Start at actual connection time: %+v", start)
	}
	retry, retryCP, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if start[0].EventID != retry[0].EventID || cp.Sessions[start[0].SessionUUID] != retryCP.Sessions[start[0].SessionUUID] {
		t.Fatal("same source snapshot was not retry-stable")
	}
	client.BytesReceived++
	interim, cp2, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, client), cp, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(interim) != 1 || interim[0].Type != "interim" || interim[0].EventID == start[0].EventID {
		t.Fatalf("expected a distinct Interim: %+v", interim)
	}
	client.BytesReceived++
	interim2, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000120, client), cp2, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(interim2) != 1 || interim2[0].EventID == interim[0].EventID {
		t.Fatal("new observation did not renew event identity")
	}
}

func TestLifecycleCounterRegressionFailsClosed(t *testing.T) {
	client := lifecycleClient(t, 0)
	_, checkpoint, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	regressed := client
	regressed.BytesReceived--
	if _, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, regressed), checkpoint, lifecyclePolicy); !errors.Is(err, ErrOpenVPNLifecycleCounterRegression) {
		t.Fatalf("RX counter regression was not rejected: %v", err)
	}
	regressed = client
	regressed.BytesSent--
	if _, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, regressed), checkpoint, lifecyclePolicy); !errors.Is(err, ErrOpenVPNLifecycleCounterRegression) {
		t.Fatalf("TX counter regression was not rejected: %v", err)
	}
}

func TestLifecycleStopRequiresTwoCompleteMisses(t *testing.T) {
	client := lifecycleClient(t, 0)
	start, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(start) != 1 {
		t.Fatal("Start missing")
	}
	firstMiss, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110), cp, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(firstMiss) != 0 || len(cp.Sessions) != 1 {
		t.Fatal("single absence incorrectly closed session")
	}
	secondMiss, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000120), cp, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(secondMiss) != 1 || secondMiss[0].Type != "stop" || secondMiss[0].EventTime != 1700000100 || len(cp.Sessions) != 0 {
		t.Fatalf("unexpected Stop: events=%+v checkpoint=%+v", secondMiss, cp)
	}
}

func TestLifecycleReappearanceResetsMisses(t *testing.T) {
	client := lifecycleClient(t, 0)
	_, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	_, cp, err = BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110), cp, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	client.BytesReceived++
	events, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000120, client), cp, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != "interim" || cp.Sessions[events[0].SessionUUID].MissedSnapshots != 0 {
		t.Fatal("reappearance did not renew existing session")
	}
}

func TestLifecycleFailsClosedOnEpochOrTimeRegression(t *testing.T) {
	client := lifecycleClient(t, 0)
	_, cp, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", "123e4567-e89b-42d3-a456-426614174001:20002", lifecycleSnapshot(t, 1700000110), cp, lifecyclePolicy); err != ErrOpenVPNLifecycleEpochChanged {
		t.Fatalf("epoch change not blocked: %v", err)
	}
	if _, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000099), cp, lifecyclePolicy); err != ErrOpenVPNLifecycleTimeRegression {
		t.Fatalf("time regression not blocked: %v", err)
	}
}

func TestLifecycleCommittedSnapshotRetryIsIdempotent(t *testing.T) {
	client := lifecycleClient(t, 0)
	first, checkpoint, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), LifecycleCheckpoint{}, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	retry, same, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), checkpoint, lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || first[0].Type != "start" || len(retry) != 0 || same.LastSnapshotAt != checkpoint.LastSnapshotAt || same.SnapshotDigest != checkpoint.SnapshotDigest {
		t.Fatal("committed snapshot retry was not a no-op")
	}
	changed := client
	changed.BytesReceived++
	if _, _, err := BuildLifecycleBatch(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, changed), checkpoint, lifecyclePolicy); err != ErrOpenVPNLifecycleTimeRegression {
		t.Fatalf("different snapshot at same time accepted: %v", err)
	}
}

func TestLifecycleStoreReplaysAfterCheckpointCommitFailure(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewLifecycleStore(filepath.Join(root, "checkpoint.json"), spool)
	if err != nil {
		t.Fatal(err)
	}
	client := lifecycleClient(t, 0)
	store.saveCheckpoint = func(LifecycleCheckpoint) error { return os.ErrPermission }
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy); err != os.ErrPermission {
		t.Fatalf("expected injected checkpoint failure, got %v", err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].Type != "start" {
		t.Fatalf("event not durably enqueued before checkpoint failure: %+v", pending)
	}
	store.saveCheckpoint = nil
	replayed, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(replayed) != 1 || replayed[0].EventID != pending[0].EventID {
		t.Fatalf("replay did not preserve event identity: %+v", replayed)
	}
	pending, err = spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != replayed[0].EventID {
		t.Fatalf("replay duplicated event: %+v", pending)
	}
}

func TestLifecycleStoreReplaysPartialEnqueueWithoutDuplicates(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewLifecycleStore(filepath.Join(root, "checkpoint.json"), spool)
	if err != nil {
		t.Fatal(err)
	}
	clients := []StatusClient{lifecycleClient(t, 0), lifecycleClient(t, 1)}
	clients[1].ClientID = 2
	clients[1].PeerID = 2
	clients[1].HasClientID = true
	clients[1].HasPeerID = true
	snapshot := lifecycleSnapshot(t, 1700000100, clients...)
	enqueueCalls := 0
	store.enqueueEvent = func(event nodeagent.UnifiedEvent) error {
		enqueueCalls++
		if enqueueCalls == 2 {
			return os.ErrPermission
		}
		return spool.Enqueue(event)
	}
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, snapshot, lifecyclePolicy); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected second enqueue failure, got %v", err)
	}
	pending, err := spool.Pending()
	if err != nil || len(pending) != 1 {
		t.Fatalf("partial enqueue state: %+v %v", pending, err)
	}
	store.enqueueEvent = nil
	replayed, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, snapshot, lifecyclePolicy)
	if err != nil || len(replayed) != 2 {
		t.Fatalf("replay failed: events=%+v err=%v", replayed, err)
	}
	pending, err = spool.Pending()
	if err != nil || len(pending) != 2 {
		t.Fatalf("partial replay duplicated/lost events: %+v %v", pending, err)
	}
	ids := map[string]bool{}
	for _, event := range pending {
		if ids[event.EventID] {
			t.Fatalf("duplicate Event ID %s", event.EventID)
		}
		ids[event.EventID] = true
	}
}

func TestLifecycleStoreDurablyQueuesAndReplaysAfterCheckpointLoss(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	checkpoint := filepath.Join(root, "checkpoint.json")
	store, err := NewLifecycleStore(checkpoint, spool)
	if err != nil {
		t.Fatal(err)
	}
	client := lifecycleClient(t, 0)
	first, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || first[0].Type != "start" {
		t.Fatalf("unexpected first batch: %+v", first)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != first[0].EventID {
		t.Fatalf("event not durably queued: %+v", pending)
	}
	// Simulate a crash after durable Enqueue but before checkpoint persistence:
	// remove the checkpoint while leaving the spool event intact.
	if err := os.Remove(checkpoint); err != nil {
		t.Fatal(err)
	}
	replayed, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(replayed) != 1 || replayed[0].EventID != first[0].EventID {
		t.Fatalf("replay changed event identity: %+v", replayed)
	}
	pending, err = spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != first[0].EventID {
		t.Fatalf("replay duplicated or changed spool event: %+v", pending)
	}
	duplicate, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if len(duplicate) != 0 {
		t.Fatal("committed snapshot retry emitted duplicate events")
	}
}

func TestLifecycleStoreRejectsSymlinkAndTrailingCheckpointData(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	checkpoint := filepath.Join(root, "checkpoint.json")
	store, err := NewLifecycleStore(checkpoint, spool)
	if err != nil {
		t.Fatal(err)
	}
	client := lifecycleClient(t, 0)
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(checkpoint, checkpoint+".real"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(checkpoint+".real", checkpoint); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, client), lifecyclePolicy); err != ErrInvalidOpenVPNLifecycleStore {
		t.Fatalf("symlink checkpoint accepted: %v", err)
	}
	if err := os.Remove(checkpoint); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(checkpoint + ".real")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(checkpoint, append(payload, []byte(" {}")...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, client), lifecyclePolicy); err != ErrInvalidOpenVPNLifecycleStore {
		t.Fatalf("trailing checkpoint data accepted: %v", err)
	}
}

func TestLifecycleStoreConcurrentDuplicateSnapshot(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewLifecycleStore(filepath.Join(root, "checkpoint.json"), spool)
	if err != nil {
		t.Fatal(err)
	}
	client := lifecycleClient(t, 0)
	const workers = 8
	results := make(chan int, workers)
	errorsCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		go func() {
			events, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy)
			if err != nil {
				errorsCh <- err
				return
			}
			results <- len(events)
		}()
	}
	totalEvents := 0
	for i := 0; i < workers; i++ {
		select {
		case err := <-errorsCh:
			t.Fatal(err)
		case n := <-results:
			totalEvents += n
		}
	}
	if totalEvents != 1 {
		t.Fatalf("concurrent duplicate snapshots emitted %d events, want 1", totalEvents)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 {
		t.Fatalf("concurrent processing queued %d events, want 1", len(pending))
	}
}

func TestLifecycleStorePreservesStartInterimStopOrder(t *testing.T) {
	root := t.TempDir()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(root, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewLifecycleStore(filepath.Join(root, "checkpoint.json"), spool)
	if err != nil {
		t.Fatal(err)
	}
	client := lifecycleClient(t, 0)
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000100, client), lifecyclePolicy); err != nil {
		t.Fatal(err)
	}
	client.BytesReceived += 100
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000110, client), lifecyclePolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000120), lifecyclePolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Process(openVPNTestNode, "node-01", lifecycleEpoch, lifecycleSnapshot(t, 1700000130), lifecyclePolicy); err != nil {
		t.Fatal(err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 3 {
		t.Fatalf("expected Start, Interim, Stop; got %+v", pending)
	}
	if pending[0].Type != "start" || pending[1].Type != "interim" || pending[2].Type != "stop" {
		t.Fatalf("lifecycle ordering changed: %+v", pending)
	}
	if pending[0].SessionUUID != pending[1].SessionUUID || pending[1].SessionUUID != pending[2].SessionUUID {
		t.Fatal("lifecycle events do not share one session identity")
	}
	if pending[0].EventTime != client.ConnectedSinceAt || pending[1].EventTime != 1700000110 || pending[2].EventTime != 1700000110 {
		t.Fatalf("unexpected source event times: %+v", pending)
	}
}
