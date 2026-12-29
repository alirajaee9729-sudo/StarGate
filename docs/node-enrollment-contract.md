# OVL Node Enrollment Contract (pending-only)

## Purpose and safety boundary

This contract defines how a node may be registered against the canonical server
registry. It is not an enrollment endpoint, is not wired into a production route,
and does not activate nodes. `EnrollPending` is an explicit control-plane helper;
its only successful state transition is creation of a row with `status='pending'`.

No Node Agent service or protocol producer is active on GER1 or GER2. Two
nodes have since been registered in `pending` state for WireGuard-only shadow
preparation. Existing legacy authentication, quota, RADIUS, Redis, OpenVPN,
WireGuard, Cisco, L2TP and IKEv2 paths remain untouched.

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
| `c9007325-7bcb-54f2-b4d0-0842257e20d9` | 1 | ger1 | `198.51.100.147/32` |
| `60160058-a81e-56a1-b1d3-6f5afb06457f` | 2 | ger2 | `198.51.100.143/32` |

This mapping is an explicit policy input, not a hard-coded fallback. The other
obsolete duplicate legacy GER1 identity (legacy ID 4) was removed from the
registry and legacy server table after exact-scope backup. Never
infer server identity from a display name or legacy ID alone.

## Not yet authorized / not implemented

- No HTTP enrollment or activation route is exposed; pending registration was
  performed as a separately audited control-plane SQL transaction.
- The Node Agent binary is installed at `/usr/local/sbin/ovl-node-agent`
  on both GER nodes (root:root, 0750); its SHA-256 is identical on both.
  No Agent systemd unit or process is installed/started. Private keys, CA
  trust file, strict config and empty durable spool directories are staged.
- No firewall, VPN service, protocol hook, RADIUS, quota, or live authentication
  behavior is changed.
- The existing signed `/internal/accounting/shadow` handler writes the legacy
  accounting shadow tables; it is not the unified-session event ingestion path.

## OpenGate pre-enrollment verification (2026-12-28)

The read-only WireGuard preflight currently resolves both intended nodes by
exact endpoint identity:

| Node target | Endpoint | Registry UUID | Legacy ID | Existing nodes |
|---|---|---|---:|---:|
| GER1 | `198.51.100.147` | `c9007325-7bcb-54f2-b4d0-0842257e20d9` | 1 | 0 |
| GER2 | `198.51.100.143` | `60160058-a81e-56a1-b1d3-6f5afb06457f` | 2 | 0 |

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


## Completed pending bootstrap (2026-12-28)

| Node | Slug | Node UUID | Server UUID | Source CIDR | Capabilities | Status |
|---|---|---|---|---|---|---|
| GER1 | `ger1-node-01` | `2b4f7d68-1c36-5911-a0cd-793bf30ffad6` | `c9007325-7bcb-54f2-b4d0-0842257e20d9` | `198.51.100.147/32` | `wireguard` | `pending` |
| GER2 | `ger2-node-01` | `e5cdaca3-eb0a-5996-b901-34bb4eadae64` | `60160058-a81e-56a1-b1d3-6f5afb06457f` | `198.51.100.143/32` | `wireguard` | `pending` |

Each local private/public keypair was verified to match; private key file
permissions are 0600. The public key values are intentionally not copied into
this repository. `ovl_nodes` contains exactly two pending rows and zero active
rows. The WireGuard producer preflight correctly remains blocked because it
requires exactly one active Node per server.

The running live Go Status API remains on port 7080. A separate, isolated
Unified Shadow sidecar is active on loopback port 7083. Apache's dedicated
7443 route points to that sidecar. A TLS-verified POST from each GER reached
the handler and returned 401 for missing signature, confirming routing without
accepting or persisting an event. No protocol producer, timer, or agent service
was started. The next gate is to install the Node Agent binary, validate its
config/key loading, and perform a separately approved activation after the
signed challenge/replay and node-health checks are in place.


## Node Agent binary installation (2026-12-28)

The same built binary was transferred to GER1 and GER2 with one-time Termalin
file-transfer links. Both destination SHA-256 values match the OpenGate build:
`c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587`.
It is installed at `/usr/local/sbin/ovl-node-agent` as root:root mode 0750.
A no-event `drain-unified` invocation using each staged config returned
`ok=true, acknowledged=0`; no network delivery took place because both spools
are empty. No systemd unit or Agent process is running. Both Node rows remain
pending and no producer or poller is enabled. The next gate is signed health
challenge/replay validation and controlled activation.


## Node Agent binary staged (2026-12-28)

The same reproducible build artifact was transferred to both GER nodes in
small verified chunks, assembled, gzip-tested, and SHA-256 verified before
installation. Installed path: `/usr/local/sbin/ovl-node-agent`, root:root,
mode 0750, size 5,029,888 bytes, SHA-256
`c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587`.

The Agent's strict Unified config and CA/private-key paths were validated on
both nodes. A synthetic signed `send-unified` probe from each Agent reached
the unified Go endpoint and returned HTTP 401, which is the expected result
while the node remains pending. Thus TLS, private-key loading, request signing,
route and pending-node gate were exercised. The test did not use spool-send,
was not accepted, and created no accounting record. Temporary transfer parts
and test event files were removed. Both spool directories remain empty.

No Agent service, background process, protocol producer, polling timer or VPN
hook was created. Both nodes remain pending (2 pending, 0 active). No VPN
service was restarted or reconfigured.

### Node Agent binary staging follow-up

The Node Agent binary is now installed at `/usr/local/sbin/ovl-node-agent` on
both GER1 and GER2 (root:root, mode 0750). The binary hash matches on both
nodes. Running `drain-unified` against each strict config and empty spool
returned `ok=true, acknowledged=0`; this is a local CLI/config/key/spool test
and does not issue a request. No Agent service, producer, poller, timer or hook
is running, and both database Node rows remain pending.

### Signed health challenge contract (implemented, not routed)

`internal/nodeenrollment/challenge.go` defines a short-lived (default 60 s,
maximum 120 s) challenge bound to exact Node UUID and Server UUID. The server
nonce is 24 cryptographically random bytes encoded with Raw URL Base64.
`VerifyHealthResponse` validates challenge lifetime, identity and nonce
binding, canonical JSON response bytes, bounded/canonical capability values,
and the Ed25519 signature using the existing `nodeauth` signing envelope.

This package-level verifier is deliberately not wired to an HTTP route and
cannot activate a Node. A production handler must load the issued challenge
from trusted server-side state and atomically claim its nonce using shared
Redis `SET NX` (or an equivalent transactional store) before accepting the
response. A signature check alone is not replay protection. Activation remains
a separate operator-gated operation and pending Nodes cannot send unified
session events.

### Live pending-only health endpoints and replay gate

The Go status API now exposes two POST-only routes:

- `/internal/node/health/challenge`: checks the Node is `pending`, its mapped
  server is `active`, and the TLS-proxied peer address matches the exact
  per-node source CIDR; issues a 60-second, random node/server-bound challenge.
- `/internal/node/health/response`: checks the same source and pending state,
  verifies the response against the registered Ed25519 public key, checks
  capability values are a subset of the node's registered capabilities, and
  atomically consumes the stored challenge.

Redis stores the complete challenge under a nonce-scoped key with a 60-second
TTL. Consumption uses a Lua compare-and-delete operation, so concurrent
replays cannot both succeed. A signature failure does not consume the nonce;
a successful response consumes it once. These routes only return an
`observation_only` health acknowledgement. They do not update node status,
create an active enrollment, or permit unified event ingestion while the node
remains pending.

The Apache TLS vhost proxies both exact routes to the existing Go status API
and restricts them to the two enrolled GER public source addresses. The route
was tested from GER1 and GER2; both received challenges bound to their own
Node UUID and Server UUID with a 60-second TTL. Redis compare-and-delete was
exercised: first claim returned 1 and second claim returned 0.

No files, services, hooks, VPN configuration, or `/root/5vpl.sh` were changed
on GER1 or GER2. Their Node Agent binaries remain installed but their Agent
services remain stopped. Enrollment is still pending-only; operator activation
and signed Node-side response implementation remain separate gates.

### Node Agent signed health-check client

The Node Agent now provides `health-check --config ... --capabilities ...`.
It derives the two health routes from the configured HTTPS OpenGate endpoint,
requests a challenge for its configured Node UUID, validates the challenge's
Node binding and lifetime, builds a deterministic `HealthResponse`, signs the
canonical response JSON using the existing Ed25519 private key, and submits
the signed response. It validates the observation-only acknowledgement and
exact Node/Server UUID pair. The HTTP client retains CA verification and
refuses redirects; private key file permission checks remain enforced.

This is a one-shot command, not a daemon or timer. It does not activate the
Node, start accounting producers, drain the unified spool, or change any VPN
service. Integration tests exercise a TLS challenge round-trip and signature
verification, plus rejection of invalid capabilities. A production rollout
must distribute the matching Agent binary and invoke the command manually
while the node remains pending; activation remains a separate operator gate.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.
