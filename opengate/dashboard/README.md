# StarFast dashboard deployment — 2026-12-30

OpenGate only: run python3 opengate/dashboard/install.py as root on the existing OVL PHP/Smarty installation with the ten settings tabs. Requires Python 3, systemd, PHP CLI, MariaDB root socket auth, SSH client, Asia/Tehran tzdata and www-data. The installer stores originals in a private /root/ovl-dashboard-* directory. Keep that directory with the release record. Never run the VPN installer on OpenGate.

Node side: installer/5vpl.sh 1.0.15 embeds /usr/local/sbin/ovl-dashboard-probe. For existing nodes extract only the OVL_PROBE heredoc and install root-owned 0755. GER1 and GER2 received just this executable, with no VPN restart. GER1's existing installer was backed up and updated. New installs use 10-second v3 OpenVPN status. Existing status intervals are unchanged.

Discovery: list every server, probe only active ovl_nodes by server_uuid, using private server.api_ip and pre-trusted SSH host key on port 1010. Where api_ip is missing use /etc/ovl-dashboard.json (root 0600, JSON object mapping server UUID to verified private management address). GER1 requires this local override. Preserve it in private infrastructure backups. Do not copy SSH keys or address maps into Git. Unregistered servers have unknown health. Provision SSH trust and probe before enrolling additional nodes.

OpenGate runs ovl-dashboard.timer every 30 s. The service reads local SQL and remote status in parallel. Atomic files in /var/lib/ovl-dashboard, private baseline and group-readable live.json. dashboard.php?live=1 requires an authenticated session and rejects snapshots older than 65s. Navigation retains admin-only representatives. Settings use adminpanel#tab links. Renewals partition non-trash accounts by expiry, due within 48h, later and undated. Blocked/debtor/new-today overlap. Counts are not billing permissions.

Service health is local observation, not an external login test. OpenVPN status file, WireGuard handshakes within 180s or fresh active accounting with installed key, occtl JSON, live PPP pid/interface and IKEv2 established EAP identities. Unknown is distinct from stopped and empty. User count deduplicates profile names across servers.

Traffic: Tehran midnight, decimal MB. Sum accounting event deltas for WireGuard, L2TP, IKEv2 and ocserv, plus OpenVPN state_connect completed MB and live status bytes. Never add cumulative data_usage. Completed OpenVPN directions are truncated by existing Go request mapping. Midnight baseline uses last sample. In-flight changes, stale status and missing samples can cause temporary errors. No writes to quota, session or auth tables.

Verification: php -l dashboard.php, Smarty compile all three templates, systemctl status ovl-dashboard.timer, journalctl -u ovl-dashboard.service, check anonymous HTTPS redirect to login and compare snapshot against same-cutoff SQL. At deployment 10 local service checks succeeded with zero live sessions. No live client acceptance test. Check a multi-protocol session, disconnect and midnight transition on next controlled test.

Rollback: disable --now ovl-dashboard.timer with systemctl, restore dashboard.php, template/dashboard.tpl, template/global/header.tpl and template/adminpanel.tpl from the original backup by basename. Restore previous units/collector when present, then systemctl daemon-reload. Probe is passive. No schema migration.

## Representative view
Dashboard is first for group 5. The live endpoint checks ownership using the authenticated admin ID against non-trash users.user_id on every refresh. Return only timestamp, agent flag, node names with boolean service availability, and own active rows. Zero sessions still means available. Missing or unverified health appears disconnected in this binary view. Admin view retains unknown status. Verify with separate owners and a shared test snapshot. No node changes required.
