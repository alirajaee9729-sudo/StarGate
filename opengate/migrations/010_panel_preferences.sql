-- Development schema only. No changes to users or accounting.
CREATE TABLE IF NOT EXISTS ovl_panel_revisions (
  revision BIGINT UNSIGNED NOT NULL,
  actor_id BIGINT UNSIGNED NOT NULL,
  section VARCHAR(24) NOT NULL,
  changed_at BIGINT UNSIGNED NOT NULL,
  restored_from BIGINT UNSIGNED DEFAULT NULL,
  settings_json JSON NOT NULL,
  PRIMARY KEY (revision),
  KEY by_section (section,revision),
  KEY by_actor (actor_id,revision)
) ENGINE=InnoDB;
