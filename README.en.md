# StarGate — English Guide

[راهنمای نصب و همهٔ پرسش‌ها](docs/installation.md#fa) · [English installation guide](docs/installation.md#en)

**2.0.0 RC** — Fresh VM only. Start with --plan. Do not use this installer as an in-place upgrade of a running node.
StarGate is the independent OVL repository, separate from BBR.

## Supported protocols
OpenVPN, WireGuard, Cisco-compatible SSL VPN (ocserv), L2TP/IPsec, and IKEv2/IPsec.

## Prerequisites
- Ubuntu 22.04/24.04 and root access
- Known public and private node addresses
- Working DNS/domain where TLS is required
- Planned firewall rules and protocol ports
- RADIUS/API coordination with OpenGate
- Verified backups of configuration, certificates, keys, and relevant databases

## Safe installation
Review the script, verify the target node, record existing services and ports, back up configuration, run during a maintenance window, then test services, authentication, accounting, quota, and disconnect behavior.

```bash
sudo bash installer/5vpl.sh --plan
```

The installer manages VPN-node services only. OpenGate panel, RAS, user, and accounting logic belongs in `opengate/`.

## Dynamic RAS rules
Use an immutable RAS record ID as server identity. Display name and IP are mutable attributes. Node-to-OpenGate control traffic uses the private address registered in RAS. WireGuard discovery comes from RAS, while endpoint, public key, and listen-port metadata remain linked to the stable RAS ID.

## Production rollout
Back up first, test additive/idempotent migrations on a clone, run lint and GER1/GER2 regression tests, deploy incrementally, monitor, and keep a rollback plan.
