# OVL Unified Session Engine

## Scope and safety boundary

The Unified Session Engine is the cross-protocol control plane for OpenVPN,
WireGuard, Cisco/OCserv, L2TP and IKEv2 across all enrolled OVL nodes.
OpenGate remains the identity and policy authority. Node names and public IPs
are mutable attributes; user_id, server_uuid, node_uuid, session_uuid
and event identity are stable keys.

The implementation currently remains **shadow-only**. Migrations 008 and 009
create additive InnoDB structures. No live authentication, quota calculation,
Redis online membership, RADIUS decision or VPN hook reads them. No legacy
session is backfilled because legacy sources do not yet provide a uniformly
reliable session-generation identifier.

## Core invariants

1. A session belongs to exactly one user_id, protocol, server and node.
2. A session generation receives a globally unique session_uuid; a username,
   tunnel IP, WireGuard public key or server display name is not a session ID.
3. All protocols and nodes share one account-level capacity limit.
4. A capacity operation must lock ovl_unified_user_guards.user_id in an
   InnoDB transaction before reading active sessions and pending reservations.
5. users is currently MyISAM. It is read as the policy source but never used
   as a transactional mutex. Do not convert or mutate it as part of this work.
6. Only unexpired pending reservations count alongside active sessions.
   Committed reservations are not counted because their session is counted.
7. Every event has a stable, node-scoped SHA-256 event_key; retries must be
   idempotent. Event time is distinct from receive time.
8. Counters are monotonic totals derived from source counter deltas. Stale
   events are retained for audit but cannot roll totals backwards.
9. Lease expiry is a recovery mechanism, not proof of a protocol disconnect.
   Reconciliation must compare authoritative node state before final closure.
10. Shadow observations never authorize or reject a real user connection.

## Schema layers

- ovl_unified_shadow_sessions: normalized session state and byte totals.
- ovl_unified_shadow_decisions: shadow-only policy comparison evidence.
- ovl_unified_user_guards: per-account InnoDB mutex rows.
- ovl_unified_capacity_reservations: short-lived pending admission leases.
- ovl_unified_event_ledger: node-scoped event idempotency and audit history.

The guard row is created lazily with an insert/upsert, then locked using
SELECT ... FOR UPDATE within the same transaction. The count and reservation
insert/update must occur before commit. No operation may rely on locking the
legacy MyISAM users table.

## Protocol identity requirements

- OpenVPN: generate a per-connection UUID at connect and persist it for the
  matching disconnect; duplicate-cn means username alone is insufficient.
- WireGuard: create a session generation when peer activity transitions from
  inactive to active according to a documented activity/lease policy. A
  public key identifies a peer, not every connection generation.
- RADIUS-backed Cisco/OCserv, L2TP and IKEv2: preserve the same
  Acct-Session-Id across Start, Interim-Update and Stop; scope it by node.
- Every adapter maps to the canonical user row by exact users.id whenever
  possible, and verifies the username-to-ID relationship.

## Event processing rules

- Validate node status and immutable node identity before accepting events.
- Use source event identity for deduplication; never use arrival timestamp.
- Persist event ledger and session mutation in one database transaction.
- Preserve both event_time and received_at to diagnose delayed delivery.
- A Stop closes only its exact session generation.
- A delayed Stop may close a session but must not overwrite newer counters.
- A stale Interim must not reopen a stopped session.
- Unknown identities, conflicting session ownership and invalid node mappings
  are quarantined; they are not guessed or silently mapped.

## Migration and rollout gates

1. Additive schema and isolated Go package tests.
2. Transactional reservation and event processing with concurrency tests.
3. Node enrollment with explicit server_uuid mapping and key rotation.
4. One protocol adapter at a time, beginning with a stable session ID.
5. Shadow parity against the current accounting and online-state sources.
6. Controlled enforcement migration only after documented parity and rollback
   rehearsals. No direct switch from shadow to production is permitted.

## Current stage

Migrations 008 and 009 are schema-only foundations. They do not enroll nodes,
populate sessions, create reservations or alter live policy. Existing
accounting shadow ingestion remains separate until a tested bridge can be
introduced without double counting.
