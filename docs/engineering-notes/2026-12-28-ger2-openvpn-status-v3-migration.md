# GER2 OpenVPN Status Format 3 migration — 2026-12-28

## Scope
Prepared GER2 OpenVPN's status output to match the Status Format 3 reader already deployed and validated on GER1. This was a configuration-only migration.

## Change
- Active systemd unit: `openvpn@server`
- Active config path confirmed from the process argv: `/etc/openvpn/server.conf`
- Added exactly one directive immediately after the existing status path:
  ```
  status /var/log/openvpn/status.log
  status-version 3
  ```
- The separate `/etc/openvpn/server/server.conf` file was not modified; systemd's active process does not load it.

## Backup
- Directory: `/var/backups/ovl-openvpn-status-v3-20261228T195351Z`
- File: `server.conf.before`
- Backup SHA256: `701d464f878ad6f4041739d3fa70bba51d2ebee25c74112839358ad3b0dc4ee3`
- Backup checksum verification passed.

## Restart and validation
- Restarted `openvpn@server` on GER2.
- Service returned `active/running`.
- MainPID changed from `2096054` to `560097`.
- TCP listener on `*:443` remained present.
- `/var/log/openvpn/status.log` emitted Status Format 3 with `TITLE`, `TIME`, `HEADER CLIENT_LIST`, `HEADER ROUTING_TABLE`, and terminal `END`.
- GER1 was rechecked and remains active with `status-version 3`; its status file is also Format 3.

## Safety boundary
- No authentication path, user/quota accounting, RADIUS, Redis, or database changes.
- No Node Agent started, no producer deployed to GER2, no spool writes, poller, timer, or event delivery enabled.
- No changes to `/root/5vpl.sh`; GER1 script checksum remains unchanged.
- PR remains Draft and unmerged.
