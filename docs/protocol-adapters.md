# Protocol adapter contracts and migration inputs

The Go accounting core accepts only canonical cumulative byte snapshots:
node UUID/slug, protocol, stable session ID, exact panel profile name,
Start/Interim-Update/Stop, cumulative input/output bytes and source time.
OpenGate resolves the user ID; nodes should normally omit user_id.
Adapters translate native protocol records into this contract. They do not
make quota decisions. Pure converters now exist under internal/adapters for
OpenVPN, WireGuard and RADIUS (OCserv/Cisco, L2TP and IKEv2). These converters
are unit-tested but are not yet wired to live production hooks.

## OpenVPN

Current OpenGate input is the Go StatusAPI up_client / down_client wire
payload. The recovered ClientData contains profile_name, server, ip, br and
bs; br and bs are byte counters. It does not currently contain a stable
session ID or source timestamp. Therefore the OpenVPN shadow adapter must not
infer a session identity from username/IP alone. The node-side
connect/disconnect scripts must be updated to supply a stable session ID and
event time, while continuing to send the legacy payload during migration.

The legacy Go disconnect persistence still updates data_usage by
profile_name/server without protocol or customer predicates and rounds bytes
to MB before storage. It remains untouched until a controlled replacement is
validated.

## WireGuard

Current accounting source is the OpenGate WireGuard API polling peer
cumulative RX/TX counters. The adapter must preserve the peer-to-user mapping,
node UUID, peer public-key-derived stable session identity and counter reset
semantics. The small existing event/session aggregate discrepancy accepted
by the operator is not a reason to rewrite the live path.

## Cisco / OCserv

Current source is the FreeRADIUS accounting exec adapter. Preserve
Acct-Session-Id, NAS identity, username, Start/Interim/Stop and the full
input/output octet counters. If the RADIUS packet supplies Gigawords, combine
them with the 32-bit octet counters before producing uint64 byte snapshots.

## L2TP

Current source is the FreeRADIUS accounting exec adapter. Use the same
RADIUS event contract as OCserv, but retain protocol=l2tp and the original
Acct-Session-Id namespace.

## IKEv2

Current source is the FreeRADIUS accounting exec adapter. Use the same
RADIUS event contract, protocol=ikev2 and stable session identity. Keep its
session lifecycle distinct from L2TP and OCserv.

## Unified RADIUS identity adapter (shadow preparation)

`internal/adapters/radius.ToUnifiedIdentity` derives RFC 4122 UUIDv5 values
for the unified event contract. The session UUID is scoped by immutable node
UUID, protocol and the exact `Acct-Session-Id`; therefore Start, Interim-Update
and Stop for that RADIUS session share one session UUID, while another node,
protocol or Acct-Session-Id gets a different UUID.

The event UUID is deterministic across retries. When a stable producer event
ID is supplied, it is scoped by node, protocol and Acct-Session-Id. Standard
RADIUS Accounting does not itself define a universal per-packet event UUID;
when no producer ID exists, the adapter uses a deterministic observation
fingerprint from source Event-Timestamp, status, username and cumulative
input/output counters (including Gigawords). This safely deduplicates identical
retries and repeated unchanged snapshots. It is not a globally unique packet
sequence: two semantically distinct observations with identical values and
same-second timestamps are intentionally indistinguishable. `Event-Timestamp`
must be present and stable across retries; packet arrival time must never be
substituted. The adapter rejects a missing Acct-Session-Id or source event time.
It does not send events or touch the live RADIUS accounting path.

The current L2TP legacy PHP accounting core contains a fallback that builds an
external ID from username, NAS-Port and event time when Acct-Session-Id is
empty. That fallback is not suitable for unified identity and remains
untouched in the live path. The unified adapter intentionally rejects that
case. A future producer must pass the actual RADIUS Acct-Session-Id.

## OpenVPN and WireGuard source identity audit

The currently inspected GER1/GER2 OpenVPN hooks are `/etc/openvpn/up.sh`
and `/etc/openvpn/down.sh`. They send only profile name, server label and
virtual IP on connect; disconnect adds byte counters. Both servers run
OpenVPN 2.6.19 and have `duplicate-cn` enabled. The active `openvpn@server`
unit loads `/etc/openvpn/server.conf`; its effective status file is
`/var/log/openvpn/status.log`. Both GER1 and GER2 were subsequently observed
running status format 3 (verified read-only on 2026-12-29); the earlier GER2
format-1 statement is stale.
The unit's command line also contains `/run/openvpn/server.status`, but that
file is not present; the config's status file is the observed live output.
No management interface directive is configured.

Status format 1 contains no Client ID or Peer ID, so neither the status file
nor current hook payload can safely distinguish duplicate-CN connections. The
new pure `ParseStatusV3` parser accepts only tab-delimited status format 3 and
requires Client ID, Peer ID, connection start epoch and cumulative counters.
`StatusClientIdentity` derives a per-connection session key from immutable
node UUID, OS boot ID, OpenVPN process start ticks, Client ID, Peer ID and
connection start epoch. The daemon epoch is validated as a canonical lowercase
Linux boot UUID plus positive decimal `/proc/<pid>/stat` start-time ticks; an
arbitrary label or wall-clock value is rejected. This separates duplicate-CN
clients, daemon restarts, and reconnects even if OpenVPN reuses Client ID and
Peer ID. The parser rejects duplicate header names and duplicate Client ID /
Peer ID pairs within one snapshot rather than choosing an ambiguous row.
`StatusClientEventID` derives retry-stable event IDs from the connection
identity, lifecycle type and cumulative counters. The existing
`ToUnifiedIdentity` then binds both IDs into the canonical UUIDv5 values.

OpenVPN's official 2.6 manual documents that status format version 2/3 adds
Client ID and Peer ID; version 3 uses tab delimiters and is preferred for
unambiguous parsing. GER1 was migrated to `status-version 3` on 2026-12-28
with explicit operator approval, a mode-0600 pre-change backup, and a
controlled `openvpn@server` restart. The only active config changed was
`/etc/openvpn/server.conf`; the separate `/etc/openvpn/server/server.conf`
was not edited. Post-restart checks confirmed an active service, preserved
TCP listener on port 443, and a v3 status snapshot containing the required
identity/accounting columns and `END` marker. GER1's earlier apparent empty
file was caused by observing the file during its periodic truncate/rewrite
window: repeated metadata-only sampling showed it alternated between zero
bytes and a complete 227-byte format-1 snapshot before migration. The
OpenVPN process itself held the file descriptor; no competing writer was
found. GER2 remains unchanged on legacy format 1 and needs separate approval
and backup before migration.

Offline tests cover duplicate-CN concurrency, daemon restart, reconnect with
reused OpenVPN IDs, malformed daemon epochs, duplicate status headers,
duplicate client/peer identity pairs, retry-stable counter observations,
read-only snapshot mapping, event identity renewal on later snapshots with
unchanged counters, and the deliberate absence of inferred Start/Stop. GER1's
live status structure now matches the v3 parser contract, but the producer is
still not deployed or executed. A bounded `ReadStatusV3File` helper is now
available for a future producer: it retries incomplete/unstable reads, caps
input at 4 MiB, verifies file identity and metadata stability, and returns
only a fully parsed v3 snapshot. Its retry count/delay are bounded by the API;
it has no cursor or delivery side effects. The live GER1 file is mode 0600
root:root, so a future reader must run with appropriate read permissions; no
permission change was made. `ReadOpenVPNDaemonEpoch` now derives the daemon
identity from Linux boot ID plus validated `/proc/<pid>/stat` start ticks and
requires the target process comm to be `openvpn`; it does not rely on wall
clock or PID alone. No Management interface or
`management-client-auth` change is required for this status-file approach.

The current WireGuard poller already persists one `ovl_vpn_sessions.session_key`
per continuous online period. Its online policy is an enabled peer plus either
a fresh handshake (bounded to 180 seconds) or an increase in server RX bytes;
server TX alone is deliberately not treated as proof of peer activity. A
reconnect after a stale/stopped period creates a new history row, while
handshake rekeys during a continuously active period do not split the row.
The persisted session key, not the public key or handshake timestamp alone,
is the suitable generation input for a future shadow adapter. A pure
`wireguard.ToUnifiedIdentity` converter now requires the exact persisted
opaque session-key string (up to 128 safe characters, including the legacy
`wireguard:<server>:<sha256>` form) and a stable source event key. It derives
UUIDv5 session and event IDs scoped by immutable node UUID; the event ID is
additionally scoped by the persisted generation key. This means the same counter snapshot
can be retried idempotently, while a later connection generation cannot
collide with the previous generation even if the peer and counters repeat.

The current legacy poller writes a peer-level key into
`ovl_vpn_accounting_events.session_key`; this key is intentionally stable
across reconnects and MUST NOT be mistaken for a connection-generation ID.
The poller separately stores the generation-specific key in
`ovl_vpn_sessions.session_key`. A future shadow producer must join each
`ovl_vpn_accounting_events` row to the correct peer and generation row, then
pass `ovl_vpn_sessions.session_key` as the generation key and
`ovl_vpn_accounting_events.event_key` as `SourceEventID`. The generation match
must use the peer public key/server plus the accounting event's event time
within the session row's start/last-update interval; ambiguous or missing
matches must be rejected, never guessed. It must not regenerate the session
key from the current poll time or handshake. `ToUnifiedEventFromLegacyRecord`
now performs the pure row-to-event mapping, uses cumulative total counters
(not per-poll deltas), and accepts only the existing `Interim-Update` lifecycle.
It does not invent Start/Stop events. The converter rejects missing or
malformed persisted identity.
The adapter remains pure and is not connected to the poller or live path.
A compatibility audit found that the earlier converter incorrectly required
a bare 64-character hexadecimal session key, while the actual legacy poller
persists `wireguard:<server>:<sha256>`. The converter and tests now preserve
that exact opaque string (case-sensitive) and validate its exact legacy shape
and the unified shadow column's 128-character external-session limit. No live
poller or DB schema was changed.

## Node mapping

Every event must resolve to one active ovl_nodes row. Node UUID is immutable;
slug is a bounded human-readable identifier. Source CIDRs are registered per
node. The new TLS route on port 7443 is protected by Apache TLS termination,
per-node CIDR checks, Ed25519 signatures, timestamps and Redis nonce replay
protection. The existing firewall currently permits this port only from the
two already-known VPN node public IPs; enrolling any additional node requires
a deliberate firewall allowlist update as part of enrollment.

## Durable unified node-agent spool (shadow only)

`internal/nodeagent.UnifiedSpool` is a disk-backed outbox for unified
shadow events. `spool-send-unified` validates and durably persists the
incoming event before attempting network delivery. The queue uses one
0600 JSON file per event inside a 0700 directory. It writes a temporary file,
fsyncs the file, links it into place without replacing an existing event, and
fsyncs the directory. Re-enqueueing the same event ID and identical payload is
idempotent; reusing the ID with a different payload is rejected.

`drain-unified` retries pending events in event-time order. For events
with equal event time, lifecycle order is Start, Interim, Heartbeat, Stop.
A queue file is deleted only after the HTTPS endpoint returns a valid
`ok=true` and `observation_only=true` acknowledgement. Network,
TLS,
HTTP, decode or acknowledgement failures leave the event on disk. A process
restart reconstructs pending work from the queue directory; malformed queue
files fail closed and are not silently discarded. The server-side
node-scoped event ledger independently deduplicates retries by stable event
identity, so a lost response followed by resend does not apply counters twice.

Example commands:

```sh
ovl-node-agent spool-send-unified --config /etc/ovl-unified-node-agent.json \\
  --spool-dir /var/lib/ovl-node-agent/spool < event.json
ovl-node-agent drain-unified --config /etc/ovl-unified-node-agent.json \\
  --spool-dir /var/lib/ovl-node-agent/spool
```

`drain-unified` is suitable for a supervised periodic retry job after a
node is deliberately enrolled. This code has only been built and tested on
OpenGate; it has not been installed or executed on GER1/GER2, no node has been
enrolled, and no live VPN/accounting path has been changed.

## Migration rule

Adapters run in shadow mode first. No adapter may write into data_usage,
ovl_vpn_sessions, ovl_vpn_accounting_events, Redis online sets or quota
fields through the shadow path. Only after per-user/protocol byte parity and
lifecycle tests pass can a protocol-specific cutover be approved.

### Bounded retry policy (2026-12-28)

`DrainUnified` now wraps each event delivery in a bounded retry loop. It makes
at most four attempts, with exponential delays of 250 ms, 500 ms and 1 s
(capped at 2 s). The same persisted `EventID`, `SessionUUID` and event body are
used for every attempt; only the transport nonce and signature timestamp are
refreshed for each HTTP request. The spool file is acknowledged and removed
only after the existing strict `ok=true` and `observation_only=true` response
check succeeds.

Retryable failures are transport-level `net.Error` failures and HTTP 408, 425,
429 or 5xx. Ordinary 4xx responses, TLS certificate verification failures,
invalid JSON responses, and responses that do not explicitly confirm
shadow-only observation are not retried. Context cancellation interrupts the
backoff and leaves the event queued. After the bounded attempts are exhausted,
the current and subsequent events remain on disk for a later drain invocation.

The retry loop is unit-tested for transient-then-success, stable event identity
across attempts, permanent 403 handling, cancellation, retryable/permanent
HTTP status classification, and the four-attempt ceiling. Full race tests,
`go vet`, Node Agent build and Status API build passed on OpenGate. This change
is code-only: no service was restarted, no node was enrolled, and no GER1/GER2
or live authentication/accounting path was modified.

A response-loss delivery test now exercises the full Node Agent spool client:
the test endpoint records the first event as committed and closes the
connection before returning an acknowledgement. The retry sends the same
event identity; the endpoint returns a duplicate shadow acknowledgement, and
the spool removes the event only after that second response is validated.

### WireGuard generation resolver and live-data audit

The producer must not join the peer-level accounting ledger to a generation
using only username, server, or public key. `ResolveLegacySessionGeneration`
now accepts the source event plus candidate session-history rows and requires
all of the following: exact peer accounting key derived from the candidate
public key, matching user ID and server, a valid persisted generation key,
and `started_at <= event_time <= last_update`. Exactly one candidate is
required. Zero candidates return `ErrWireGuardGenerationUnmatched`; multiple
candidates return `ErrWireGuardGenerationAmbiguous`. Both conditions are
fail-closed and must be quarantined by a future producer.

A read-only aggregate audit was run against the current OpenGate legacy
accounting/session tables. It found 2,126 GER1 and 8,228 GER2 WireGuard
Interim-Update ledger rows. Using the peer-key hash plus generation time
interval, only 7 GER1 and 1,117 GER2 rows had exactly one candidate; 1,529
GER1 and 1,865 GER2 had no candidate; 590 GER1 and 5,246 GER2 had multiple
candidates. This proves that a naive historical backfill or a producer that
chooses the latest/nearest row would silently misattribute sessions. The
producer is therefore not connected or deployed. A forward-only source
capture mechanism that persists the exact generation key alongside each
accounting event is required before safe ingestion can begin. No legacy rows,
DB schema, PHP poller, Redis state, or live authentication/accounting path
were modified during this audit.

### Forward-only WireGuard generation association

The live WireGuard accounting transaction now writes a separate
`ovl_wireguard_shadow_generation_events` association after updating the exact
`ovl_vpn_sessions` generation row and before commit. This table records the
legacy peer-scoped event key together with the generation-specific persisted
session key, a generation-scoped SHA-256 source event ID, event time and
cumulative per-generation totals. The original accounting ledger key,
`data_usage`, Redis membership, online status and quota behavior are unchanged.
The mapping is forward-only: no historical ambiguous events were backfilled.
`wireguard.ToUnifiedEventFromShadowAssociation` consumes this exact captured
association and does not infer a generation. The producer remains disconnected
until node identity/enrollment and server mapping are ready.

### WireGuard Producer identity gate

`bin/ovl-wireguard-shadow-producer-preflight.php` is a read-only prerequisite
check. It requires exactly one active server-registry mapping and exactly one
active enrolled node for every server with forward-only association rows. It
never exports or sends events. Current OpenGate state: GER2 has one association
but zero enrolled nodes; GER1 has no forward association yet. The registry has
two active `ger1` rows with different UUIDs, so GER1 identity requires explicit
resolution. The producer remains disabled until these mappings are resolved
and node enrollment is separately approved.

WireGuard preflight resolves exact active endpoint and server identity, cross-checks the legacy mapping and rejects ambiguous display names. For isolated producer operation see [offline instructions](shadow-offline.md).

## Pending GER Node bootstrap and isolated unified route

GER1 and GER2 each now have one exact-UUID `ovl_nodes` row in `pending`
state, with only the `wireguard` capability and a `/32` source CIDR matching
their observed public egress IP. Each node generated its own Ed25519 keypair;
private keys remain local and are mode 0600. The CA certificate, strict
unified-agent config and empty mode-0700 spool directory are staged, but the
Node Agent binary/service and protocol producer are not installed or started.

The 7443 Apache vhost now proxies only `/internal/unified/session-event` to a
separate Go sidecar on `127.0.0.1:7083`. The existing live Go status API on
7080 remains unchanged. The sidecar is `ovl-unified-shadow-api.service`; the
route is restricted to the GER1/GER2 public source addresses. TLS-verified
unsigned POSTs from both nodes return 401, confirming route and signature
checks without event ingestion. The WireGuard preflight remains blocked until
both pending Nodes are separately activated after signed health/replay checks.


The Node Agent binary is now installed on both GER1 and GER2 at
`/usr/local/sbin/ovl-node-agent` (root:root, mode 0750). The identical build
hash is `c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587`.
A signed synthetic Unified event probe from each node reached the endpoint and
was rejected with HTTP 401 while the Node remained pending. This confirms
TLS, local key loading, request signing and the pending-node gate. No Agent
service/process or protocol producer was started, no spool item was created,
and no accounting event was accepted.

### OpenVPN read-only dry-run CLI

cmd/ovl-openvpn-shadow-producer composes the Status Format 3 file reader,
Linux daemon-epoch resolver and Interim-only observation mapper. It requires an
explicit PID and node identity, verifies that the daemon epoch is unchanged
across the snapshot read, and emits aggregate counts only. It has no spool,
sender, timer, service or database integration. It does not infer Start or Stop
from a single status snapshot.

## RADIUS live-source audit — 2026-12-29

Read-only inspection of OpenGate FreeRADIUS configuration confirms three
existing accounting execution paths: `ovl-ocserv` calls
`ovl_ocserv_accounting`, the `ovl-l2tp` virtual server calls
`ovl_l2tp_accounting`, and the default accounting server dispatches IKEv2
packets by the pinned `NAS-Identifier` to `ovl_ikev2_accounting`. Their PHP
cores continue to own the current production accounting behavior. No unified
producer or event sender is connected to these hooks.

The three cores pass the native `Acct-Session-Id` into their legacy session
key, but they replace a missing `Event-Timestamp` with local `time()` before
legacy persistence. L2TP additionally synthesizes a missing external session
ID from username, NAS-Port and event time. These compatibility fallbacks must
not be copied into Unified ingestion: the shadow adapter must reject missing
`Acct-Session-Id` and missing source `Event-Timestamp`, preserve the exact
source values, and never substitute packet arrival time.

OCserv validates the external session ID and resolves node identity from a
pinned NAS-Identifier/NAS-IP mapping. IKEv2 requires its exact OVL
NAS-Identifier and intentionally treats `Acct-Session-Id` as stable across
IKE_SA rekeys.
L2TP currently permits the synthetic-ID fallback in its legacy core. These
are adapter inputs, not proof that the Unified producer is implemented.

The Go RADIUS identity converter and pure observation mapper are unit-tested
for OCserv, L2TP and IKEv2. `internal/adapters/radius.ToUnifiedEvent` accepts
one already-decoded record and maps it to a `nodeagent.UnifiedEvent`: it
retains the exact `Acct-Session-Id`, username, source `Event-Timestamp`,
protocol, lifecycle status and 64-bit counters assembled from Octets plus
Gigawords. It derives stable session/event UUIDs through the existing
identity adapter and validates the resulting event. Missing source identity,
source timestamp, unsupported protocol or unknown status fails closed.

This is a pure conversion boundary only. It has no RADIUS socket/exec input,
source exporter, batch poller, spool writer, network sender, timer, service or
production hook integration. It does not infer lifecycle transitions or make
quota decisions. Exact retries produce the same event; when a stable source
event ID is supplied, a changed payload retains that event ID and can be
rejected by the downstream spool's same-ID/different-bytes conflict check.
Do not modify the live FreeRADIUS hooks or PHP accounting cores as part of
this implementation.

### Offline RADIUS JSONL shadow converter

`cmd/ovl-radius-shadow-producer` is an offline, read-only converter for
controlled fixtures or an operator-supplied export. It requires `-registry`
and `-input`. The registry is a strict JSON snapshot containing explicit
`protocol`, `nas_identifier`, `node_uuid`, `server_uuid`, and `enabled` fields.
Every record is resolved by the exact protocol + NAS-Identifier + NAS-IP triple; node
identity is never supplied by an arbitrary command-line UUID or inferred from
a mutable display name. Unknown, disabled, malformed, duplicate, or ambiguous
bindings fail closed. NAS-IP is required because a protocol/NAS-Identifier can have multiple endpoint records on distinct addresses. Registry snapshots must be generated from the canonical
OpenGate `ovl_radius_endpoints`, `ovl_nodes`, and `ovl_server_registry` records
and reviewed before use; they are not automatically refreshed by the converter.
The read-only `bin/ovl-radius-source-registry-export.php --server=ger2`
command exports supported RADIUS endpoint bindings for one explicitly selected
server. It reads the three canonical tables inside a database-enforced
read-only transaction. It requires one exact active server identity, exactly
one active enrolled node, and only active endpoints with valid UUID, protocol,
NAS-Identifier and NAS-IP fields. Duplicate source triples, inactive endpoint
rows, missing node identity, or ambiguous state block the entire export; no
partial JSON is emitted. Use `--server=ger1` only after GER1 has exactly one
active enrolled node. The exporter omits credentials, `secret_ref`, accounting
records and unrelated endpoint types. It does not activate nodes, update
database state, write a spool, or send network requests. The converter itself
still has no database access or live FreeRADIUS source connection.

The input is one strict JSON object per line with `protocol`, `nas_identifier`,
`nas_ip`, `acct_session_id`, optional `source_event_id`, `username`,
`acct_status_type`, `input_octets`, `output_octets`, `input_gigawords`,
`output_gigawords`, and `event_timestamp`. Protocol values are `ocserv`,
`l2tp`, or `ikev2`. `nas_ip` is the RADIUS `NAS-IP-Address` attribute (the
NAS/endpoint address), not `Framed-IP-Address` (the VPN client's assigned
address). It is resolved together with protocol and exact `NAS-Identifier`
against the registry; missing or mismatched values are rejected.

A pure positional decoder, `radius.DecodeFreeRADIUSExecArgs`, now models the
audited 13-argument layouts for OCserv, L2TP and IKEv2. It maps numeric
`Acct-Status-Type` values 1/2/3 to Start/Stop/Interim-Update, extracts the
protocol-specific NAS-IP/NAS-Identifier and counter offsets, and requires a
valid source Event-Timestamp, username and external Session ID. It rejects an
unknown protocol, wrong argument count, missing identity/time, and malformed or
overflowing counters; it never substitutes arrival time or a synthetic session
ID. This is a tested library boundary only: it is not called by a FreeRADIUS
exec hook, PHP core, service, producer or sender, and no active configuration
was changed.

The active FreeRADIUS exec argument order was audited read-only. OCserv passes
status, username, `Acct-Session-Id`, `NAS-IP-Address`, `Framed-IP-Address`,
input/output octets, input/output Gigawords, `Acct-Session-Time`,
`Event-Timestamp`, `Calling-Station-Id`, and `NAS-Identifier`. L2TP and IKEv2
pass the same sequence except they include `NAS-Port` before `Framed-IP-Address`
and do not pass `Calling-Station-Id`. The offline JSONL source intentionally
retains only the fields needed for trusted endpoint resolution, stable session
identity, source time, lifecycle and cumulative counters. `NAS-Port`,
`Framed-IP-Address`, `Acct-Session-Time`, and `Calling-Station-Id` are not
copied into Unified events: they are not needed for this identity/counter
contract, and client address/calling-station metadata is not required for
quota accounting. This does not claim those attributes are unavailable at the
FreeRADIUS boundary.

`event_timestamp` must be the source RADIUS `Event-Timestamp`; the converter
has no arrival-time fallback. This is deliberately stricter than the legacy
PHP cores, which substitute local `time()` when that attribute is absent.
Likewise, L2TP's legacy synthetic session-ID fallback is not accepted. Unknown
fields, blank lines, invalid statuses, malformed records, oversized lines,
and batches above 10,000 records are rejected. The complete input is
validated before any JSONL Unified events are written to stdout, so a bad
later record cannot produce a partial output batch.

Example (using a prepared registry snapshot and fixture, not a live accounting
stream):

```sh
go run ./cmd/ovl-radius-shadow-producer \
  -registry ./radius-source-registry.json \
  -input ./radius-fixture.jsonl > ./unified-events.jsonl
```
The command is not installed or scheduled on OpenGate, and no FreeRADIUS
configuration or PHP accounting core is modified. Its output is for offline
inspection only; it is not delivered to the Unified Shadow API.

### RADIUS endpoint-scoped Unified identity

Registry-bound ingestion must use `DecodeAndMapFreeRADIUSExecArgs`: it decodes
the audited FreeRADIUS positional arguments, resolves the exact
(protocol, NAS-Identifier, NAS-IP-Address) triple through the trusted source
registry, verifies the resulting Node UUID, and injects the registry's
Endpoint UUID into the Unified identity. RADIUS Session UUIDs and Event UUIDs
are now namespaced by that Endpoint UUID as well as Node UUID, protocol and
Acct-Session-Id/source event identity. This is required because multiple
OCserv endpoints can share a NAS-Identifier and Node UUID while having
separate NAS IPs; equal Acct-Session-Id values across those endpoints must not
collide. The lower-level pure mapper remains useful for deterministic unit
fixtures, but production integration must use the registry-bound entrypoint.
No FreeRADIUS hook, PHP accounting core, live DB, service, producer, spool,
Agent, or authentication path was connected or changed.

The unified shadow table's internal `session_key` also includes the immutable
Unified Session UUID. This is separate from `external_session_id`: the latter
preserves the original NAS-provided Acct-Session-Id, while the internal key
prevents two trusted endpoint-scoped sessions from colliding when their
external IDs are equal. Retries of the same Session UUID remain deterministic.

#### Strict RADIUS JSON boundary and endpoint isolation

The offline JSONL converter and source registry reject duplicate object keys
(including escaped equivalents), case aliases, unknown fields, explicit nulls,
and invalid typed numeric values. Omitted optional counters retain their
existing zero defaults; this is not evidence that a source supplied a counter.
Registry-bound JSONL mapping now passes the trusted endpoint UUID into the
identity adapter, matching the FreeRADIUS exec mapping path. This changes
previous offline JSONL IDs that omitted the endpoint; do not mix old fixtures
with newly generated IDs for parity comparisons. No live hooks or delivery
are enabled by this change.

#### Source counter completeness policy

At the offline JSONL and FreeRADIUS exec decoding boundaries, distinguish
explicit zero from missing attributes. Interim/Stop observations require all
four octet/Gigaword fields; nonzero Start observations do too. Start with
only zero or omitted counters may establish a zero baseline. This conservative
policy avoids treating absent high words as a counter reset or missing final
counters as zero. It is an offline policy, not yet validated against real NAS
attribute presence: legitimate NAS packets omitting Gigawords may be rejected.
Do not enable a live producer before verifying each NAS and determining its
counter-width contract. The legacy PHP accounting path is untouched. The
low-level Record mapper still expects already validated source data.

#### Isolated RADIUS integration checklist (2026-12-30)

Run `go test -race -count=1 ./internal/nodeagent -run '^TestRadiusShadowLifecycle$'`
for the in-memory exercise. On Linux, run `python3 -I scripts/test-radius-shadow.py`
from the repository root for the database checks. This requires Go with race
support, MariaDB server and client tools, Python 3 and Redis. The runner builds
test executables and starts unprivileged services with private Unix sockets,
no TCP listeners for either database, synthetic user/node/server tables and
migration 009. When launched as root it uses runuser and nobody for the test
processes. HTTPS is confined to the test server on loopback. The runner
supplies only its temporary database to the SQL tests and removes the fixtures
afterwards. Do not supply a panel DSN.

- [x] Decode synthetic FreeRADIUS exec arguments for two Cisco endpoints,
  L2TP and IKEv2 with a common external session ID. Reject unknown NAS
  addresses and incomplete non-Start counters. Check exact 64-bit totals.
- [x] Add two concurrent OpenVPN clients sharing a name and two separate
  synthetic WireGuard generations. Reopen the disk queue after reverse-order
  ingestion. Deliver 24 events over signed TLS and replay with fresh nonces.
  Verify 24 applied entries, eight stopped sessions and committed reservations.
  Restore the disposable MariaDB dump into an empty schema, compare ordered
  dumps and recheck all five protocols. This does not cover live backups.
  Changed content under the same key returns HTTP 409 and stays queued.
- [x] Resolve the enrollment capability `cisco` for the event protocol
  `ocserv`. Nodes missing this capability are rejected. Keep the protocol
  stored as `ocserv`.
- [x] For 12 concurrent identical Starts, apply once and acknowledge 11
  duplicates. Lock the user guard before the first consistent read so a
  waiting transaction sees the winning Start under REPEATABLE READ. A new
  Start key for an existing session returns HTTP 409.
- [ ] Verify actual NAS attribute presence on Start, Interim and Stop for
  each endpoint, including explicit zero high words and source timestamps.
  The existing GER2 offline sample contains only four Starts.
- [ ] Compare per-session bytes, identity and disconnect timing against the
  legacy path on controlled sessions before enabling live delivery. No
  production hook, authentication, usage or quota change is part of this test.
