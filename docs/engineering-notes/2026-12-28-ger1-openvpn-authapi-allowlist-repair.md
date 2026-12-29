# GER1 OpenVPN authentication allowlist repair — 2026-12-28

## Incident
OpenVPN on GER1 completed the TLS connection but authentication failed with
AUTH_FAILED. The OpenVPN auth hook posts to the rebuilt OpenGate auth API at
10.10.10.30:7081/authapi.

The API journal recorded requests from 10.10.10.31 as denied. The runtime
allowlist contained only 10.10.10.32, which is GER2's private source address.
GER1's private source address on the same backend network is 10.10.10.31.

## Root cause
The runtime allowlist is exported every five seconds by
ovl-runtime-allowlist-export.timer from server.api_ip. GER1's api_ip was
NULL, while GER2's api_ip was 10.10.10.32. Editing the generated JSON
directly was not durable because the timer overwrote it on the next run.

## Repair
- Backed up the GER1 server row and previous runtime allowlist before change.
- Updated only server.id=1 after verifying name=ger1 and public ip=198.51.100.147.
- Set server.api_ip=10.10.10.31; verified no other server already used this value.
- Kept GER2 server.api_ip=10.10.10.32.
- The existing exporter then generated exactly 10.10.10.31 and 10.10.10.32.
- Runtime allowlist remains root:root mode 0600. The Go API's dynamic watcher loaded
  the new content without an auth API or OpenVPN restart.

Backup directory:
 /var/backups/ovl-authapi-ger1-allowlist.YN7XQa/

Files:
- server-ger1-before.json
- api-allowlist-runtime.before.json
- SHA256SUMS

## Verification
- GER1 request to /authapi with an intentionally invalid test body returned
  HTTP 400 Invalid rule, proving the request passed the IP allowlist and reached
  the auth handler (previously it returned HTTP 403).
- GER2 produced the same HTTP 400 response, confirming its allowlist access remains.
- go-auth-api.service remains active.
- GER1 openvpn@server remains active and TCP port 443 remains listening.
- No service restart was performed.
- No user credentials were submitted and no real VPN authentication success has
  yet been claimed; operator must retry the intended OpenVPN account.

## Scope and safeguards
No users table, password, RADIUS, Redis membership, VPN configuration,
OpenVPN status format, quota, session or Agent state was changed.
No GER1/GER2 Agent, poller, timer for event delivery, or producer was started.
The legacy three-slot binary allowlist patcher remains separate and its timer
remains disabled; this repair concerns only the dynamic Go auth API allowlist.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.
