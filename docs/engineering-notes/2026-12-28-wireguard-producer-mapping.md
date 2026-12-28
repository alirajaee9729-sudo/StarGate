# WireGuard unified producer mapping — engineering notes

Date: 2026-12-28
Scope: OpenGate source tree, pure adapter and tests only.

## Legacy data model verified

The existing WireGuard accounting endpoint in `/var/www/ovs/internal-api/wg-api.php` writes two distinct identities:

- `ovl_vpn_accounting_events.session_key`: peer-level key `wireguard:<server>:sha256(public_key)`, stable across reconnects and used for counter-ledger identity.
- `ovl_vpn_sessions.session_key`: generation-specific key `wireguard:<server>:sha256(public_key|handshake|poll_time)`, persisted for one continuous online history row.
- `ovl_vpn_accounting_events.event_key`: SHA-256 of the peer-level accounting key and cumulative RX/TX snapshot; stable for an identical counter snapshot.
- `input_total_bytes` / `output_total_bytes`: cumulative counters. Delta columns are per-poll deltas and must not be sent as unified cumulative totals.
- Existing emitted lifecycle is `Interim-Update`. The current accounting writer does not create native Start/Stop records in this event ledger.

This distinction is critical: never pass the peer-level event table `session_key` as the Unified session-generation key.

## Adapter changes

`ToUnifiedIdentity` now accepts the exact legacy generation-key format `wireguard:<server>:<64-hex-digest>`, preserves it byte-for-byte, and derives node-scoped UUIDv5 identities. It no longer incorrectly requires a bare 64-character digest.

`ToUnifiedEventFromLegacyRecord` is a pure mapping function. Its input is a joined projection containing:
- generation-specific `ovl_vpn_sessions.session_key`;
- `ovl_vpn_accounting_events.event_key`;
- profile name, event type, cumulative input/output totals and event time.

It accepts only `Interim-Update`, maps it to Unified `interim`, and uses cumulative totals. It deliberately does not invent Start/Stop events.

## Required future producer join

A producer must join the event ledger to its peer by user/server and the derived peer-level key (or another verified immutable peer reference), then select the generation row by peer public key/server/protocol and ensure the accounting event timestamp lies within the generation row's `started_at` / `last_update` interval. If the match is missing or ambiguous, reject/quarantine the record; do not guess a generation. Because reconnect history rows can share the same peer public key, matching only user/server/public key is insufficient.

The producer must also maintain a durable cursor/outbox so that source event keys are not lost between reading the legacy ledger and enqueueing the unified event. No polling hook or live PHP endpoint was modified in this stage.

## Verification

- WireGuard adapter race tests passed.
- Full `go test -race ./...` passed.
- `go vet ./...` passed.
- Node Agent and Status API builds passed.
- `freeradius.service` and `ovl-wg-api.service` remained active; no restarts.
- No GER1/GER2 changes, node enrollment, agent installation, database writes, or live-path modifications.

Backup before adapter edits:
`/var/backups/ovl-wireguard-adapter-compat-20261228T093937Z`
