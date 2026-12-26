# Migrations

Only additive, idempotent migrations are accepted initially. Each migration must document preconditions, affected tables, uniqueness constraints, rollback, and compatibility with existing GER1/GER2 records. Never drop or rewrite live session/accounting data as part of a display-name or RAS identity change.
