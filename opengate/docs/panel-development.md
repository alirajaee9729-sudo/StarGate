# Settings module • PHP 8.1 and MariaDB

This is a development overlay. It does not install a daemon, modify the VPN configuration, or change user accounts. The existing server and RAS handlers are outside its scope.

## Isolated staging

1. Use a disposable panel clone with a separate database, sessions and credentials. Use the existing OpenGate Smarty template and Bootstrap assets. Never point a staging clone at the production database.
2. Run `python3 scripts/stage-settings.py SOURCE NEW_PRIVATE_DIRECTORY` from the repository. The generator requires exactly one placeholder for each of the eight tabs. Review the resulting files and copy them into the test clone only. Keep the original template as a rollback copy.
3. Apply migration 010 only to the test database. Limit the web identity to SELECT and INSERT on the new table. The highest revision is the current state. No UPDATE or DELETE is needed. A duplicate revision returns HTTP 409. Restoring an older revision appends a copy of all three preference groups.
4. The collector runs separately on the panel host via CLI. It reads service states, local socket metadata, mapped nodes, archive manifests and checksums. It prints a JSON report. Provide it to staging as /var/lib/ovl-panel/settings-status.json in a protected directory outside the web root. Use a temporary file and atomic rename, with read access for the panel and no write access for the web process. Refreshing a tab reads the report and never invokes the collector. Reports older than 15 minutes are flagged. Large archives can take time to verify.
5. The existing main-admin check controls the new endpoint. POST requires a session-bound token, valid form window, exact revision and allowlisted fields. No external notifications are sent. The write window limits form validity only. It does not change sign-in sessions. Current preferences affect these eight tabs only. Search covers loaded history, with 100 revisions per request and 10 initially displayed.
6. Verify all eight tabs, blocked roles, concurrent changes and restore with the staged panel before considering release. To revert the overlay, restore the previous template and remove the three assets/handlers and PHP class from the clone. Retain the revisions for audit.

## Evidence and limits

Run `python3 scripts/test-radius-shadow.py` for disposable SQL, PHP and VPN integration. Run `python3 opengate/tests/browser.py` for Chrome with synthetic responses. Browser tests exercise the module independently of the host layout. No production session or credentials are required.

The protocol view displays registered endpoint counts and the panel OpenVPN port. It cannot infer node liveness, interface names or address pools. A pending enrollment is not an outage. The checksums cover two historical archive files only. A complete database backup, delivery notifications, live quota alarms and security policy changes are outside these controls.
