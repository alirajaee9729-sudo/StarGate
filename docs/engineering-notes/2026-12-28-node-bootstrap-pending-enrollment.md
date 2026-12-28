# GER1/GER2 pending Node bootstrap

Date: 2026-12-28
Scope: OpenGate control plane and local GER bootstrap; shadow-only.

## Identity and enrollment

Two nodes were created with explicit server UUID mappings and `pending` status:

- GER1 `ger1-node-01`, node UUID `da2943b6-e5ac-4a5e-971d-4660849e3ebb`, server UUID `33f1d666-023c-11f2-835a-000c291a6f9a`, source `185.129.203.147/32`.
- GER2 `ger2-node-01`, node UUID `efa3fdb3-fa6a-49c0-9a63-4d7686806a51`, server UUID `33f1db00-023c-11f2-835a-000c291a6f9a`, source `185.129.203.143/32`.

Both have only the `wireguard` capability. The local Ed25519 keypair on each
node was generated independently. The 64-byte Go private key encoding is
stored at `/etc/ovl/unified-node.key` with mode 0600; the local public metadata
file is `/etc/ovl/node-enrollment-public.json` with mode 0600. Public key
values are deliberately omitted from this repository. Keypair consistency
was verified locally. Neither private key was copied off its GER node.

The pending rows were inserted in individual SQL transactions after locking
and checking the exact active server registry UUID. `ovl_nodes` now has two
pending and zero active rows. The preflight remains blocked, as intended.

## TLS and ingestion route

The existing self-signed OpenGate API certificate (`185.129.203.142` SAN) was
copied to each GER as `/etc/ovl/opengate-node-ca.crt`, mode 0644. The unified
agent config is `/etc/ovl/unified-node-agent.json`, mode 0600, pointing to
`https://185.129.203.142:7443/internal/unified/session-event`. The durable
spool directory `/var/lib/ovl-node-agent/spool` exists with mode 0700.

The previous 7443 Apache catch-all sent requests to the legacy PHP service on
7082. The unified path is now explicitly proxied to a new isolated Go sidecar
on `127.0.0.1:7083`. The live `go-status-api.service` on 7080 was not replaced
or restarted. The new `ovl-unified-shadow-api.service` is enabled and active.
Apache config was backed up before each edit, validated with `apachectl
configtest`, and gracefully reloaded. The exact unified route is restricted to
the two GER public source IPs.

From both GER nodes, a TLS-verified POST with `{}` returned HTTP 401 from the
Go handler. This confirms route reachability and expected signature rejection;
no event was accepted or written. A GET returned 405, as the handler is POST
only. The existing route's TLS CA fingerprint is recorded in Termalin audit;
no private TLS key was accessed or copied.

## Current limitations and safety

- Node Agent binary is not installed on either GER; no systemd Agent unit,
  producer, polling timer, or protocol hook was installed or started.
- Node rows remain pending; signed events are rejected until separate
  activation. No activation endpoint exists.
- No WireGuard or OpenVPN service was restarted or reconfigured.
- No accounting, quota, Redis online-set, or user table was modified.
- No unified event was sent; the spool directories are empty.
- GER3 and other servers were not touched.

## Validation

- TLS verification succeeded from both GER nodes.
- Both local keypairs matched their stored public keys.
- Private key mode 0600; agent config mode 0600; spool directory mode 0700.
- Both pending rows verified against exact server UUID and source host CIDR.
- Preflight reports one active server identity per GER but zero active Nodes;
  it exits blocked as intended.
- The sidecar route returns 401 for unsigned test POSTs, proving routing and
  signature gate without a successful ingestion.
