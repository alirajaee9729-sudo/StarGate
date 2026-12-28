# WireGuard shadow producer preflight gate

Date: 2026-12-28
Scope: OpenGate read-only; no producer execution.

## Implemented command

`bin/ovl-wireguard-shadow-producer-preflight.php` checks whether each server represented in `ovl_wireguard_shadow_generation_events` has exactly one active `ovl_server_registry` mapping and exactly one active `ovl_nodes` enrollment for that server UUID. It emits aggregate counts only. It never exports event payloads, writes a spool file, creates enrollment records, changes data, or sends network requests. Exit code 2 means blocked.

## Current result

- GER2: 1 shadow association / 1 generation; one active server-registry match; zero active enrolled nodes. Blocked.
- GER1: no forward-only association observed at the time of this preflight, so it is not yet a producer input.
- `ovl_nodes` contains zero rows.
- The server registry contains two active entries named `ger1` with distinct UUIDs. This is an unresolved identity ambiguity and must be fixed through an explicit server-identity decision before GER1 can be mapped to a node.

## Decision

Do not create or activate a producer yet. The code path is deliberately gated on unique server UUID and exactly one active node enrollment. Node enrollment is a separate operator approval; this work did not create nodes or keys. Once the identity mapping is approved and enrollment is performed, the next implementation can read only the association table, map using the registered node UUID, enqueue to Durable Spool and retain shadow-only send semantics.

## Verification

- `php -l bin/ovl-wireguard-shadow-producer-preflight.php` passed.
- Command returned `overall_gate=BLOCKED`, exit 2, as expected.
- No database writes, spool writes, network sends, service restarts, or GER1/GER2 changes.
