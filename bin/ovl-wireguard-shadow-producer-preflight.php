#!/usr/bin/env php
<?php
declare(strict_types=1);

// Read-only gate. Resolve identity by the configured WireGuard endpoint IP,
// never by the non-unique display name. No secrets or event payloads are read.
require_once '/var/www/ovs/lib/config.db.php';

$pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
    PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES => false,
]);

$sources = $pdo->query("SELECT server_name, endpoint, enabled
    FROM ovl_wireguard_servers WHERE enabled=1 ORDER BY server_name, endpoint")->fetchAll();
$resolve = $pdo->prepare("SELECT e.server_uuid, e.status AS endpoint_status,
        r.legacy_server_id, r.canonical_slug, r.status AS registry_status,
        s.ip AS legacy_ip
    FROM ovl_radius_endpoints e
    JOIN ovl_server_registry r ON r.server_uuid=e.server_uuid
    JOIN server s ON s.server_uuid=r.server_uuid
    WHERE e.protocol='wireguard' AND e.transport='api' AND e.nas_ip=?");
$nodes = $pdo->prepare("SELECT node_uuid, status FROM ovl_nodes WHERE server_uuid=? ORDER BY id");
$associations = $pdo->prepare("SELECT COUNT(*) AS associations,
        COUNT(DISTINCT generation_session_key) AS generations
    FROM ovl_wireguard_shadow_generation_events WHERE server=?");

$blocked = false;
$report = [
    'mode' => 'read-only-preflight',
    'producer_enabled' => false,
    'network_send' => false,
    'identity_resolution' => 'wireguard endpoint IP -> active API endpoint -> server UUID',
    'servers' => [],
];

foreach ($sources as $source) {
    $name = (string)$source['server_name'];
    $endpoint = (string)$source['endpoint'];
    $resolve->execute([$endpoint]);
    $matches = $resolve->fetchAll();
    $associations->execute([$name]);
    $counts = $associations->fetch();
    $entry = [
        'server' => $name,
        'endpoint' => $endpoint,
        'associations' => (int)$counts['associations'],
        'generations' => (int)$counts['generations'],
        'endpoint_identity_matches' => count($matches),
        'active_nodes' => 0,
        'gate' => 'blocked',
        'reason' => '',
    ];

    if (count($matches) !== 1) {
        $entry['reason'] = 'endpoint IP does not resolve to exactly one server UUID';
        $blocked = true;
    } elseif ($matches[0]['endpoint_status'] !== 'active' || $matches[0]['registry_status'] !== 'active' ||
        $matches[0]['legacy_ip'] !== $endpoint) {
        $entry['reason'] = 'endpoint, registry or legacy server IP is inactive/inconsistent';
        $blocked = true;
    } else {
        $entry['legacy_server_id'] = (int)$matches[0]['legacy_server_id'];
        $entry['canonical_slug'] = $matches[0]['canonical_slug'];
        $nodes->execute([$matches[0]['server_uuid']]);
        $nodeRows = $nodes->fetchAll();
        $activeNodes = array_values(array_filter($nodeRows, static fn(array $r): bool => $r['status'] === 'active'));
        $entry['active_nodes'] = count($activeNodes);
        if (count($activeNodes) !== 1) {
            $entry['reason'] = 'exactly one active enrolled node is required';
            $blocked = true;
        } else {
            $entry['gate'] = 'ready-for-producer-implementation';
            $entry['reason'] = 'endpoint identity and node mapping are unique';
        }
    }
    $report['servers'][] = $entry;
}

$report['overall_gate'] = $blocked ? 'BLOCKED' : 'IDENTITY_MAPPING_READY';
$report['note'] = 'Read-only: no event export, spool write, enrollment, database mutation, or network request.';
echo json_encode($report, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), PHP_EOL;
exit($blocked ? 2 : 0);
