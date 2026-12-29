# WireGuard forward-only shadow generation association

Date: 2026-12-28
Target: OpenGate only
Status: migration applied; PHP accounting writer updated; observation-only table verified; no Unified Producer or Node enrollment.

## Safety objective

Capture the exact persisted WireGuard connection-generation key at the same InnoDB transaction boundary that updates the existing peer accounting ledger and `ovl_vpn_sessions`. Do not infer the generation later from peer key/time history. Do not change the legacy event key, usage calculation, Redis membership, authentication, quota or online policy.

## Why a separate table

`ovl_vpn_accounting_events.event_key` is unique and peer-scoped across reconnects. A direct column update on that row cannot safely represent multiple generations when the same peer-level counter fingerprint is seen again. A separate table uses both the legacy event key and the persisted generation key. Its source event ID is SHA-256 of `ovl-wireguard-shadow-v1|<generation_session_key>|<legacy_event_key>`.

## Migration

`migrations/010_wireguard_shadow_generation_events.sql` creates `ovl_wireguard_shadow_generation_events` as InnoDB. It contains:
- generation-specific `generation_session_key` copied from the exact `$sessionKey` selected/created in the existing transaction;
- `legacy_event_key` for traceability to the existing accounting row;
- generation-scoped `source_event_id` for retry-stable Unified identity;
- `user_id`, `profile_name`, `server`, `event_type`;
- cumulative per-generation `input_total_bytes` and `output_total_bytes` read back from `ovl_vpn_sessions` after its existing update;
- event time captured by the same accounting request.

Uniqueness is enforced on `source_event_id` and `(generation_session_key, legacy_event_key)`. This preserves a repeated peer event across a reconnect as a distinct shadow event without changing the existing peer ledger dedupe key.

## PHP change

`/var/www/ovs/internal-api/wg-api.php` inserts the association after the existing session insert/update and before `$pdo->commit()`. It does not change the existing `ovl_vpn_accounting_events` insert, `data_usage` update, or Redis operations. The mapping insert is `INSERT IGNORE` and is in the same InnoDB transaction. If the mapping cannot be recorded, the accounting transaction fails closed rather than committing a session update without its shadow association.

The exact deployed diff is preserved in `patches/opengate/010-wireguard-shadow-generation-association.patch`.

## Backup

`/var/backups/ovl-wireguard-forward-shadow-20261228T095646Z`
- `wg-api.php.before`
- `wireguard-core-tables.sql` (single-transaction dump of `ovl_vpn_peers`, `ovl_vpn_sessions`, `ovl_vpn_accounting_events`)
- `SHA256SUMS` verified after the change.

## Verification

- Migration created the table with InnoDB engine.
- PHP syntax: `php -l /var/www/ovs/internal-api/wg-api.php` passed.
- Shadow-table transaction test inserted a synthetic row inside a transaction and rolled it back; row count returned to the original value.
- A real subsequent GER2 accounting observation created one shadow association row. Aggregate consistency check: 1 row; missing generation session 0; missing legacy event 0; session-total mismatch 0.
- Full `go test -race ./...` passed.
- `go vet ./...` passed.
- Node Agent and Status API builds passed.
- `freeradius.service` and `ovl-wg-api.service` were active; no service restart was performed.

## Explicit non-actions

- No historical backfill.
- No change to legacy accounting event key or uniqueness.
- No change to data_usage or quota calculations.
- No Redis changes.
- No Node Agent installed or enrolled on GER1/GER2.
- No unified event sent; the new table is not yet consumed by a Producer.
- No authentication or online path changes.

## Next gate

Build a read-only OpenGate-side producer that reads this association table, maps it with `ToUnifiedEventFromShadowAssociation`, persists to the Durable Spool and sends to the Unified Shadow API only after explicit node identity/enrollment and source-server mapping are ready. Verify GER1 and GER2 separately. Do not backfill old peer-level events.
