# OVL Engineering Notebook — Unified Session / Durable Spool

**Record type:** implementation journal + future automation/script design input  
**Recorded:** 2026-12-28 UTC  
**Target:** OpenGate source tree `/opt/ovl-tools/rebuilt-api`  
**Git target:** `feature/ovl-unified-session-stage2`  
**Operational mode:** SHADOW ONLY — do not enroll GER1/GER2 or alter live authentication/accounting.

> This file is intentionally more implementation-oriented than the operator-facing protocol document. Treat it as a working engineering memory for future code generation and deployment-script design. Re-verify the live source and server state before using it; never treat this notebook as authorization to deploy.

## 1. Scope and safety invariants

The current task adds a durable local outbox to the Unified Node Agent. Its purpose is to prevent loss of a shadow event when the node loses connectivity, the process exits, or the machine restarts between event production and server acknowledgement.

Hard invariants:

1. The legacy/live authentication, quota, RADIUS, Redis online membership, VPN hooks and accounting persistence paths remain unchanged.
2. The unified endpoint remains shadow-only. A successful response must explicitly confirm both `ok=true` and `observation_only=true`.
3. Never delete a queued event before a positive, correctly decoded shadow acknowledgement.
4. Retry must reuse the exact same event ID and payload. Do not regenerate UUIDs, timestamps, counters or session generations during retry.
5. The event ledger on OpenGate remains the second idempotency boundary. Local spool idempotency alone is insufficient to prevent duplicate server-side effects after a lost HTTP response.
6. No Node enrollment, firewall allowlist change, GER1/GER2 installation, service restart or live-path change is part of this stage.
7. Do not merge PR #1. All GitHub changes stay on the existing draft feature branch until reviewed and separately approved.

## 2. Source changes currently present on OpenGate

Root: `/opt/ovl-tools/rebuilt-api`

### New durable spool implementation

- `internal/nodeagent/unified_spool.go`
  - `UnifiedSpool{Dir string}`
  - `NewUnifiedSpool(dir)`: rejects blank path and symlink/non-directory root; creates directory with mode 0700.
  - `Enqueue(UnifiedEvent)`: validates event; JSON-marshals; creates temp file in same directory; chmod 0600; writes and fsyncs file; closes it; hard-links temp to final `<event_id>.json` without replacing an existing entry; fsyncs directory.
  - Existing filename with byte-identical JSON means idempotent enqueue success.
  - Existing filename with different JSON returns `ErrSpoolConflict`; never overwrite an event ID.
  - `Pending()`: scans JSON entries, rejects symlinks/non-regular files, validates decoded event and filename-to-event-ID consistency, fails closed on corruption; sorts by source event time, then lifecycle rank (start, interim, heartbeat, stop), then event ID.
  - `Ack(event)`: validates event, removes only its event-ID file, fsyncs directory.
  - `DrainUnified(ctx,cfg,spool)`: sends pending events sequentially through existing `SendUnified`; acknowledges each only after the send function validates the server response; stops on first failure, leaving current and later events queued.
- `internal/nodeagent/unified_spool_test.go`
  - Reopen/recovery, event-time ordering, acknowledgement deletion, duplicate enqueue, payload conflict, corrupted JSON fail-closed, lifecycle tie ordering, filesystem permissions.
- `internal/nodeagent/unified_spool_delivery_test.go`
  - TLS test server deliberately returns `observation_only=false`; drain must reject response and preserve queued event.
- `cmd/ovl-node-agent/main.go`
  - New CLI verbs: `spool-send-unified` (persist first, then attempt drain) and `drain-unified` (retry existing queue).
  - Existing `send`, `send-unified`, and `keygen` commands remain present.
- `docs/protocol-adapters.md`
  - Operator-facing protocol contracts, identity audit and durable spool behaviour.

## 3. Filesystem and crash-consistency design

Queue layout intended for a future enrolled node:

```text
/var/lib/ovl-node-agent/spool/
  <event_uuid>.json
```

Permissions: directory 0700, event files 0600. The spool must live on a persistent local filesystem, not tmpfs. It must not be placed under a logrotate-managed directory.

Write protocol:

1. Validate the event contract before touching the queue.
2. Serialize one canonical JSON payload.
3. Create a temporary file inside the spool directory (same filesystem is required for hard-link atomicity).
4. Set mode 0600, write all bytes, fsync file, close.
5. Hard-link temporary file to the final event-ID path. This operation must not replace an existing event.
6. If final path already exists, compare exact bytes: same means retry success; different means permanent identity conflict.
7. fsync directory so the new directory entry is durable.
8. Remove temporary name on function exit.

Acknowledgement protocol:

1. Read and validate queued item.
2. POST the same event with existing TLS and Ed25519 signing logic.
3. Validate HTTP success and response JSON.
4. Require both `ok=true` and `observation_only=true`.
5. Only then unlink the event file and fsync the spool directory.

Crash windows:
- Crash before file fsync: only a temporary file may remain; it is not considered committed queue data.
- Crash after file fsync but before hard-link: temp may remain; recovery must not treat it as an event.
- Crash after hard-link but before directory fsync: filesystem durability depends on filesystem semantics; directory fsync is therefore required before reporting enqueue success.
- Crash after server commit but before response reaches node: queue remains; retry sends same event ID; server ledger must deduplicate.
- Crash after valid response but before local unlink: queue remains; retry is expected and must be server-idempotent.
- Crash after unlink but before directory fsync: deletion may reappear after crash; retry remains safe because server ledger deduplicates.

## 4. Ordering and event semantics

Ordering key is source `EventTime`, not local arrival time. For equal source time use:
1. start
2. interim
3. heartbeat
4. stop
5. event ID lexical tie-breaker

This is only a deterministic local ordering rule. It cannot repair a producer that supplies wrong source timestamps or reuses IDs. Do not synthesize source time at retry.

Out-of-order source events with different timestamps are sent in timestamp order. Server-side stale-event quarantine and lifecycle validation remain authoritative. Do not weaken server monotonicity checks to accommodate an incorrect producer.

## 5. Existing protocol identity requirements before producer wiring

### WireGuard — next producer target

- Read the persisted `ovl_vpn_sessions.session_key` for the continuous online generation.
- Never regenerate session generation from poll time, current handshake time, public key alone, or a reconnect guess.
- Reuse the stable event key generated by the legacy accounting observation/cumulative RX/TX snapshot as `SourceEventID`.
- Convert through `internal/adapters/wireguard.ToUnifiedIdentity` using immutable node UUID and persisted session generation.
- Map RX/TX into canonical cumulative input/output counters consistently; confirm direction convention against existing accounting before writing producer.
- If the persisted generation key or stable event key is absent, reject/defer the event; do not invent one.
- Producer should write to spool first. It must not call direct send as its primary path.
- Polling must not emit repeated semantically different events under the same event ID. The event ID must be stable for retries and change when the source snapshot changes.

### OpenVPN — after WireGuard

- GER1 and GER2 currently have `duplicate-cn` enabled.
- Current observed status format is v1 and does not expose Client ID / Peer ID.
- Current hooks lack stable per-connection session identity.
- Pure Status v3 parser and identity derivation exist in OpenGate source, but enabling `status-version 3` on either GER requires separate backup and explicit approval for config change/restart.
- Producer identity must incorporate immutable node UUID, OS boot ID, OpenVPN process start ticks, Client ID, Peer ID and connection start epoch.
- Do not use common_name/profile_name + IP as a unique connection identity.

### RADIUS-backed Cisco/OCserv, L2TP, IKEv2

- Require exact non-empty `Acct-Session-Id` and stable `Event-Timestamp`.
- Use the RADIUS unified adapter.
- L2TP's legacy synthetic fallback when Acct-Session-Id is absent is not acceptable for unified identity; reject it in shadow producer.
- Keep protocol names distinct even when they share RADIUS transport.

## 6. Server-side idempotency assumptions to re-verify

Before any real producer or enrollment:
- Verify unified endpoint response schema used by `SendUnified`.
- Verify node UUID is resolved to exactly one active `ovl_nodes` row.
- Verify event ledger unique key is scoped correctly (node + event ID / canonical event UUID).
- Verify duplicate identical payload returns a positive idempotent acknowledgement.
- Verify same event ID with changed payload is rejected/quarantined.
- Verify session UUID and protocol/node ownership cannot be changed by replay.
- Verify event transaction and reservation/capacity semantics remain atomic.
- Verify `observation_only=true` is always present on the shadow endpoint response.
- Verify no write reaches legacy `data_usage`, `ovl_vpn_sessions`, `ovl_vpn_accounting_events`, quota fields or Redis online sets through the unified shadow route.

## 7. Known limitations / engineering follow-ups

The current spool is a first durable-outbox implementation, not a production-ready background daemon yet.

Required before deployment:
- Add a single-writer process lock (flock) or equivalent; prevent two drain processes from sending/acking the same queue concurrently.
- Add bounded retry/backoff with jitter and observable retry counters; do not tight-loop on persistent TLS/HTTP failures.
- Define disk quota / maximum spool size and safe alerting; never auto-delete unacknowledged accounting events to free disk.
- Add stale temp-file cleanup with conservative age threshold; never delete committed `.json` files through cleanup.
- Consider a checksum/envelope version and schema version for forward-compatible recovery.
- Add atomic quarantine workflow for corrupt files (manual inspection first); current fail-closed behaviour is intentional.
- Add tests for concurrent drainers, process-kill crash windows, disk-full, permission errors, fsync errors, symlink attack, oversized queue, and response-loss-after-server-commit.
- Add producer-specific integration tests with realistic WireGuard poll snapshots and OpenVPN Status v3 samples.
- Ensure graceful shutdown stops new production, drains within bounded deadline, then exits without deleting unacknowledged items.
- Add systemd unit/timer only after explicit node-enrollment approval; service must run as dedicated least-privilege user, not root if avoidable.
- Document retention and operator recovery steps; do not silently prune unacknowledged events.

## 8. Suggested future deployment script architecture

Do not write or run this deployment script yet. When explicitly approved, build an idempotent script with these phases:

1. **Preflight:** verify host identity/UUID, OS, architecture, disk space, clock sync, persistent filesystem, network route to OpenGate TLS endpoint, and existing agent/service state.
2. **Backup:** archive existing relevant agent/config/hooks and record hashes; never include private signing keys in logs or Git.
3. **Install:** install versioned binary atomically; create dedicated user/group and 0700 spool directory; validate ownership and permissions.
4. **Config:** render config from explicit node UUID, endpoint, CA pin/trust bundle, key path and allowed source identity. Never embed private key in script or Git.
5. **Validate:** run config validation and local spool self-test; verify endpoint certificate and node allowlist without sending a real user event.
6. **Shadow-only service:** install a disabled-by-default systemd service/timer; no live hook rewiring by default.
7. **Canary:** only after separate approval, feed synthetic non-user test events and verify ledger acknowledgement, retry, duplicate replay and restart recovery.
8. **Observe:** compare node-local source snapshots with shadow ledger; collect parity evidence without changing production decisions.
9. **Rollback:** stop only the new shadow service, preserve spool for forensic recovery, restore previous files from verified backup; never alter legacy VPN services.
10. **Gate:** require explicit operator sign-off before enabling each protocol producer or node enrollment.

## 9. Current verification record

On OpenGate, after the spool code was added:
- `go test -race ./...` passed.
- `go vet ./...` passed.
- `go build -trimpath -o /tmp/ovl-node-agent-spool-final ./cmd/ovl-node-agent` passed.
- `go build -trimpath -o /tmp/statusapi-spool-final ./cmd/statusapi` passed.
- Focused tests cover reopen/recovery, idempotent enqueue, changed-payload conflict, corrupt file rejection, private permissions, lifecycle ordering and refusal to acknowledge a non-shadow response.
- No service was restarted.
- No Node was enrolled.
- No code was installed on GER1/GER2.
- No live authentication, accounting or quota route was changed.

Backup before source edits:
`/var/backups/ovl-unified-spool-before-20261227T230617Z`

Backup archive SHA-256 was verified against its recorded checksum. Source directory is not a Git checkout; GitHub synchronization is performed explicitly through the repository API.

## 10. Next exact work sequence

1. Confirm this notebook and spool implementation are committed to the existing draft PR branch.
2. Sync all prerequisite unified Node Agent and adapter source files—not only the new spool files—so the GitHub branch is a coherent, buildable source tree.
3. Inspect and add a single-writer lock + retry/backoff without changing endpoint semantics.
4. Add WireGuard producer in a read-only/shadow-only mode, using persisted session_key and stable event key.
5. Test producer -> spool -> endpoint using a controlled synthetic node fixture; do not enroll real GER nodes.
6. Only after WireGuard source identity passes, prepare OpenVPN v3 configuration change as a separate approval gate.


## 11. Hardening update — single-drainer lock

A follow-up hardening pass added process-level serialization:

- `UnifiedSpool.acquireDrainLock()` opens `.drain.lock` inside the spool directory with mode 0600.
- Uses Linux `flock(LOCK_EX | LOCK_NB)`; a second concurrent drainer returns `ErrSpoolLocked` rather than sending or acknowledging concurrently.
- The lock is kernel-owned and automatically released if the process exits or crashes; the lock file itself is intentionally persistent and is not a stale-lock indicator.
- `DrainUnified` acquires the lock before reading pending events and releases it on every return path.
- Enqueue remains independent and may safely append while a drain is in progress; the current drain sees the pending snapshot taken after lock acquisition, and newly enqueued events are picked up by the next drain.
- Test `TestUnifiedSpoolDrainLockIsExclusiveAndReleasable` verifies exclusivity and release/reacquisition.

Validation after this change on OpenGate:
- `go test -race ./...` passed.
- `go vet ./...` passed.
- Node Agent and Status API builds passed.
- Updated source and test were synchronized to the draft GitHub branch.

The lock prevents concurrent send/ack races but does not yet implement bounded retry/backoff, disk quotas, temp-file janitor, or cross-platform portability. The implementation currently targets Linux nodes, consistent with the deployment environment.