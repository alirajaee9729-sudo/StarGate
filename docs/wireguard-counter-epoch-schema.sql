-- DESIGN ONLY — NOT A DEPLOYABLE MIGRATION.
-- Do not execute against production until reviewed, tested on MariaDB 10.6,
-- and promoted through the approved migration process.
-- No changes to users, data_usage, RADIUS, Redis, or live accounting.

CREATE TABLE ovl_wg_counter_epochs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    node_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    epoch_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    session_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    interface_identity CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    public_key_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    start_rx BIGINT UNSIGNED NOT NULL,
    start_tx BIGINT UNSIGNED NOT NULL,
    last_rx BIGINT UNSIGNED NOT NULL,
    last_tx BIGINT UNSIGNED NOT NULL,
    start_evidence VARCHAR(32) NOT NULL,
    epoch_status VARCHAR(16) NOT NULL DEFAULT 'active',
    started_at BIGINT UNSIGNED NOT NULL,
    closed_at BIGINT UNSIGNED DEFAULT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_wg_epoch_identity (server_uuid, node_uuid, epoch_uuid),
    KEY idx_wg_epoch_peer_status (server_uuid, node_uuid, public_key_hash, epoch_status),
    KEY idx_wg_epoch_session (session_uuid),
    CONSTRAINT chk_wg_epoch_status
      CHECK (epoch_status IN ('active', 'closed', 'uncertain')),
    CONSTRAINT chk_wg_epoch_evidence
      CHECK (start_evidence IN ('confirmed_peer_add', 'baseline_only', 'reconciled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE ovl_wg_counter_epoch_events (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    node_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    event_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    epoch_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    event_type VARCHAR(16) NOT NULL,
    input_bytes BIGINT UNSIGNED NOT NULL,
    output_bytes BIGINT UNSIGNED NOT NULL,
    delta_input_bytes BIGINT UNSIGNED DEFAULT NULL,
    delta_output_bytes BIGINT UNSIGNED DEFAULT NULL,
    event_time BIGINT UNSIGNED NOT NULL,
    payload_sha256 CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    observation_state VARCHAR(16) NOT NULL DEFAULT 'accepted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_wg_epoch_event (node_uuid, event_id),
    KEY idx_wg_epoch_event_order (epoch_uuid, event_time, id),
    KEY idx_wg_epoch_event_state (observation_state, created_at),
    CONSTRAINT chk_wg_epoch_event_type
      CHECK (event_type IN ('start', 'interim', 'stop')),
    CONSTRAINT chk_wg_epoch_event_state
      CHECK (observation_state IN ('accepted', 'duplicate', 'quarantined'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE ovl_wg_epoch_quarantine (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    node_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    event_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    epoch_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin DEFAULT NULL,
    reason_code VARCHAR(48) NOT NULL,
    payload_sha256 CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    payload_json LONGTEXT NOT NULL,
    resolved_at TIMESTAMP NULL DEFAULT NULL,
    resolution_note VARCHAR(255) DEFAULT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_wg_quarantine_event (node_uuid, event_id),
    KEY idx_wg_quarantine_open (resolved_at, created_at),
    KEY idx_wg_quarantine_reason (reason_code, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Receiver transaction contract:
-- 1) Validate node registry and payload signature before opening the DB transaction.
-- 2) INSERT event ledger row; on duplicate, compare payload_sha256 exactly.
-- 3) SELECT matching epoch FOR UPDATE.
-- 4) START must establish epoch state and initial baseline; baseline_only never
--    charges bytes observed before the first trustworthy baseline.
-- 5) INTERIM requires active epoch and monotonic counters; compute deltas only
--    against this epoch's last_rx/last_tx.
-- 6) Regression, unknown epoch, identity mismatch, or conflicting duplicate:
--    write quarantine record and do not update epoch counters.
-- 7) Update epoch last counters and event ledger in the same InnoDB transaction.
-- 8) Commit before returning observation_only=true.
-- 9) This schema is shadow-only. It must not be joined into live quota updates.
--
-- Rollback design: DROP the three tables above only after verifying they contain
-- no required audit evidence. Never drop or alter legacy accounting tables.
