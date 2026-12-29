# GER2 Node activation — WireGuard shadow identity only

Date: 2026-12-28

## Scope and approval

The operator explicitly approved activation of the exact GER2 Node in the
OpenGate Unified Shadow control plane. This approval did not include starting
the Node Agent, enabling a producer/poller/timer, draining a spool, or sending
session events.

## Pre-change backup

A pre-change snapshot was written before the schema or status mutation:

- `/var/backups/ovl-ger2-node-activation-20261228T130238Z/pre-activation.json`
- Mode: `0600`; directory mode: `0700`.
- SHA-256: `785fe44342daab9209ef33e5ee5f2029ae0be07b03506fe41a0ac7b7d64f82b6`.
- Snapshot contains the complete `ovl_nodes` table, the exact GER2 server
  registry row, relevant WireGuard API endpoint metadata, and table DDL.

## Exact identity activated

- Node UUID: `e5cdaca3-eb0a-5996-b901-34bb4eadae64`
- Server UUID: `60160058-a81e-56a1-b1d3-6f5afb06457f`
- Slug: `ger2-node-01`
- Source CIDR: `198.51.100.143/32`
- Capability: `wireguard` only
- Transition: `pending` -> `active`

The one-shot root CLI command `bin/ovl-node-activate-ger2.php` locks the exact
active server registry row and GER2 node row, validates the exact slug,
capability and source CIDR, requires one matching active WireGuard API endpoint,
rejects any other active Node for the same server, then updates the status and
inserts the audit row in the same InnoDB transaction. It is not exposed as an
HTTP route. The additive migration `011_node_activation_audit.sql` creates the
operator transition audit table.

Audit row ID: `1`; actor label: `operator-approved`.

## Verification

- GER2 Node status is `active`; exactly one active Node is mapped to GER2.
- GER1 remains `pending`; no GER1 state was changed.
- WireGuard read-only preflight: GER2 is `ready-for-producer-implementation`;
  GER1 remains blocked pending its separate activation.
- Overall preflight remains `BLOCKED` because GER1 is intentionally pending.
- Unified Shadow API remains active; no service restart was performed.
- No Node Agent service/unit was created or started; no Agent process was
  started; GER2 spool remains empty.
- No protocol producer, poller, timer, VPN hook, or event delivery was enabled.
- No legacy authentication, quota, RADIUS, Redis online-membership, or `users`
  table was changed.

## Next gate

Implement and test the GER2 WireGuard shadow producer in an offline/test path
first. Live producer enablement, spool writes from real WireGuard state, and
network event delivery remain separate approval gates.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.

## Current development prerequisite

The one-shot command now requires a local /etc/ovl/ger2-activation.json
owned by root with mode 0600 in a protected directory. It must contain only
node_uuid, server_uuid and endpoint_ip as strings from the approved binding.
The command checks the exact pending node, slug, capability, source /32,
registry and endpoint. No file is generated automatically. Run the parser
test with php scripts/test-activation-scope.php without touching enrollment.
Historical approval records do not authorize any future activation.
