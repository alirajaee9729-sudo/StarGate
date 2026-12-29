# OpenVPN read-only status producer — 2026-12-28

## Scope and backup

Pure code-only snapshot mapping on OpenGate. No live OpenVPN source, GER1/GER2
host, config, hook, service, DB, RADIUS, Redis, Agent, spool, timer, or network
sender was accessed or changed.

Pre-change backup:
- `/var/backups/ovl-openvpn-producer-20261228T153050Z/openvpn-before.tar.gz`
- SHA256: `fd5bc5c5712ef5e002bccf672a1c9236814ffb3623afb711243dc27a15076e32`
- Directory mode 0700; archive mode 0600.

## Implementation

- Added `BuildStatusObservationBatch` in `internal/adapters/openvpn/producer.go`.
- It accepts a parsed status-v3 snapshot plus immutable node UUID, node slug,
  and validated daemon epoch.
- It emits only `Interim-Update` events for clients visible in that snapshot.
- Session identity uses daemon epoch, Client ID, Peer ID and connection start
  epoch. Duplicate-CN clients remain distinct.
- Source event identity includes the OpenVPN snapshot `TIME` value and the
  cumulative counters. A retry of the same snapshot is idempotent; a later
  snapshot renews the observation even when counters do not move.
- Native `Bytes Received` maps to input and `Bytes Sent` to output, preserving
  the server-side RX/TX convention already used by the accounting adapters.
- Rejects malformed node/daemon identity, invalid username, invalid/future
  connection start time and duplicate connection identities.
- Sorts output deterministically.

## Lifecycle safety decision

The producer intentionally does not generate Start or Stop. An empty snapshot
produces an empty batch. Absence from one snapshot is not proof of disconnect;
Stop needs durable last-seen state and a bounded freshness/recovery policy.
Start needs a durable first-seen reservation to survive producer restarts
without reopening or duplicating a connection generation. Neither state store
nor lifecycle transition is implemented in this stage.

## Verification

- `go test ./internal/adapters/openvpn` — passed.
- Full race/vet verification follows in the task completion record.

## Pre-migration read-only live source audit (GER1 and GER2)

Before the GER1 migration below, a metadata/header-only inspection was
performed; no client rows were read or printed and no files were changed.

- Both `openvpn@server` services were active.
- Both configs have `duplicate-cn` and `status /var/log/openvpn/status.log`.
- Before migration, neither config had `status-version` configured.
- GER2 status file: 227 bytes, 8 lines, first line `OpenVPN CLIENT LIST`
  (legacy format 1); this remains its current format.
- GER1 status file appeared zero bytes in the first sample. Follow-up sampling
  showed periodic transitions between zero bytes and a complete 227-byte
  format-1 snapshot, consistent with the daemon's truncate/rewrite window.
  The OpenVPN process itself held the file descriptor and no competing writer
  was found. GER1 was subsequently migrated to format 3 as recorded below.
- Both systemd process command lines include `--status /run/openvpn/server.status
  10`, but that path is absent and the OpenVPN process has the configured
  `/var/log/openvpn/status.log` open. No change was made to either path.

## Deployment state

This is a pure mapper, not an executable poller. It has no timer, spool
integration, sender, or service unit. GER1 was migrated to status format 3
under the separately recorded approval below. A later read-only check on
2026-12-29 also observed GER2 running format 3. Both live status files now
match the parser format; no producer was run against either live server.


## GER1 status format 3 migration — 2026-12-28

The operator explicitly approved a GER1-only `status-version 3` change and
controlled restart. Before editing, the active config was verified as
`/etc/openvpn/server.conf` (the separate `/etc/openvpn/server/server.conf`
was not edited). A mode-0600 backup was created at
`/var/backups/ovl-openvpn-status-v3-20261228T154052Z/server.conf.before`;
SHA256 `abafa35cad3e64072a466982069e405effd4c1ee5c99de32bf0904f41bf545be`.
The only config delta was one line, `status-version 3`, immediately after
`status /var/log/openvpn/status.log`.

`openvpn@server` was restarted with operator approval. MainPID changed from
1045 to 250371; the service returned `active/running` and the existing TCP
listener on `*:443` remained present. The live status file now has a v3
`TITLE`, three-field `TIME`, `HEADER CLIENT_LIST`, all required identity and
accounting columns (`Common Name`, `Real Address`, `Bytes Received`,
`Bytes Sent`, `Connected Since`, `Connected Since (time_t)`, `Username`,
`Client ID`, `Peer ID`), and final `END` marker. The file was 507 bytes,
mode 0600, root:root at verification. No client rows were emitted in the
verification summary. Recent journal inspection found no fatal/configuration
error; it did show the existing DCO capability warning. Backup checksum
verification passed.

This resolves the GER1 format/source-readiness blocker for the v3 parser, but
does not deploy or run the producer. No status reader, poller, timer, Agent,
spool write, event sender, lifecycle inference, RADIUS, Redis, database, or
quota path was enabled or changed. The service restart may have interrupted
existing VPN connections; post-restart service and listener checks passed.
At the time of this GER1-only change, GER2 remained on format 1. A later
read-only check on 2026-12-29 observed GER2 on format 3; that later state
was not produced by this GER1 migration and no GER2 configuration change
was made in that operation.


## Bounded status-file reader — 2026-12-28

Added `ReadStatusV3File` in `internal/adapters/openvpn/status_file.go` for a
future read-only producer. The reader retries empty, partial, or changing
observations with caller-bounded attempts (1–10) and delay (0–1 second),
limits snapshots to 4 MiB, requires a regular file, verifies the open-file
identity and size/mtime remained stable through the read, and only returns a
snapshot accepted by `ParseStatusV3` (including its final `END` marker and
required identity columns). It returns a bounded unavailable error rather
than exposing a partial snapshot. It has no cursor, spool, network, database,
or lifecycle side effects.

Tests cover complete snapshots, retry after an incomplete rewrite window,
fail-closed behavior after bounded retries, oversized input, and invalid
retry policy. `go test ./internal/adapters/openvpn`, full `go test -race ./...`,
and `go vet ./...` passed. This reader remains an offline library function;
it has not been run against the live GER1 status file and no poller or Agent
was installed or started. GER1's status file is mode 0600 root:root, so any
future reader process must have appropriate read permission; this task did
not change file permissions.


## OpenVPN daemon epoch resolver — 2026-12-28

Added `ReadOpenVPNDaemonEpoch` to derive the producer's daemon epoch directly
from Linux `/proc`: it validates the canonical lowercase boot UUID, verifies
the target PID's `comm` is `openvpn`, parses field 22 (`starttime`) from
`/proc/<pid>/stat` after the final closing parenthesis, and rejects missing,
noncanonical, or zero values. `procRoot` is injectable for tests. This avoids
using wall-clock time, a mutable label, or a stale PID-only identity. Tests
cover the valid epoch, invalid boot IDs, wrong process identity, malformed
start ticks, and invalid PID. The helper has not been run against the live
GER1 process and does not start, signal, or modify any process.

## Dry-run CLI integration

Added cmd/ovl-openvpn-shadow-producer as a local, read-only dry-run executable.
It requires the immutable node UUID, canonical node slug and explicit OpenVPN
PID; it reads only the configured Status Format 3 file and Linux proc metadata.
It resolves the daemon epoch both before and after the snapshot read and fails
closed if the process identity changes during observation. The status reader
retains its bounded retry and stable-file checks.

The CLI maps only Interim observations and prints aggregate counts only. It
does not print usernames, addresses, session IDs or event payloads. It has no
spool option, network sender, timer, service unit, database access, lifecycle
inference or filesystem writes. Empty snapshots map to zero observations and
never imply Stop. The CLI has been tested with synthetic procfs/status fixtures;
it has not been run against the live GER1 or GER2 status files and is not
installed or scheduled on either node.

## Deterministic lifecycle reducer — 2026-12-29

Added `BuildLifecycleBatch` as a pure, offline state transition over a caller-
persisted `LifecycleCheckpoint`. The reducer emits Start on the first complete
snapshot containing a connection, then Interim observations on subsequent
snapshots. It emits Stop only after a configurable number (1–10) of complete
snapshots omit that connection and the last-seen age remains within a bounded
1–3600 second gap. Stop retains the last actually observed counters and uses
the last observed event time; it does not invent a disconnect timestamp or
final byte counters.

The checkpoint records immutable node UUID, daemon epoch, last snapshot time,
a canonical snapshot digest, and per-session last-seen/counter/miss state.
Exact retries of an already committed snapshot are no-ops; changed content at
the same timestamp and time regressions fail closed. Client row order is
canonicalized for the digest. A daemon epoch change is explicitly rejected
and requires a separate recovery/reconciliation decision; old sessions are
not silently closed or re-keyed.

This reducer is not wired into the CLI, timer, status-file poller, spool,
sender, Agent, or production service. The checkpoint must eventually be
persisted atomically with the corresponding event outbox before any delivery
integration is considered. No live OpenVPN source, server, configuration,
database, RADIUS, Redis, quota, or authentication path was changed.

Verification: targeted `go test -race ./internal/adapters/openvpn`, full
`go test ./...`, `go vet ./...`, and `git diff --check` passed. Tests cover
Start/Interim transitions, duplicate retry, two-snapshot Stop threshold,
reappearance resetting misses, epoch changes, and time regression.

## Durable lifecycle checkpoint + spool handoff — 2026-12-29

Added `LifecycleStore`, a local/offline coordinator that serializes snapshot
processing with an exclusive `flock`, loads a strict checkpoint, runs the pure
lifecycle reducer, durably enqueues resulting events through the existing
`nodeagent.UnifiedSpool`, then atomically writes the new checkpoint using a
0600 temporary file, file fsync, rename, and directory fsync. The ordering is
intentional: if a process crashes after event enqueue but before checkpoint
commit, replay regenerates the same deterministic EventIDs and the spool's
idempotent Enqueue accepts identical payloads without creating duplicates.

Checkpoint files and lock files are permission-restricted; symlink lock paths
and non-regular lock files fail closed. The coordinator is not wired to the
OpenVPN status poller, CLI, timer, service, sender, or production paths. It
only provides the persistence boundary for a future separately approved
integration. No live spool directory was opened or written.

Verification: race-enabled OpenVPN adapter tests, full Go test suite, full
`go vet`, and `git diff --check` passed. Tests exercise durable enqueue,
checkpoint loss/replay, duplicate prevention, and exact snapshot retry.

## Lifecycle hardening follow-up — 2026-12-29

A correctness review tightened the lifecycle persistence boundary:

- OpenVPN Start event time now uses the source `Connected Since (time_t)`
  value, rather than the later status-snapshot time. Interim continues to use
  the source snapshot time; Stop uses the last actually observed snapshot time.
- Checkpoint reads use `Lstat` and reject symlinks, non-regular files,
  oversized files, permissive file modes, unknown JSON fields, and trailing
  JSON values. Persisted session entries are validated before use.
- The store no longer changes permissions on an existing parent directory;
  only checkpoint and lock files are created with restrictive permissions.
- Concurrent processing of the same snapshot is serialized across goroutines
  and processes; an eight-worker race test confirms exactly one event is
  generated and queued.

Verification: `go test -race ./internal/adapters/openvpn`, `go test ./...`,
`go vet ./...`, and `git diff --check` all passed. These remain offline tests;
no live spool, producer, agent, or VPN service was touched.

## Crash-window verification — 2026-12-29

Added a deterministic fault-injection test at the exact handoff boundary:
`UnifiedSpool.Enqueue` succeeds and fsyncs the event, then checkpoint commit is
forced to fail. The next Process call replays the same snapshot, regenerates
an identical EventID, and the spool retains exactly one event. This validates
the intended enqueue-before-checkpoint crash recovery rather than merely
simulating checkpoint loss after a completed operation.

Final verification for this increment: `go test -race ./internal/adapters/openvpn`,
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.

## Unified schema and endpoint-collision audit — 2026-12-29

Read-only inspection of OpenGate's live InnoDB definitions confirmed the
shadow session and decision tables exist, but the repository's migration 009
created the event ledger with a foreign key to `ovl_unified_shadow_sessions`
without creating that table first. Migration 009 is now self-contained and
creates both shadow tables before the event ledger. The DDL mirrors the
observed live table definitions; it has not been applied to any server.

The RADIUS endpoint-scope review also exposed a second collision point:
`ovl_unified_shadow_sessions.session_key` was derived only from Node UUID,
protocol and external Session ID. Two OCserv endpoints on the same node could
therefore still collide after receiving distinct endpoint-scoped Session
UUIDs. Added `SessionKeyForIdentity`, which additionally includes the
immutable Session UUID, and changed both Unified SQL store copies to use it.
The legacy external Session ID remains unchanged and visible for audit.

Verification: race-enabled tests for both Unified Session packages, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
No database DDL was executed and no production data or authentication path was
changed.

## Node request timestamp overflow hardening — 2026-12-29

End-to-end authentication review found that `nodeauth.Verify` computed an
absolute timestamp delta by subtracting an attacker-controlled signed int64.
A sufficiently large positive timestamp could overflow subtraction and
absolute-value handling, potentially bypassing the clock-skew check if the
request carried a valid signature. Verification now compares the timestamp
directly against bounded `[now-skew, now+skew]` endpoints, avoiding arithmetic
on the untrusted difference. Added a regression test with MaxInt64. Race tests
for nodeauth and both shadow API copies, full `go test -race -count=1 ./...`,
`go vet ./...`, and `git diff --check` all passed. No live endpoint or key was
changed.

## Shadow API fail-closed regression coverage — 2026-12-29

Added mirrored tests to both Unified Shadow API copies proving that a Redis
nonce-store outage returns service unavailable and never reaches the event
store, and that a failed observed-Start reservation never proceeds to ApplyEvent.
These verify that replay protection and the observation reservation are hard
preconditions rather than best-effort controls. Race tests for both API
packages, full `go test -race -count=1 ./...`, `go vet ./...`, and
`git diff --check` passed. SQL integration tests remain opt-in and were not
run because no isolated `OVL_TEST_MYSQL_DSN` was supplied; no production DB
was used for writes.

## Session Start epoch guard — 2026-12-29

SQL review found that an already-created session could accept a second Start
with a different Event ID. Exact retries were idempotent through the event
ledger, but a new Event ID could fall through to the ordinary counter update
path and be treated like an Interim. Since Session UUID identifies one
connection epoch, ApplyEvent now rejects any second Start for an existing
session UUID with `ErrSessionAlreadyStarted`; exact same-event retries still
return Duplicate before this guard. Mirrored the change in both SQL store
copies and added an integration regression case to both integration suites.

Verification: race tests for both unifiedsession packages, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
The SQL integration suite was not executed: `OVL_TEST_MYSQL_DSN` is absent,
so no live database was substituted. No production DB was written.

## Bounded lease expiry worker — 2026-12-29

Added `Store.ExpireLeases` to both Unified Session SQL store copies. It
atomically expires a bounded batch of active shadow sessions whose stored
lease deadline has passed and pending capacity reservations whose reservation
lease has passed. Session rows are retained (not deleted), `stopped_at` is set
to the lease deadline, and expired sessions are rejected by subsequent event
application through the existing stopped/expired state guard. Repeated runs
are idempotent and the batch size is validated (1..10000).

Mirrored SQL integration coverage now creates an active session with a short
lease and a separate pending reservation, runs the expiry worker, checks both
state transitions, repeats the worker to prove idempotency, and verifies a
late Interim cannot revive an expired session. These SQL integration tests
were added but skipped in this environment because `OVL_TEST_MYSQL_DSN` is
not configured. Race-enabled Go package tests, full `go test -race -count=1
./...`, `go vet ./...`, and `git diff --check` passed. No live DB or service was
modified, and no scheduler or production worker was installed.

## Late heartbeat / interim lease resurrection guard — 2026-12-29

Heartbeat ordering audit found that `GREATEST(lease_expires_at, event_time +
TTL)` alone did not prevent a delayed event from extending a lease after its
stored deadline if the expiry worker had not yet run. ApplyEvent now compares
server-side `ReceivedAt` with the locked session's persisted lease deadline.
A Heartbeat or Interim received after that deadline is recorded as
`quarantined` with `event_after_lease_expiry`; it cannot renew the lease or
update counters. Stop remains allowed to close the record without using stale
counters. Mirrored integration tests assert the late Heartbeat is quarantined
before the expiry worker runs. Race tests for both SQL store packages, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
SQL integration remains unexecuted without an isolated `OVL_TEST_MYSQL_DSN`.
No production database, Agent, scheduler, or live VPN path was touched.

## WireGuard Start retry recovery — 2026-12-29

Reconnect/recovery audit found that `StartEpoch` checked for an already-active
peer before checking the durable outbox event identity. After a successful
Start transaction, an identical retry (for example after the caller lost the
acknowledgement) therefore returned `ErrActiveEpochExists` instead of
idempotent success. StartEpoch now checks the existing outbox Event ID first:
matching epoch and payload hash return success; a changed payload or epoch
returns `ErrEpochConflict`; only a genuinely new Start reaches the active-peer
guard. Added regression tests for exact retry, changed-payload conflict, and
new-epoch active-peer rejection. WireGuard epoch, WireGuard adapter, and
OpenVPN adapter race tests, full `go test -race -count=1 ./...`, `go vet ./...`,
and `git diff --check` passed. No live WireGuard configuration or producer
was activated.

## OpenVPN cumulative counter regression guard — 2026-12-29

OpenVPN lifecycle snapshot review found that a session already present in the
checkpoint could emit a new Interim even if its cumulative Bytes Received or
Bytes Sent value decreased. That could turn a daemon/status reset or malformed
snapshot into an invalid accounting delta. BuildLifecycleBatch now rejects
any RX or TX counter regression for an existing connection epoch with
`ErrOpenVPNLifecycleCounterRegression`; it does not clamp counters or infer a
reset. Added independent RX and TX regression tests. OpenVPN, WireGuard epoch,
and Node Agent race tests, full `go test -race -count=1 ./...`, `go vet ./...`,
and `git diff --check` passed. No live OpenVPN daemon, status hook, producer,
spool sender, or service was changed.

## OpenVPN partial spool enqueue recovery — 2026-12-29

Extended LifecycleStore's package-private test seams to inject an enqueue
failure. Added a regression test with a two-client snapshot where the first
Start is durably enqueued and the second enqueue fails. On retry, the first
Start is accepted as an identical spool event, the second is newly enqueued,
and the spool contains exactly two unique Event IDs. This validates the
important crash boundary between per-event durable enqueue and checkpoint
commit, not just the later checkpoint-save failure case. Targeted OpenVPN and
Node Agent race tests, full `go test -race -count=1 ./...`, `go vet ./...`, and
`git diff --check` passed. No live producer, sender, OpenVPN hook, or service
was activated.

## Unified spool lifecycle ordering under source clock regression — 2026-12-29

Ordering audit found that Pending sorted all events by EventTime before
lifecycle rank. A source clock regression could therefore place a Stop before
the Start for the same Session UUID, causing the receiver to see an
unrecoverable lifecycle inversion. Pending now orders events within each
session by lifecycle rank first (Start, Interim, Heartbeat, Stop), then by
cumulative RX/TX counters, then EventTime and Event ID. Events belonging to
different sessions remain ordered by EventTime and Session UUID. Added a
regression test with Start at t=1000, Interim at t=900, and Stop at t=800;
Pending still emits Start → Interim → Stop. Node Agent race tests, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
No live spool, Agent, sender, or service was modified.

## Unified spool ACK payload binding — 2026-12-29

ACK audit found that `Ack(event)` validated the caller's event and then
removed the queue file by Event ID without verifying that the on-disk payload
was still byte-for-byte the event that had been sent and acknowledged. A
changed/replaced queue entry could therefore be deleted using a stale ACK
object. Ack now verifies the target is a regular non-symlink file and compares
its stored JSON bytes with the exact event payload before unlinking; mismatch
returns `ErrSpoolConflict` and preserves the file. Added a regression test
that replaces the stored payload under the same Event ID and proves stale ACK
cannot delete it. Targeted Node Agent race tests, full `go test -race -count=1
./...`, `go vet ./...`, and `git diff --check` passed. Existing response-loss
retry test also remains green: same Event ID is retried and only a positive
`observation_only=true` acknowledgement permits removal. No live sender or
spool was touched.

## Unified spool mutation serialization and crash-temp cleanup — 2026-12-29

Enqueue and ACK previously had no common cross-process mutation lock. A retry
could observe an existing event while a concurrent ACK removed it, leaving a
lost enqueue. Added a dedicated `.spool.lock` flock around Enqueue, Pending
recovery and Ack (separate from the single-drainer lock, so producers can
still enqueue during delivery). Pending now removes crash-left `.pending-*`
regular files while holding the mutation lock and fsyncs the directory; it
fails closed on non-regular temp entries. Added concurrent Enqueue/Ack and
crash-left temp cleanup tests. Targeted Node Agent race tests, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
No live spool or sender was activated.

## Unified spool capacity and backpressure — 2026-12-29

Added hard durable-queue limits to UnifiedSpool: default 512 MiB and 100,000
events, with an explicit constructor for controlled custom limits. Enqueue
checks the existing Event ID/payload first so exact retries remain idempotent
even at capacity; new events fail closed with `ErrSpoolFull` when either byte
or event-count limit would be exceeded. No queued event is evicted and ACK
semantics are unchanged. Added a lock-protected Usage method and tests for
event-count and byte limits, usage reporting, preservation of existing data,
and successful idempotent retry at capacity. Targeted Node Agent race tests,
full `go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check`
passed. Defaults are code-level safeguards only; no live Agent or spool path
was configured or activated.

## Unified spool observability snapshot — 2026-12-29

Added a read-only `Status(now)` snapshot exposing durable queued event count,
queued bytes, oldest source EventTime and age, configured limits, byte/event
capacity percentages, and a near-capacity flag at 80%. The clock is explicit
for deterministic monitoring/tests. Age is clamped at zero for future source
timestamps because source clocks may regress or be skewed; the oldest source
time is reported separately and is not represented as a trusted wall-clock
arrival time. Added tests for queue usage, age, 80% threshold, full byte
capacity, and future timestamp handling. Targeted Node Agent race tests, full
`go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check` passed.
This is a library observability surface only; no metrics endpoint, exporter,
alert rule, or live Agent was wired or activated.

## Offline Node Agent spool-status CLI — 2026-12-29

Exposed the existing spool pressure snapshot through a dedicated
`ovl-node-agent spool-status --spool-dir <path>` command. It needs no agent
configuration, private key, network access, or delivery action; it emits one
JSON status object. Exit status is 0 for normal pressure, 3 when the 80%
near-capacity threshold is reached, and nonzero on invalid/unavailable status.
A smoke test against a fresh temporary spool returned zero queued events/bytes
and the configured default limits (100,000 events / 512 MiB). Full race suite,
`go vet ./...`, and `git diff --check` passed. This command was run only
against a temporary directory; no production spool path was inspected or
modified.

## Spool status read-only recovery boundary audit — 2026-12-29

A follow-up recovery audit found that `Status()` called `Pending()`, which
also performs stale temporary-file cleanup. That made a monitoring read
mutate crash artifacts. Status now takes the mutation lock and validates the
queue snapshot directly without deleting or changing any files; cleanup
remains exclusively in the explicit Pending recovery path. Added a regression
test proving Status preserves a crash-left temporary file and Pending later
cleans it. Targeted Node Agent race tests, full `go test -race -count=1 ./...`,
`go vet ./...`, and `git diff --check` passed.

## Unified sender ACK response size boundary — 2026-12-29

End-to-end sender audit found that the response reader used a 64 KiB
`LimitReader` but did not distinguish a complete response from a truncated
oversized body. It now reads at most 64 KiB + 1 and rejects any body exceeding
the 64 KiB limit before JSON parsing/ACK acceptance. Added a delivery test
where a valid shadow ACK prefix is followed by excess padding; DrainUnified
must reject it and preserve the queued event. Targeted Node Agent race tests,
full `go test -race -count=1 ./...`, `go vet ./...`, and `git diff --check`
passed. No network target outside httptest was contacted.

## Node Sender → authenticated Shadow API lifecycle integration — 2026-12-29

Added an in-process HTTPS integration test that exercises the real
`DrainUnified` sender, TLS certificate validation, Ed25519 request signing,
Shadow API node/source/capability checks, nonce claim boundary, user identity
resolution, Start reservation, and event mapping into the EventStore
interface. It sends Start → Interim → Stop for one stable session UUID and
verifies lifecycle order, trusted UserID/ServerUUID resolution, cumulative
counter propagation, one Start reservation, successful ACKs, and an empty
spool afterward. The test uses in-memory Node/User/Nonce/EventStore doubles;
it does not connect to production DB/Redis or a live API and therefore does
not establish SQL/Redis integration or production parity. Targeted Node Agent
race tests, full `go test -race -count=1 ./...`, `go vet ./...`, and
`git diff --check` passed.

## End-to-end retry/replay strengthening and SQL test gate — 2026-12-29

Strengthened the sender-to-Shadow-API E2E harness with a stateful, mutex-
protected nonce claimant and an idempotent node-scoped event-ledger double.
After a Start → Interim → Stop lifecycle is acknowledged, the exact Stop is
re-enqueued to model a lost ACK/retry. The retry uses a fresh nonce, receives
an ACK, and is verified not to apply the event twice or leave spool residue.
The E2E test passed 10 consecutive race-enabled runs. Full race suite, vet,
and diff checks passed.

The existing MySQL integration suite was invoked without
`OVL_TEST_MYSQL_DSN` and correctly skipped. No production DSN was read or
used. Therefore SQL/InnoDB concurrency and Redis SET NX remain explicitly
unverified in this environment; the integration test requires a separately
provisioned isolated test database/Redis endpoint before it can be marked
passed. No live database, Redis, or authentication path was changed.
