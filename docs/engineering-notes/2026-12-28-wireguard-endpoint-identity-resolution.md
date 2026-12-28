# WireGuard endpoint-based server identity resolution

Date: 2026-12-28
Scope: OpenGate read-only inspection and preflight code update.

## Finding

The `ovl_server_registry` has two active display-name rows for `ger1`:
- legacy server ID 1, UUID `33f1d666-023c-11f2-835a-000c291a6f9a`, canonical slug `ger1-legacy-1`, legacy IP `185.129.203.147`;
- legacy server ID 4, UUID `33f1e117-023c-11f2-835a-000c291a6f9a`, canonical slug `ger1-legacy-4`, legacy IP `10.10.10.3`, API IP `185.129.203.140`.

The active WireGuard endpoint is `185.129.203.147`. Its active `ovl_radius_endpoints` mapping resolves uniquely to the UUID for legacy server ID 1, and the `server` table confirms the exact same legacy IP. GER2 endpoint `185.129.203.143` similarly resolves uniquely to legacy server ID 2. The duplicate display name is therefore not a reason to guess or merge records; do not delete, rename, or deactivate legacy server ID 4 without a separate identity decision.

## Preflight update

`bin/ovl-wireguard-shadow-producer-preflight.php` no longer queries registry by display name. It resolves each enabled `ovl_wireguard_servers.endpoint` through an active WireGuard API endpoint, then requires a unique active registry UUID whose legacy server IP exactly equals the endpoint. It next requires exactly one active enrolled Node for that UUID.

## Current read-only result

- GER1 `185.129.203.147` -> one endpoint identity match -> legacy ID 1 / `ger1-legacy-1` -> zero active Nodes -> blocked.
- GER2 `185.129.203.143` -> one endpoint identity match -> legacy ID 2 / `ger2-legacy-2` -> zero active Nodes -> blocked.
- GER2 has one forward-only association and one generation.
- GER1 has zero forward-only associations at this time.
- `ovl_nodes` has zero rows.

The gate correctly returns exit code 2 because node enrollment has not been approved/performed. It is not blocked by the duplicate `ger1` display name anymore.

## Non-actions

No Registry, alias, endpoint, Node, or server row was modified. No Node was enrolled, no credentials generated, no event exported, no spool file written, no request sent, no service restarted, and no GER1/GER2 host accessed or changed.

## Next operator gate

Before producer activation, separately approve and perform one Node enrollment for each exact server UUID using the existing node enrollment protocol. Verify returned node UUID and server UUID, then rerun the preflight. Do not enroll by display name alone.
