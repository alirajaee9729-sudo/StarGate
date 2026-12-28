#!/usr/bin/env php
<?php
declare(strict_types=1);

// Read-only export for the offline WireGuard shadow mapper. This command
// never updates a watermark, writes a spool, or sends a network request.
require_once '/var/www/ovs/lib/config.db.php';

$options = getopt('', ['server:', 'after-id::', 'until-id::', 'limit::']);
$server = (string)($options['server'] ?? '');
$afterID = (int)($options['after-id'] ?? 0);
$limit = (int)($options['limit'] ?? 5000);
$untilID = isset($options['until-id']) ? (int)$options['until-id'] : null;
if ($server !== 'ger2' || $afterID < 0 || ($untilID !== null && $untilID < $afterID) || $limit < 1 || $limit > 5000) {
    fwrite(STDERR, "usage: php bin/ovl-wireguard-shadow-producer-export.php --server=ger2 [--after-id=0] [--until-id=N] [--limit=5000]\n");
    exit(2);
}

$pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
    PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES => false,
]);

$source = $pdo->prepare("SELECT w.server_name, w.endpoint, e.server_uuid,
        e.status AS endpoint_status, r.status AS registry_status, s.ip AS legacy_ip,
        n.node_uuid, n.status AS node_status, n.capabilities_json
    FROM ovl_wireguard_servers w
    JOIN ovl_radius_endpoints e ON e.protocol='wireguard' AND e.transport='api' AND e.nas_ip=w.endpoint
    JOIN ovl_server_registry r ON r.server_uuid=e.server_uuid
    JOIN server s ON s.server_uuid=r.server_uuid
    JOIN ovl_nodes n ON n.server_uuid=r.server_uuid
    WHERE w.enabled=1 AND w.server_name=?");
$source->execute([$server]);
$matches = $source->fetchAll();
if (count($matches) !== 1) {
    fwrite(STDERR, "export blocked: GER2 endpoint/server/node mapping is not unique\n");
    exit(2);
}
$identity = $matches[0];
if ($identity['endpoint_status'] !== 'active' || $identity['registry_status'] !== 'active' ||
    $identity['node_status'] !== 'active' || $identity['legacy_ip'] !== $identity['endpoint']) {
    fwrite(STDERR, "export blocked: endpoint, registry, legacy IP or node is inactive/inconsistent\n");
    exit(2);
}
$capabilities = json_decode((string)$identity['capabilities_json'], true);
if (!is_array($capabilities) || !in_array('wireguard', $capabilities, true)) {
    fwrite(STDERR, "export blocked: active GER2 node lacks WireGuard capability\n");
    exit(2);
}

// Pin a finite high-water mark for repeatable multi-page export. The
// caller may pass the first page's until_id into every subsequent page.
if ($untilID === null) {
    $bound = $pdo->prepare("SELECT COALESCE(MAX(id), 0) FROM ovl_wireguard_shadow_generation_events WHERE server=?");
    $bound->execute([$server]);
    $untilID = (int)$bound->fetchColumn();
}
$rows = $pdo->prepare("SELECT id, generation_session_key, source_event_id,
        profile_name, event_type, input_total_bytes, output_total_bytes, event_time
    FROM ovl_wireguard_shadow_generation_events
    WHERE server=? AND id>? AND id<=?
    ORDER BY id ASC LIMIT " . $limit);
$rows->execute([$server, $afterID, $untilID]);
$records = [];
$nextAfterID = $afterID;
foreach ($rows as $row) {
    $nextAfterID = (int)$row['id'];
    $records[] = [
        'source_row_id' => (int)$row['id'],
        'generation_session_key' => (string)$row['generation_session_key'],
        'source_event_id' => (string)$row['source_event_id'],
        'username' => (string)$row['profile_name'],
        'event_type' => (string)$row['event_type'],
        'input_total_bytes' => (int)$row['input_total_bytes'],
        'output_total_bytes' => (int)$row['output_total_bytes'],
        'event_time' => (int)$row['event_time'],
    ];
}

echo json_encode([
    'node_uuid' => (string)$identity['node_uuid'],
    'after_id' => $afterID,
    'until_id' => $untilID,
    'next_after_id' => $nextAfterID,
    'has_more' => $nextAfterID < $untilID && count($records) === $limit,
    'records' => $records,
], JSON_THROW_ON_ERROR | JSON_UNESCAPED_SLASHES), PHP_EOL;
