-- Append-only operator audit for explicit Node activation transitions.
-- Additive control-plane metadata only; no legacy auth/quota tables are changed.
CREATE TABLE IF NOT EXISTS ovl_node_activation_audit (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  node_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  from_status ENUM('pending','active','disabled') NOT NULL,
  to_status ENUM('pending','active','disabled') NOT NULL,
  actor VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  reason VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_ovl_node_activation_node_time (node_uuid,created_at),
  KEY idx_ovl_node_activation_server_time (server_uuid,created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
