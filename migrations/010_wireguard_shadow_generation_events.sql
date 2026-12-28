-- Forward-only, observation-only association between a legacy WireGuard
-- accounting snapshot and its exact persisted session generation.
-- The legacy accounting ledger and its event_key uniqueness are unchanged.
CREATE TABLE IF NOT EXISTS ovl_wireguard_shadow_generation_events (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  source_event_id CHAR(64) NOT NULL,
  legacy_event_key CHAR(64) NOT NULL,
  generation_session_key VARCHAR(191) NOT NULL,
  user_id INT NOT NULL,
  profile_name VARCHAR(255) NOT NULL,
  server VARCHAR(30) NOT NULL,
  event_type VARCHAR(24) NOT NULL DEFAULT 'Interim-Update',
  input_total_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  output_total_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  event_time BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_ovl_wg_shadow_source_event (source_event_id),
  UNIQUE KEY uq_ovl_wg_shadow_generation_event (generation_session_key, legacy_event_key),
  KEY idx_ovl_wg_shadow_user_time (user_id, event_time),
  KEY idx_ovl_wg_shadow_server_time (server, event_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
