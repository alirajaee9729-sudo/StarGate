# ⭐ StarGate — OVL Five-Protocol VPN Platform

[راهنمای نصب و همهٔ پرسش‌ها](docs/installation.md#fa) · [English installation guide](docs/installation.md#en)

**2.0.0 RC** — Fresh VM only. Start with --plan. Do not use this installer as an in-place upgrade of a running node.
[فارسی](README.fa.md) · [English](README.en.md)

StarGate is the independent OVL repository for five VPN protocols and dynamic OpenGate integration. It is intentionally separate from the BBR repository.

## Scope
- OpenVPN
- WireGuard
- Cisco-compatible SSL VPN (ocserv)
- L2TP/IPsec
- IKEv2/IPsec

## Architecture
- `installer/5vpl.sh`: VPN-node setup only. It must not contain OpenGate panel, RAS, user-management, or accounting business logic.
- `opengate/`: separate integration layer for RAS, RADIUS, accounting, APIs, migrations, and tests.
- `docs/`: deployment, architecture, and troubleshooting documentation.

## Security and compatibility rules
1. Use an immutable RAS record ID as server identity; display names and IP addresses are mutable attributes.
2. Use the private/internal address registered in RAS for node-to-OpenGate control traffic.
3. A display-name change must not alter sessions, accounting history, or user identity.
4. Discover WireGuard-capable nodes from RAS. Keep endpoint, public key, and listen-port metadata linked to the stable RAS ID.
5. Back up before production changes; use incremental migrations, lint, regression tests, staged rollout, and a rollback plan.
6. Never commit passwords, RADIUS secrets, private keys, tokens, or production credentials.

## Install
The current installer targets Ubuntu 22.04/24.04 and must be reviewed before use:
```bash
sudo bash installer/5vpl.sh --plan
```
Do not run on a production host without reviewing its effects and creating a verified backup. The installer does not configure OpenGate panel/RAS logic.

## Documentation
- [Persian guide](README.fa.md)
- [English guide](README.en.md)
- [Architecture](docs/architecture.fa.md)
- [Installation](docs/installation.fa.md)
- [Dynamic RAS/RADIUS design](docs/ras-radius.fa.md)
- [Troubleshooting](docs/troubleshooting.fa.md)

## Current baseline

Offline checks only. End-to-end testing on a new VM and panel enrollment are still required.
