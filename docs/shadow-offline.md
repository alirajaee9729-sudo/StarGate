# Offline shadow producers

Use synthetic input and a separate, absolute, private directory (0700) for each daemon or node. Keep spool readers stopped while exercising crash recovery. Neither command starts a service or sends data.

* WireGuard — run ovl-wireguard-outbox with --state-dir, --node-uuid, --server-uuid and optional --limit (1 to 1000). The directory must already contain a matching epoch journal named journal.sqlite (0600, WAL). This command holds the writer lock, durably enqueues verified events in spool/ and acknowledges the journal only after enqueue. It does not collect samples or modify kernel configuration. Preserve journal, WAL and spool together. Never point it at a live journal.
* OpenVPN — the default remains a read-only status check. To opt in, pass --state-dir, --missed-before-stop (1 to 10) and --max-gap-seconds (1 to 3600) together with the existing explicit daemon parameters. The command writes spool/ and checkpoint.json. Replay the same complete snapshot after a failed checkpoint write. A changed daemon epoch requires reconciliation. Never discard the checkpoint to force progress.
* RADIUS — run python3 scripts/test-radius-shadow.py for the isolated SQL and Redis tests. No production credentials are needed.

Run go test -race -count=1 ./... and go vet ./... before review. Verify both node identities, protocol capabilities, authorized shadow-only enrollment and independent reference measurements before any real observation. Compare user, node, protocol, connection ID, cumulative byte counters, online membership and capacity decisions. Missing observations or unresolved discrepancies block migration. A service restart in production, enforcement changes and merge require separate approval.
