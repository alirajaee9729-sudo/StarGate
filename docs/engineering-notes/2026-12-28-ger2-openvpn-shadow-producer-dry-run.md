# GER2 OpenVPN Shadow Producer staging and dry-run — 2026-12-28

## Artifact
- Source build on OpenGate: `/opt/ovl-tools/rebuilt-api/bin/ovl-openvpn-shadow-producer`
- Transferred artifact archive SHA256: `b089e2f7d5ba1348e168434daa8cee55efa75c66bb15016a92026b6dd7147a03`
- Verified binary SHA256 on source and GER2: `6c9c8cdda26ecd3f114372c2364f3158e8a0b66f7553e6f1427ddc0540b88807`
- Installed on GER2 at `/usr/local/sbin/ovl-openvpn-shadow-producer`, root:root, mode 0755.
- No service or timer created.

## GER2 identity and observation
- Node UUID: `e5cdaca3-eb0a-5996-b901-34bb4eadae64`
- Node slug: `ger2-node-01`
- OpenVPN daemon PID at run: `560097`
- Status file: `/var/log/openvpn/status.log` (Status Format 3)
- Three invocations of the producer completed successfully in dry-run mode:
  1. snapshot_time `1798488158`, observed_clients 0, mapped_interim 0, delivery false
  2. snapshot_time `1798488158`, observed_clients 0, mapped_interim 0, delivery false
  3. snapshot_time `1798488168`, observed_clients 0, mapped_interim 0, delivery false
- No active client was present in these sampled status snapshots; live-session mapping still requires a controlled GER2 OpenVPN client connection.

## Safety verification
- OpenVPN service active.
- Node Agent process absent and Agent unit absent.
- Spool JSON count: 0.
- Producer is explicitly dry-run-only: it reads the local Status v3 file and proc metadata, emits counts, and has no spool, network sender, timer, service, DB, or lifecycle side effects.
- No auth, quota, RADIUS, Redis, DB, or live authentication changes.
- No `/root/5vpl.sh` changes.
- No GER1 changes in this step.
- PR remains Draft/unmerged.

Endpoint addresses and enrollment IDs in these notes are illustrative. Do not use them to configure a node.
