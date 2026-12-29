-- OVL Unified Session Engine - control plane foundation.
-- SHADOW ONLY: no production authentication, quota, Redis membership or VPN
-- service reads these tables. The legacy users table is intentionally not
-- altered (it is MyISAM and cannot provide transactional row locks).
--
-- Every capacity decision for one user must lock exactly one guard row inside
-- an InnoDB transaction before counting active sessions/reservations.
CREATE TABLE IF NOT EXISTS ovl_unified_user_guards (
  user_id BIGINT UNSIGNED NOT NULL,
  lock_version BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- A pending reservation represents an in-flight admission attempt. Only
-- pending, unexpired rows count in addition to ACTIVE session rows. Committed
-- reservations are historical/idempotency records and must not be double
-- counted with their corresponding session row.
CREATE TABLE IF NOT EXISTS ovl_unified_capacity_reservations (
  reservation_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  session_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  reservation_state ENUM('pending','committed','released','expired') NOT NULL DEFAULT 'pending',
  configured_limit INT UNSIGNED NOT NULL,
  lease_expires_at BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (reservation_uuid),
  UNIQUE KEY uq_ovl_capacity_session (session_uuid),
  KEY idx_ovl_capacity_user_state_lease (user_id,reservation_state,lease_expires_at),
  KEY idx_ovl_capacity_lease (reservation_state,lease_expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Canonical shadow session inventory. This table is intentionally separate
-- from the legacy users/session/accounting tables and is never authoritative
-- for live authentication while shadow observation is enabled.
CREATE TABLE IF NOT EXISTS ovl_unified_shadow_sessions (
  session_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  session_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  username VARCHAR(128) NOT NULL,
  protocol ENUM('openvpn','wireguard','ocserv','l2tp','ikev2') NOT NULL,
  server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  node_uuid CHAR(36) NOT NULL,
  external_session_id VARCHAR(128) NOT NULL,
  device_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin DEFAULT NULL,
  state ENUM('observed','active','stopped','expired','rejected','unknown') NOT NULL DEFAULT 'observed',
  started_at BIGINT UNSIGNED NOT NULL,
  last_seen_at BIGINT UNSIGNED NOT NULL,
  stopped_at BIGINT UNSIGNED DEFAULT NULL,
  lease_expires_at BIGINT UNSIGNED DEFAULT NULL,
  last_input_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  last_output_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  total_input_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  total_output_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  source_event_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (session_uuid),
  UNIQUE KEY uq_ovl_unified_session_key (session_key),
  UNIQUE KEY uq_ovl_unified_source_event (source_event_key),
  KEY idx_ovl_unified_user_state (user_id,state,lease_expires_at),
  KEY idx_ovl_unified_server_state (server_uuid,state,lease_expires_at),
  KEY idx_ovl_unified_node_state (node_uuid,state,last_seen_at),
  KEY idx_ovl_unified_user_protocol (user_id,protocol,state),
  CONSTRAINT fk_ovl_unified_node FOREIGN KEY (node_uuid)
    REFERENCES ovl_nodes(node_uuid) ON UPDATE CASCADE,
  CONSTRAINT fk_ovl_unified_server FOREIGN KEY (server_uuid)
    REFERENCES ovl_server_registry(server_uuid) ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Append-only observation of legacy-vs-unified quota decisions. This is
-- diagnostic only and never gates a live authentication or quota decision.
CREATE TABLE IF NOT EXISTS ovl_unified_shadow_decisions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  decision_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  username VARCHAR(128) NOT NULL,
  protocol ENUM('openvpn','wireguard','ocserv','l2tp','ikev2') NOT NULL,
  server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  decision ENUM('allow','deny','unknown','error') NOT NULL,
  reason VARCHAR(48) NOT NULL,
  observed_active_sessions INT UNSIGNED NOT NULL DEFAULT 0,
  configured_session_limit INT UNSIGNED NOT NULL DEFAULT 0,
  observed_usage_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  observed_quota_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  observed_at BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_ovl_unified_decision_key (decision_key),
  KEY idx_ovl_unified_decision_user_time (user_id,observed_at),
  KEY idx_ovl_unified_decision_server_time (server_uuid,observed_at),
  CONSTRAINT fk_ovl_unified_decision_server FOREIGN KEY (server_uuid)
    REFERENCES ovl_server_registry(server_uuid) ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Append-only idempotency and audit ledger for unified session events.
-- event_key is a SHA-256 digest of the canonical source identity, not of
-- arrival time. A retry must reuse the same event_key.
CREATE TABLE IF NOT EXISTS ovl_unified_event_ledger (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  node_uuid CHAR(36) NOT NULL,
  event_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  session_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  event_type ENUM('start','interim','heartbeat','stop','reconcile') NOT NULL,
  event_time BIGINT UNSIGNED NOT NULL,
  received_at BIGINT UNSIGNED NOT NULL,
  payload_sha256 CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  processing_status ENUM('received','applied','duplicate','quarantined','failed') NOT NULL DEFAULT 'received',
  error_code VARCHAR(64) DEFAULT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_ovl_unified_node_event (node_uuid,event_key),
  KEY idx_ovl_unified_event_session_time (session_uuid,event_time),
  KEY idx_ovl_unified_event_status_received (processing_status,received_at),
  CONSTRAINT fk_ovl_unified_event_node FOREIGN KEY (node_uuid)
    REFERENCES ovl_nodes(node_uuid) ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT fk_ovl_unified_event_session FOREIGN KEY (session_uuid)
    REFERENCES ovl_unified_shadow_sessions(session_uuid) ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
