# Migrations

Only additive, idempotent migrations are accepted initially. Each migration must document preconditions, affected tables, uniqueness constraints, rollback, and compatibility with existing GER1/GER2 records. Never drop or rewrite live session/accounting data as part of a display-name or RAS identity change.

`009_unified_session_control_plane.sql` is self-contained: it creates the
shadow session and shadow decision tables before the event ledger that has a
foreign key to the session table. `CREATE TABLE IF NOT EXISTS` keeps it
idempotent for installations where those tables were provisioned earlier.
Before applying to an existing installation, compare `SHOW CREATE TABLE` for
all five `ovl_unified_*` tables; do not use this migration to rewrite or
reconcile existing data. The migration is source-only in this change and has
not been applied to GER1, GER2, or OpenGate.
