# OVL Node Enrollment Contract (pending-only)

## Purpose and safety boundary

This contract defines how a node may be registered against the canonical server
registry. It is not an enrollment endpoint, is not wired into a production route,
and does not activate nodes. `EnrollPending` is an explicit control-plane helper;
its only successful state transition is creation of a row with `status='pending'`.

No node agent is installed or enrolled on GER1 or GER2 by this change. Existing
legacy authentication, quota, RADIUS, Redis, OpenVPN, WireGuard, Cisco, L2TP and
IKEv2 paths are untouched.

## Required identity

Every request must carry:

- `node_uuid`: canonical lowercase UUID, unique in `ovl_nodes`.
- `server_uuid`: canonical lowercase UUID from `ovl_server_registry`.
- `slug`: unique lowercase DNS-like slug; display names are not identifiers.
- `display_name`: human-readable label only.
- `signing_public_key`: canonical Base64 Ed25519 public key (32 decoded bytes).
- `source_cidrs`: non-empty exact host routes (`/32` or `/128`) approved by the
  control-plane policy for that exact `server_uuid`.
- `capabilities`: non-empty unique subset of `openvpn`, `wireguard`, `cisco`,
  `l2tp`, `ikev2`.

The private key must remain on the node and is never part of enrollment data.
Client-provided user IDs, usernames, secrets, or quota values are not accepted.

## Registration algorithm

1. Validate all identifiers, key encoding, capabilities, and source host routes.
2. Start a database transaction.
3. Lock the exact `ovl_server_registry` row by `server_uuid` and require `status='active'`.
4. Insert one `ovl_nodes` row with the supplied explicit server UUID and
   `status='pending'`; rely on database unique constraints for node UUID, slug,
   and public-key collision protection.
5. Commit. Any error rolls back the transaction.

There is intentionally no activation method in this package. Activation must be
implemented as a separate privileged action after independent reachability,
TLS, signature, nonce/replay, CIDR, and protocol-capability checks.

## Current approved identity policy

The currently verified candidate mapping is:

| Canonical server UUID | Legacy ID | Display | Candidate source host |
|---|---:|---|---|
| `33f1d666-023c-11f2-835a-000c291a6f9a` | 1 | ger1 | `185.129.203.147/32` |
| `33f1db00-023c-11f2-835a-000c291a6f9a` | 2 | ger2 | `185.129.203.143/32` |

This mapping is an explicit policy input, not a hard-coded fallback. The other
obsolete duplicate legacy GER1 identity (legacy ID 4) was removed from the
registry and legacy server table after exact-scope backup. Never
infer server identity from a display name or legacy ID alone.

## Not yet authorized / not implemented

- No node rows are created by this change.
- No HTTP enrollment or activation route is exposed.
- No Node Agent is installed, configured, or started on GER1/GER2.
- No firewall, service, protocol hook, RADIUS, quota, or live authentication
  behavior is changed.
- The existing signed `/internal/accounting/shadow` handler writes the legacy
  accounting shadow tables; it is not the unified-session event ingestion path.

## OpenGate pre-enrollment verification (2026-12-28)

The read-only WireGuard preflight currently resolves both intended nodes by
exact endpoint identity:

| Node target | Endpoint | Registry UUID | Legacy ID | Existing nodes |
|---|---|---|---:|---:|
| GER1 | `185.129.203.147` | `33f1d666-023c-11f2-835a-000c291a6f9a` | 1 | 0 |
| GER2 | `185.129.203.143` | `33f1db00-023c-11f2-835a-000c291a6f9a` | 2 | 0 |

Both `ovl_nodes` and `ovl_server_registry` are InnoDB. The node table has
unique constraints on `node_uuid`, `slug`, and `signing_public_key`. There are
zero active and zero pending nodes. The preflight exits with code 2 because
there is no enrolled active node; this is expected and safe.

The `EnrollPending` helper is currently referenced only by its package and
unit tests; no HTTP route or production caller is registered. Thus enrollment
cannot be triggered remotely through the current application. The next step
requires an explicit operator-approved enrollment ceremony: generate each
Ed25519 private key on its own GER node (never on OpenGate), keep the private
key local with restrictive permissions, send only the public key and exact
identity metadata to the control plane, create a pending row, and separately
verify reachability/signature/nonce/source CIDR before any activation. No such
key generation or enrollment has yet been performed.

The separate active registry row for GER3 (legacy ID 3) is outside the current
GER1/GER2 scope and remains untouched.
