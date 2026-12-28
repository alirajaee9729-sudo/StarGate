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

This is a pure mapper, not an executable poller. It has no file reader, status
path, timer, spool integration, sender, or service unit. GER1's status source
is now configured and verified as format 3, following the separately recorded
approved migration below. GER2 remains on legacy format 1 and requires its own
approval and backup. No producer was run against a live server.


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
GER2 remains unchanged on legacy format 1 and requires its own separate
approval and backup before migration.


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
