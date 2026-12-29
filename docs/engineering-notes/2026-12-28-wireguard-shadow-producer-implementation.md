# WireGuard shadow producer — offline implementation

Date: 2026-12-28
Scope: OpenGate source only; GER2 WireGuard identity; offline/dry-run and isolated spool tests.

## Components

- `bin/ovl-wireguard-shadow-producer-export.php` is a read-only PDO exporter. It requires `--server=ger2`, verifies one active endpoint/registry/node mapping, checks the legacy IP and WireGuard capability, and exports only forward-only generation association rows. It does not update a cursor, database, spool, or network state.
- `internal/adapters/wireguard.BuildUnifiedShadowBatch` maps captured generation associations through the existing deterministic identity adapter. It sorts by event time, removes exact duplicate events, and rejects conflicting duplicate event identities. It does not infer a generation or create Start/Stop events.
- `cmd/ovl-wireguard-shadow-producer` consumes the export. Default mode is `dry-run`; optional `--spool-dir` only enqueues to the supplied local spool. The command has no network sender.

## Data and safety contract

- Only `Interim-Update` association records are accepted.
- Session identity comes from `generation_session_key`; event identity comes from `source_event_id`.
- Cumulative RX/TX counters and event time are copied without recomputation.
- Export requires exactly one active GER2 node and an active WireGuard-capable identity mapping.
- No historical peer-level accounting rows are read or backfilled.
- No watermark is persisted. Re-export is safe because event IDs are deterministic and the spool enqueue is idempotent for identical payloads.
- No Agent, producer daemon, timer, service, VPN hook, or event delivery was enabled.

## Verification

- PHP syntax check passed.
- Full Go unit tests and race tests passed; `go vet ./...` passed.
- Live read-only GER2 export contained 50 forward-only association rows and mapped all 50 in dry-run mode.
- No spool write was performed by the live dry-run verification; no HTTP request was made.

## Next gate

The next implementation step is a controlled, read-only pagination/reconciliation design and isolated spool test. Real spool writes from live source data, Agent start, and network event delivery each remain separate explicit approval gates.

## Keyset pagination and reconciliation

The exporter now emits `source_row_id`, `after_id`, `until_id`, `next_after_id`, and `has_more`.

1. Start a scan with `--after-id=0` and no `--until-id`. The exporter pins the current GER2 maximum row ID as `until_id`.
2. For each next page, pass both `--after-id=<previous next_after_id>` and the original `--until-id=<pinned value>`.
3. The consumer validates that every row ID is inside the page bounds, row IDs are unique, and `next_after_id` equals the greatest row ID in the page.
4. A new reconciliation cycle starts again at `after-id=0`. The producer does not persist or trust a durable cursor yet. This full rescan is intentional: it catches rows that may have been allocated an earlier auto-increment ID but committed late. Deterministic event IDs and idempotent enqueue make replay safe.
5. The snapshot bound is a pagination boundary, not a transactionally consistent database snapshot across requests. A future optimized checkpoint must retain periodic full rescans (or use a proven commit-ordered source cursor) before it can claim no gaps.

No cursor is written to the database or operational filesystem by this implementation.

## Crash recovery and retry verification

A pre-change source backup was created at:

- `/var/backups/ovl-wg-crash-recovery-20261228T144121Z/source-before.tar.gz`
- SHA256: `d1d1cba253f2d6da90255af8c50fc882c18d65411aa5b017c7c5485c44cb80f0`

Additional isolated tests in `internal/nodeagent/unified_spool_test.go` cover:

- Process restart after enqueue but before any page-progress marker, followed by a full replay. The queue retains exactly one file per stable event ID.
- Retry after a temporarily unavailable spool path; the failed attempt leaves no committed event and a later attempt persists exactly one event.
- A partial `.pending-*` temporary file left by a simulated crash is ignored; only a published `.json` file is considered a committed event.
- Existing tests continue to cover same-ID/same-payload idempotency, same-ID/different-payload conflict, corrupt final JSON fail-closed behavior, private file permissions, drain locking, and ACK behavior.
- Existing delivery tests cover lost response after server commit followed by a duplicate-safe retry, and ensure a non-observation-only response does not delete the queued event.

The implementation performs file fsync before publication and directory fsync after hard-link publication. These tests model process interruption and recovery semantics; they are not a physical power-loss or storage-controller fault-injection test. No production spool directory was used.

## WireGuard identity boundary tests

The identity adapter now validates WireGuard peer public keys by both canonical Base64 shape and successful decoding to exactly 32 bytes before using a candidate in legacy generation resolution. Server-name validation is shared through a compiled pattern rather than recompiled per event.

New tests cover:

- Same peer public key across sequential reconnect generations: an event at the new generation's start resolves only to the new generation when the prior generation ended immediately before it.
- Rekey/re-provision to a different public key: an event carrying the old peer-accounting key cannot bind to the new public key, while the new peer-accounting key resolves to its own generation.
- Inclusive overlapping session intervals at an exact reconnect boundary: multiple matches return `ErrWireGuardGenerationAmbiguous`; the adapter does not guess.
- Invalid Base64 peer keys are excluded from matching.
- Distinct persisted generation keys for reconnect/rekey remain distinct unified session UUIDs.

These are adapter-level deterministic tests. They do not alter GER1/GER2 runtime state, WireGuard interfaces, peer configuration, or live accounting.
