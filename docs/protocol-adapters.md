# Protocol adapter contracts and migration inputs

The Go accounting core accepts only canonical cumulative byte snapshots:
node UUID/slug, protocol, stable session ID, exact panel profile name,
Start/Interim-Update/Stop, cumulative input/output bytes and source time.
OpenGate resolves the user ID; nodes should normally omit user_id.
Adapters translate native protocol records into this contract. They do not
make quota decisions. Pure converters exist under internal/adapters for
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
node UUID, persisted session generation and counter reset semantics. The
small existing event/session aggregate discrepancy accepted by the operator
is not a reason to rewrite the live path.

The future producer must read the persisted ovl_vpn_sessions.session_key for
the continuous online period and reuse a stable source event key. It must not
recreate session identity from a public key, handshake timestamp or poll time.

## Cisco / OCserv, L2TP and IKEv2

Current source is the FreeRADIUS accounting exec adapter. Preserve exact
Acct-Session-Id, NAS identity, username, Start/Interim/Stop and full input/
output octet counters. Combine Gigawords with 32-bit octet counters before
producing uint64 byte snapshots. Keep protocol namespaces distinct.

## Unified RADIUS identity adapter

The session UUID is scoped by immutable node UUID, protocol and exact
Acct-Session-Id, so Start, Interim-Update and Stop share one session UUID.
The event UUID is deterministic across retries when a stable producer event
ID is supplied. Standard RADIUS Accounting does not define a universal
per-packet event UUID; the fallback fingerprint uses source Event-Timestamp,
status, username and cumulative counters (including Gigawords). Two
semantically distinct observations with identical values and same-second
timestamps are indistinguishable; a producer-native stable event ID is
preferred. Missing Acct-Session-Id or Event-Timestamp must be rejected.

The legacy L2TP fallback that fabricates an external ID from username,
NAS-Port and event time is not valid for unified identity and remains
untouched in the live path.

## OpenVPN status identity

GER1 and GER2 currently run OpenVPN 2.6.19 with duplicate-cn enabled. Their
observed status file is traditional format v1 and current hooks do not
provide stable per-connection IDs. Status v1 lacks Client ID and Peer ID.
The pure Status v3 parser requires those fields plus connection start epoch
and cumulative counters. Identity derivation also includes immutable node
UUID, OS boot ID and OpenVPN process start ticks to separate daemon restarts.
Enabling status-version 3 requires a separate backup and explicit approval
for config change and service restart. No such change has been made.

## WireGuard generation identity

The legacy poller persists one ovl_vpn_sessions.session_key per continuous
online period. The adapter requires this persisted generation key and a
stable event source key. Reconnect after a stopped/stale period creates a
new generation; handshake rekey within a continuously active period does
not. A future producer must read the persisted row rather than regenerate
the key from current poll time or handshake.

## Durable unified node-agent spool (shadow only)

UnifiedSpool is a disk-backed outbox. spool-send-unified validates and
persists the incoming event before network delivery. Each event is a 0600
JSON file in a 0700 directory. The implementation writes a temporary file,
fsyncs it, links it into place without replacing an existing event, then
fsyncs the directory. Re-enqueueing the same event ID and identical payload
is idempotent; changed payload under the same ID is rejected.

drain-unified retries pending events in source event-time order. Equal-time
events are ordered Start, Interim, Heartbeat, Stop, then event ID. A Linux
flock lock serializes drainers so only one process can send/ack a spool at a
time. A file is removed only after a valid response explicitly confirms
ok=true and observation_only=true. Network, TLS, HTTP, decoding or acknowledgement
failures leave the event on disk. Corrupt queue files fail closed.

The server-side event ledger is the second idempotency boundary: if the
server commits but the response is lost, the node retries the same event ID
and payload. The ledger must return an idempotent acknowledgement and must
reject reuse of an event ID with a changed payload.

CLI examples:

```sh
ovl-node-agent spool-send-unified --config /etc/ovl-unified-node-agent.json \
  --spool-dir /var/lib/ovl-node-agent/spool < event.json
ovl-node-agent drain-unified --config /etc/ovl-unified-node-agent.json \
  --spool-dir /var/lib/ovl-node-agent/spool
```

This implementation has only been built and tested on OpenGate. It has not
been installed or executed on GER1/GER2; no node has been enrolled and no
live VPN/accounting path has changed.

## Migration rule

Adapters run in shadow mode first. No adapter may write into data_usage,
ovl_vpn_sessions, ovl_vpn_accounting_events, Redis online sets or quota fields
through the shadow path. Only after per-user/protocol byte parity and
lifecycle tests pass can a protocol-specific cutover be approved.
