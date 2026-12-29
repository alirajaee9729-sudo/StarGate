# OpenVPN StatusAPI data_usage update scoping (2026-12-29)

## Root cause

The live `down_client` persistence path used a count query scoped only by
`profile_name` and `server`. If any protocol row existed for that user and
server, the update branch ran an UPDATE with the same two predicates. Because
`data_usage` contains multiple rows per profile/server across protocol types,
one OpenVPN disconnect could overwrite `br`, `bs`, and `date_update` across
WireGuard, L2TP, IKEv2, OCserv, and other rows while incrementing each row's
`total`.

The GER2 snapshot contained 224 WireGuard rows for user 785 with the same
`br=5`, `bs=32`, and `date_update`, plus matching cross-protocol rows at
the same timestamp. The Go StatusAPI service was the live writer for the
`down_client` path. This pattern matched the unscoped SQL predicates.

## Fix

Both the existence check and update now include all four identity dimensions:
`profile_name`, `server`, `cust_id`, and the verified legacy StatusAPI
`type='true'`. If no exact legacy StatusAPI row exists, the code inserts one
instead of modifying unrelated protocol rows.

The insert/update argument builders and SQL-store tests were updated to verify
the extra predicates and exact argument order. No schema change was made.

## Validation and deployment

- Full `go test -race -count=1 ./...`: passed.
- `go vet ./...`: passed.
- Rebuilt `bin/statusapi` SHA256:
  `a973a394f19f3a50e545fa90882281a60c0b0adb9c02f433cacdff32c050427a`
- `go-status-api.service` restarted and returned to active/running.
- Local HTTP method probe returned 405 Method Not Allowed, confirming the
  listener is responding; no synthetic accounting event was sent.
- Production binary backup:
  `/var/backups/ovl-statusapi-deploy-20261228T222337Z/statusapi.before`
- Source backup:
  `/var/backups/ovl-statusdb-scope-fix-20261228T222306Z/`

## Data preservation

No historical `data_usage` rows were changed, deleted, or recomputed. The
existing cross-protocol rows remain as-is for a separately approved
reconciliation. No RADIUS, WireGuard, Redis membership, quota, authentication,
or Node Agent behavior was intentionally changed. The new path prevents future
OpenVPN disconnect writes from touching unrelated protocol rows.
