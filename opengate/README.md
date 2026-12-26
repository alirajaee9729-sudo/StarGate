# OpenGate integration layer

This directory contains OpenGate-side changes only. It is intentionally separate from `installer/5vpl.sh`.

## Planned modules
- `migrations/`: additive, idempotent database migrations with rollback notes.
- `php/`: shared RAS identity resolution and protocol/accounting integration.
- `templates/`: RAS display-name and protocol-aware UI changes.
- `tests/`: schema, PHP lint, RADIUS identity, WireGuard discovery, and GER1/GER2 regression checks.

## Deployment gate
No production deployment is authorized by the presence of these files. Before changing OpenGate:
1. inventory exact live source and schema;
2. create and verify file/database backups;
3. implement compatibility-first changes;
4. run PHP lint and database migration tests;
5. verify existing GER1 and GER2 authentication, accounting, quotas, and disconnect behavior;
6. stage rollout and document rollback.

The immutable RAS primary key is the identity. Display names are labels only. Private RAS IP is the control-plane address. WireGuard server discovery must be derived from RAS, with technical endpoint/public-key/listen-port metadata linked by RAS ID.
