# OpenGate portable full backup

This extension provides encrypted migration bundles and a restore workflow
under Database and Backup. It does not install the base OpenGate panel.

## Requirements

Install the raw OpenGate panel and its normal services first. The source and
destination must match Ubuntu release, CPU architecture, PHP major/minor and
MariaDB major/minor. Install the matching PHP, Redis, MariaDB, Apache,
FreeRADIUS, Python cryptography, sudo, SSH client and iproute2 packages.
The local MariaDB root socket must work and the opengate database must exist.
Configure routing, DNS, firewall and remote node access for the new host.

From the repository root on the target, run:

    sudo bash opengate/full-backup/install-full-backup.sh

The installer refuses to overwrite differing managed files. It adds the
backup UI and the narrowly scoped sudo rule. It does not restore data.

## Migration

1. On the source, create and download a full backup with a strong passphrase.
   Keep the passphrase separately. Loss of the passphrase prevents recovery.
2. On the target, install the raw panel and the extension. Upload the file
   and validate it using the same passphrase.
3. Review the displayed source and target addresses. Enter an explicit IPv4
   mapping or 'keep' for each source address. Mappings affect only recognized
   configuration files. Database rows, DNS, external firewalls and remote
   node configuration are not automatically rewritten. Review these before
   activation. Conflicting existing root SSH keys are refused.
4. Confirm the target hostname and the source trust checkbox. Restore pauses
   known OVL services, makes an encrypted pre-restore backup, replaces the
   managed files and database, rebuilds the authentication cache, checks
   services and verifies SSH access to enrolled nodes. Existing sessions may
   be interrupted. Failure attempts rollback. If rollback fails, inspect the
   state and recover manually before restarting services.

Bundles contain sensitive credentials, SSH keys, certificate private keys and
subscriber data. They are encrypted using AES-256-GCM with a scrypt-derived
key. Do not commit bundles or passphrases to Git. Only restore packages from
a trusted source. Encryption authenticates possession of the passphrase; it
does not independently establish the source's identity.

CLI recovery is available to root without putting passphrases on the command
line:

    sudo /usr/local/sbin/ovl-full-backup --cli-export /secure/path/new.ovlfull
    sudo /usr/local/sbin/ovl-full-backup --cli-inspect /secure/path/new.ovlfull
    sudo /usr/local/sbin/ovl-full-backup --cli-restore /secure/path/new.ovlfull

If rollback failed and the target SSH key conflicts, root can explicitly
authorize replacing it with --cli-recover. Use this only after reviewing the
recovery bundle and retaining independent console access.

State and audit records are under /var/backups/ovl-full. The pre-restore
bundle uses the same passphrase as the incoming bundle. Root-only plaintext
working files are removed after normal completion; review temporary files
after an abrupt power loss. Full backups are retained until an administrator
removes them. This extension does not clone the OS, SSH daemon authorization,
network interfaces, external DNS or remote VPN servers. It does not restore
live sessions or copy Redis runtime caches.
