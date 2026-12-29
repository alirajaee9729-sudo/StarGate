# OpenVPN Session Identity Adapter hardening — 2026-12-28

## Scope

Offline-only changes on OpenGate to the pure OpenVPN status-v3 parser and
session identity helper. No GER1/GER2 command was run. No OpenVPN config,
hook, service, status file, authentication, quota, RADIUS, Redis membership,
Agent, producer, spool, timer, or event-delivery path was changed.

## Pre-change backup

- Directory: `/var/backups/ovl-openvpn-identity-20261228T152829Z/`
- Archive: `openvpn-before.tar.gz`
- SHA256: `7a936e135f7d5216aeba427d4ae05bf199a775f5e38accf584f563fd8aa72f67`
- Directory mode 0700; archive mode 0600.

## Changes

- `ParseStatusV3` now rejects duplicate client header names.
- `ParseStatusV3` rejects duplicate `(Client ID, Peer ID)` pairs in one
  snapshot. Distinct connections with the same Common Name remain valid.
- `StatusClientIdentity` now validates daemon epoch as exactly
  `<canonical-lowercase-linux-boot-uuid>:<positive-decimal-proc-start-ticks>`.
  Arbitrary labels, zero ticks, leading-zero tick values, uppercase UUIDs and
  extra delimiters are rejected.
- Session generation continues to include Client ID, Peer ID and
  `Connected Since (time_t)`, so reconnects remain distinct even if the
  daemon reuses Client ID and Peer ID.
- Added tests for reconnect with reused IDs, malformed daemon epochs, duplicate
  client/peer identity pairs, and duplicate status headers.
- Updated `docs/protocol-adapters.md` with the stricter contract and limitations.

## Verification

- `go test -race ./...` — passed.
- `go vet ./...` — passed.
- `php -l bin/ovl-wireguard-shadow-producer-export.php` — passed (regression
  syntax check for the existing read-only WireGuard exporter).
- Backup SHA256 rechecked — passed.

## Remaining OpenVPN blockers

The currently documented live GER1/GER2 OpenVPN hooks still provide no stable
per-connection ID or source timestamp, and the active status files are still
format 1. This code therefore remains an offline adapter foundation; it is not
safe to connect to the live source yet. A separately approved and backed-up
OpenVPN config migration to status format 3, followed by a read-only source
validation and producer design, is still required. Stop events must not be
inferred merely from a missing row without durable last-seen state and a
well-defined snapshot freshness policy.
