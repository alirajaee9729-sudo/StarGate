# OpenGate source audit — baseline

Audit performed against the live OpenGate source and schema (read-only inspection).

## Confirmed schema
- `server` has columns `id`, `ip`, `domain`, `name`, `port`, `ovpn_port`, `user`, `pass`, `radius_secret`, `api_ip`, `location`, and `type`.
- The current `SHOW CREATE TABLE server` output does not declare a PRIMARY KEY or UNIQUE key for `id`. This is a critical integrity concern: do not assume `id` is enforced as unique until duplicates, references, and application assumptions are audited.
- `api_ip` exists and is currently exposed in the RAS modal with the label "API IP (IPv4 عمومی)". That label conflicts with the intended private/internal control-plane address semantics and must be corrected only after all consumers are inventoried.
- `ovl_wireguard_servers` is a separate InnoDB table keyed by auto-increment `id`, with unique `server_name` and fields `endpoint`, `listen_port`, `public_key`, `enabled`. It currently uses a mutable name as its association key rather than a stable RAS reference.

## Confirmed application behavior
- RAS edit modal explicitly states the server name cannot be edited; the `name_es` input is disabled.
- RAS settings AJAX accepts `api_ip` and `radius_secret`, then calls `EditServerRAS`.
- WireGuard AJAX reads the separate `ovl_wireguard_servers` table for discovery, preferences, peer provisioning, config generation, and ZIP export.
- WireGuard preference and peer records store server identity by `server_name`; a rename or name collision can therefore affect associations unless migration compatibility is designed carefully.
- The WireGuard endpoint currently contains a fallback default server name `ger2` for requests without an explicit server selector. This is a hardcoded legacy default that must be removed or replaced with a safe explicit selection after UI/API callers are inventoried.

## Required next investigation
1. Inspect every read/write path for `server`, `ovl_wireguard_servers`, `ovl_vpn_peers`, and `ovl_vpn_sessions`.
2. Determine whether `server.id` duplicates exist and enumerate foreign-key-like references before considering a unique/primary key migration.
3. Inventory all RADIUS NAS-Identifier mappings and accounting dispatchers; do not rename NAS identity based on the display label.
4. Define a compatibility layer that resolves requests by stable RAS ID and verified private source IP.
5. Design an additive migration linking WireGuard metadata to the stable RAS ID while preserving existing peer/session rows.
6. Correct the misleading `api_ip` UI label after confirming whether current values are public or private and reviewing all consumers.

## Safety status
This was a read-only audit. No production files or database rows were changed. No secrets or credential values are included in this report.
