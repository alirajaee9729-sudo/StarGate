# WireGuard endpoint-based server identity resolution

Date: 2026-12-28
Scope: OpenGate read-only inspection and preflight code update.

## Finding

The active WireGuard endpoint is `198.51.100.147`. Its active `ovl_radius_endpoints` mapping resolves uniquely to the UUID for legacy server ID 1 (`ger1-legacy-1`), and the `server` table confirms the exact same legacy IP. GER2 endpoint `198.51.100.143` similarly resolves uniquely to legacy server ID 2. The obsolete duplicate legacy server ID 4 and its related alias and server row were subsequently removed on explicit operator request; only the exact UUID/ID 4 records were deleted.

## Preflight update

`bin/ovl-wireguard-shadow-producer-preflight.php` no longer queries registry by display name. It resolves each enabled `ovl_wireguard_servers.endpoint` through an active WireGuard API endpoint, then requires a unique active registry UUID whose legacy server IP exactly equals the endpoint. It next requires exactly one active enrolled Node for that UUID.

## Current read-only result

- GER1 `198.51.100.147` -> one endpoint identity match -> legacy ID 1 / `ger1-legacy-1` -> zero active Nodes -> blocked.
- GER2 `198.51.100.143` -> one endpoint identity match -> legacy ID 2 / `ger2-legacy-2` -> zero active Nodes -> blocked.
- GER2 has one forward-only association and one generation.
- GER1 has zero forward-only associations at this time.
- `ovl_nodes` has zero rows.

The gate correctly returns exit code 2 because node enrollment has not been approved/performed. It is not blocked by the duplicate `ger1` display name anymore.

## Removal of obsolete duplicate record

After explicit operator approval, exactly these three rows were deleted on OpenGate:
- `server`: `id=4` and exact target `server_uuid`;
- `ovl_server_registry`: `legacy_server_id=4` and exact target `server_uuid`;
- `ovl_server_aliases`: `id=4` and exact target `server_uuid`.

Pre-delete inspection found no dependent RADIUS endpoint, Node, shadow session/event, unified session/decision, or identity outbox rows for that UUID. A protected backup of all three exact rows was created and SHA-256 verified at `/var/backups/ovl-remove-ger1-legacy-id4-20261228T101337Z/target-rows.json`. Post-delete checks confirmed zero remaining rows for all three exact targets. The active GER1 mapping (legacy ID 1) and GER2 mapping (legacy ID 2) remain intact. No other server rows were touched.

No Node was enrolled, no credentials generated, no event exported, no spool file written, no request sent, no service restarted, and no GER1/GER2 host accessed or changed.

## Next operator gate

Before producer activation, separately approve and perform one Node enrollment for each exact server UUID using the existing node enrollment protocol. Verify returned node UUID and server UUID, then rerun the preflight. Do not enroll by display name alone.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.
