# GER1 OpenVPN Status v3 reader hardening — 2026-12-28

## Observation

On GER1, OpenVPN Status v3 snapshots were intermittently observed as empty while the daemon rewrote the status file. Complete snapshots were also observed, and two complete samples ten seconds apart showed increasing cumulative server counters:

- RX: 10,073,602 → 10,120,654 bytes (+47,052)
- TX: 63,364,294 → 64,014,002 bytes (+649,708)

The dry-run producer parsed one active client in successful samples. No client identifiers or addresses are recorded in this note.

## Change

The OpenVPN shadow producer CLI default was increased from five attempts at 200 ms to ten attempts at one second. This gives a bounded observation window of up to nine seconds while preserving explicit operator overrides and the existing upper bounds.

Added a reader test that models an empty/truncated status file for 1.5 seconds before a complete Status v3 snapshot becomes available. The reader continues to fail closed when no complete stable snapshot is observed within the configured retry budget.

## Validation

- Focused OpenVPN adapter and producer CLI race tests passed.
- Full `go test -race -count=1 ./...` passed.
- Full `go vet ./...` passed.
- Producer CLI rebuilt successfully.
- GER1 dry-run after deployment returned valid summaries with `delivery=false`; sampled snapshots at those moments had zero active clients.
- GER1 OpenVPN service remained active; Node Agent remained absent/inactive.

## Safety boundary

No OpenVPN config, service, authentication, quota, RADIUS, Redis, database, spool, sender, timer, or event-delivery path was changed. GER2 was untouched. `/root/5vpl.sh` was unchanged. PR #1 remains Draft and unmerged.
