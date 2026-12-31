# OpenGate database backup and restore

The panel uses a root-only controller via a narrowly scoped sudo rule. The
signing key lives on OpenGate and must never be committed. Downloads contain
credentials and subscriber data. Store them securely.

The controller creates a full SQL gzip backup, locks non-InnoDB tables for
the duration of the dump, and tests restoration in a temporary schema.
The InnoDB dump uses a consistent transaction. The lock can briefly delay
writes. Existing backups made before locking was added may have weaker
consistency guarantees.

Uploads are limited to 128 MiB compressed or plain and 512 MiB expanded.
Single-schema SQL and gzip are supported. External SQL is executed with a
restricted temporary account in an isolated schema, then checked against the
current schema and foreign keys and re-exported. Dumps containing USE of
another database, unsupported objects, or a different schema are rejected.
Signed panel exports require the original signing key.

Restore requires explicit confirmation. The worker pauses known OVL writers,
creates and validates a pre-restore backup, imports the selected backup, and
synchronizes the authentication Redis cache. Import failure triggers rollback
to the pre-restore backup. If rollback fails, services remain stopped for
manual recovery. Monitor restore-state.json and audit.jsonl in
/var/backups/ovl-db. No restore is performed during installation or testing.
