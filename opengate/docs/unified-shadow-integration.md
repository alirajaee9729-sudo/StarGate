# Unified Shadow API source integration

The dedicated handler is implemented in `internal/unifiedshadowapi`. The running OpenGate source tree is `/opt/ovl-tools/rebuilt-api`; this repository's `opengate/` folder is an integration-layer source snapshot, so the runtime wiring is recorded here rather than copied as incomplete stand-alone files.

## Router wiring

Add a `UnifiedShadowHandler http.Handler` field to `statusapi.Router`. In `Router.ServeHTTP`, dispatch the exact path `/internal/unified/session-event` to this handler before the legacy allowlist path, just as the old signed accounting endpoint is dispatched. The handler itself enforces TLS, per-node CIDR, Ed25519 signature, timestamp, nonce, node/server state, and protocol capability.

## Status API construction

Construct the handler with these dependencies:

```go
unifiedShadowHandler := unifiedshadowapi.Handler{
    Nodes:  unifiedshadowapi.SQLNodeLookup{DB: db},
    Users:  unifiedshadowapi.SQLUserResolver{DB: db},
    Nonces: unifiedshadowapi.RedisNonceStore{Client: rdb},
    Store:  unifiedsession.Store{DB: db},
}
```

Attach it to the router as `UnifiedShadowHandler: unifiedShadowHandler`. Keep the old `shadowapi.Handler` and `/internal/accounting/shadow` route unchanged.

## Event identity contract

The node sends only `event_id`, `session_uuid`, `protocol`, `external_session_id`, `username`, `type`, `event_time`, optional `lease_seconds`, and byte counters. It must not send `user_id`, `server_uuid`, a node slug, or a quota value. OpenGate resolves exact binary `users.profile_name` to `users.id` and `onsession`; the node-to-server UUID comes from the active registry mapping.

The event ID is a stable UUID per source event and must be reused for retries. The session UUID is stable for one session generation. OpenVPN reconnects and WireGuard peer lease generations require new session UUIDs.

## Shadow-only Start reservations

`ReserveObservedStart` uses the per-user InnoDB guard and creates an idempotent short-lived reservation, but deliberately does not enforce capacity. Legacy active sessions have not been backfilled, so a capacity result from the partial shadow inventory cannot be used to deny or permit a real connection. The separate `ReserveCapacity` path remains available for isolated capacity-parity tests only.

## Verification

On OpenGate, the complete Go tree passed `go test -race ./...`, `go vet ./...`, and `go build ./cmd/statusapi`. The MariaDB integration test for unified session operations, including an observation reservation despite a lower configured limit, passed against the OpenGate database. No service restart or live deployment was performed.
