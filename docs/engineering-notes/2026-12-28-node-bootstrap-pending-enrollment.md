# GER1/GER2 pending Node bootstrap

Date: 2026-12-28
Scope: OpenGate control plane and local GER bootstrap; shadow-only.

## Identity and enrollment

Two nodes were created with explicit server UUID mappings and `pending` status:

- GER1 `ger1-node-01`, node UUID `2b4f7d68-1c36-5911-a0cd-793bf30ffad6`, server UUID `c9007325-7bcb-54f2-b4d0-0842257e20d9`, source `198.51.100.147/32`.
- GER2 `ger2-node-01`, node UUID `e5cdaca3-eb0a-5996-b901-34bb4eadae64`, server UUID `60160058-a81e-56a1-b1d3-6f5afb06457f`, source `198.51.100.143/32`.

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

The existing self-signed OpenGate API certificate (`198.51.100.142` SAN) was
copied to each GER as `/etc/ovl/opengate-node-ca.crt`, mode 0644. The unified
agent config is `/etc/ovl/unified-node-agent.json`, mode 0600, pointing to
`https://198.51.100.142:7443/internal/unified/session-event`. The durable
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

- Node Agent binary is installed at `/usr/local/sbin/ovl-node-agent` on both
  GER nodes, root:root mode 0750, SHA-256
  `c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587`.
  No Agent systemd unit/process, producer, polling timer or protocol hook was
  installed or started.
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
- The installed Agent on each GER loaded its strict config and local private
  key, then sent a synthetic signed `send-unified` probe. Both received HTTP
  401 because their Node records are pending. This verifies TLS, signing and
  the pending-node gate; no event was accepted or written.
- Both spool directories remain empty; no Agent process or service exists.

## Node Agent binary staged and installed (same day)

The initial attempt to move the binary using SFTP base64 timed out. A
short-lived, one-use Termalin upload link was then created for each GER. The
binary was streamed directly from OpenGate to each GER via the Termalin
transfer service; both transfers reported `done`, 5,029,888 bytes and the
same SHA-256:

`c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587`

The file was verified on each GER using `sha256sum -c`, then installed as
`/usr/local/sbin/ovl-node-agent`, root:root mode 0750. Running the CLI's
`drain-unified` command against each node's strict config and empty spool
returned `{"ok":true,"acknowledged":0}`. This validates CLI startup, config
parsing and spool initialization without sending a network event or loading a
protocol producer. The private key files were independently verified earlier
against their corresponding public keys and remain mode 0600.

No systemd unit or running Agent process exists on either GER. No producer,
poller, timer, VPN hook, RADIUS/accounting path, or live authentication/quota
logic was installed or changed. Both spools contain zero event JSON files.

The CLI help banner uses a legacy sample config path, but the explicit
`--config /etc/ovl/unified-node-agent.json` invocation is accepted and passed
successfully. Do not copy the help banner's sample path over the staged config.

Next gate: implement and test signed health challenge/nonce replay validation
and a narrowly scoped node activation path before any signed event delivery.

## Node Agent binary staged and local CLI validation (follow-up)

The stripped Linux Node Agent was built on OpenGate from the current source
and transferred to both GER nodes in 100 KB SFTP chunks. Every chunk's SHA-256
was checked against the source chunk before assembly. The assembled gzip
SHA-256 was `b23d31a414024741d6700243518af93cea73615a7898c59932093ff71c21b344`;
the decompressed binary SHA-256 on both nodes is
`c0a5b72c19fb4216f18a4e3bd10bdcde15b89270f4d6bb487529534e19252587` (5,029,888
bytes). It is installed at `/usr/local/sbin/ovl-node-agent`, root:root, mode
0750.

The CLI help was inspected. The `drain-unified` command was run once on each
node against its existing strict config and empty durable spool. Both returned
`{"ok":true,"acknowledged":0}`. This validates binary execution, config/key
loading, spool opening and empty-queue handling without making an HTTP request
or sending any event. Spool directories remained empty. No systemd Agent unit,
producer, poller, timer or hook was installed or started. Both Nodes remain
pending. VPN service status was unchanged by this work.

## Signed health challenge verifier (contract-only)

Added `internal/nodeenrollment/challenge.go` and tests. The verifier creates
short-lived node/server-bound challenges and checks a canonical Ed25519-signed
health response, exact nonce and UUID binding, expiry, supported capabilities,
and tamper rejection. `go test -race ./internal/nodeenrollment ./internal/nodeauth`
and `go vet` for both packages passed.

Safety boundary: this is a package-level verification contract only. It is not
registered on any HTTP mux, does not claim nonces in Redis, does not change
`ovl_nodes.status`, and does not activate or start either Node Agent. Before
production use, add server-side challenge persistence, atomic one-time nonce
claim, a dedicated health endpoint, rate limits, audit records, and a distinct
operator-approved activation path. Existing unified event endpoint remains
pending-only because both Nodes are still pending.

## Live health challenge endpoint and atomic replay protection

Added `internal/nodeenrollment/http.go`, wired the pending-only handler into
`cmd/statusapi/main.go` and `internal/statusapi/http.go`, and proxied the two
exact routes through the TLS Apache vhost on OpenGate. Redis stores each
challenge with a 60-second TTL and uses a Lua compare-and-delete script for
atomic one-time consumption. The handler validates registered public key,
node/server binding, source CIDR, pending state, active server, response
capabilities and signature before consuming the challenge. Health responses
are observation-only and do not activate nodes.

Validation: full `go test -race ./...`, `go vet ./...`, Node Agent and Status
API builds passed before final deployment; focused race tests and vet passed
after the final capability subset check. The exact Redis Lua operation returned
1 on first consume and 0 on replay. Challenge issuance was tested from GER1
and GER2 over TLS; both returned HTTP 200 with correct UUID bindings and 60s
TTL. Status API and Apache are active after controlled restart/reload.

Safety: no Node Agent service, poller, producer, VPN hook or VPN daemon was
started/restarted. No persistent GER1/GER2 files were changed; `/root/5vpl.sh`
was inspected and its hash remained unchanged. Both DB nodes remain pending.

## Node Agent signed health-check client

Added `internal/nodeagent/health.go` and `health_test.go`, plus the
`ovl-node-agent health-check` CLI command. The client uses the configured
OpenGate HTTPS host and existing CA/private key, requests a node-bound
challenge, verifies UUID/lifetime binding, signs canonical HealthResponse JSON
with Ed25519, and checks the observation-only acknowledgement and UUID pair.
TLS integration test validates the complete challenge/response round-trip and
server-side signature verification. Duplicate/unsupported capability values
are rejected. `go test -race ./...`, `go vet ./...`, and both Agent/Status API
builds passed.

Installer `/root/5vpl.sh` on GER1 was backed up and updated to version 1.0.14.
It can install a matching `ovl-node-agent-linux-amd64` bundle placed beside the
script, preserves an existing binary, prints the manual health-check command,
and deliberately does not enable/start an Agent service. `bash -n` passed.
No Agent binary was replaced on GER1/GER2 and no health-check was run there in
this step; the binary distribution is a separate controlled deployment step.

## Controlled GER1/GER2 Agent binary rollout and live health proof

Built a stripped static Linux/amd64 Node Agent (`CGO_ENABLED=0`, `-trimpath`,
`-ldflags '-s -w'`) with SHA256:
`7073bbb9c1853cb9d56dd133e4e00628d9e587b464896dda8461e023522f0214`.
The binary was transferred to GER1 and GER2, hash-verified before installation,
and installed at `/usr/local/sbin/ovl-node-agent`. A copy was also staged at
`/root/ovl-node-agent-linux-amd64` on each server for the optional 5vpl bundle
hook. The previous binary was backed up under
`/var/backups/ovl-node-agent-pre-health-20261228T115635Z` on each node.

Ran the one-shot signed health check on both nodes using their existing
`/etc/ovl/unified-node-agent.json` and the registered capability `wireguard`.
Both returned `ok=true`, `observation_only=true`, and the exact expected
Node UUID and Server UUID. The OpenGate registry was re-read afterward:
both Nodes remain `pending` and capabilities remain `['wireguard']`.

Safety verification: no Node Agent systemd service exists or was started;
no VPN service was restarted; existing VPN daemons remain active. No producer,
spool drain, auth, quota or RADIUS path was started or modified. GER1
`/root/5vpl.sh` remains v1.0.14 with SHA256
`83feb700eacc3ca422ec1c916e0de8973c91415184b916d6f1038e8bde5acd26`.
The matching binary is staged beside it so a later installer run can install
that exact version. GER2 has no `/root/5vpl.sh` and was not modified for it.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.
