# WireGuard generation resolution — engineering notes

Date: 2026-12-28
Scope: OpenGate only; pure resolver and read-only audit.

## Why a resolver is required

The legacy accounting event stores `session_key = wireguard:<server>:sha256(public_key)`, which is peer-scoped across reconnects. The generation key lives separately in `ovl_vpn_sessions.session_key`. Therefore, an event row cannot be mapped to a session generation by copying its own `session_key`.

## Implemented pure resolver

`ResolveLegacySessionGeneration` takes a source accounting projection and candidate session-history rows. It requires exact peer-key derivation from the candidate public key, matching user ID/server, valid persisted generation key, and an event time within the row's start/last-update interval. It returns a mapping only for exactly one candidate. Zero or multiple candidates are typed errors; the caller must quarantine, not guess.

Unit tests cover unique, missing, ambiguous, wrong-user, wrong-server, wrong-peer and out-of-interval cases. Adapter race tests passed.

## Read-only OpenGate audit

The aggregate query compared `ovl_vpn_accounting_events` with `ovl_vpn_sessions` using:
- protocol and server equality;
- user ID equality;
- `event.session_key = wireguard:<server>:SHA2(session.external_session_id, 256)`;
- `session.started_at <= event.event_time <= session.last_update`.

Results:

| Server | Events | Unique generation | Unmatched | Ambiguous |
|---|---:|---:|---:|---:|
| GER1 | 2,126 | 7 | 1,529 | 590 |
| GER2 | 8,228 | 1,117 | 1,865 | 5,246 |

Only 1,124 of 10,354 historical events resolve uniquely. A producer that selects the newest or nearest session row would misattribute many events. The safe decision is to stop historical ingestion and require a forward-only capture path that writes/records the exact generation key with the source accounting event (or an immutable event-to-generation association) at the point where both are known.

## Safety and verification

- No DB writes or schema changes.
- No PHP changes or poller restart.
- No Redis changes.
- No GER1/GER2 changes or node enrollment.
- No producer service or timer created.
- Backup: `/var/backups/ovl-wireguard-resolver-20261228T094439Z`.
- `go test -race ./internal/adapters/wireguard -count=1` passed.

## Next engineering gate

Design a forward-only association that records `event_key -> generation session_key` atomically at the existing accounting transaction boundary, while preserving the existing legacy event identity and dedupe behavior. This requires a separate approval before touching the live PHP accounting writer or schema. Until then, keep WireGuard Producer disconnected and continue with source-level tests only.
