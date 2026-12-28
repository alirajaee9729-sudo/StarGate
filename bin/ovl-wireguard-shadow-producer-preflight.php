#!/usr/bin/env php
<?php
declare(strict_types=1);

// Read-only gate for the future WireGuard shadow producer. It intentionally
// does not read user secrets, create node records, export events, or send data.
require_once '/var/www/ovs/lib/config.db.php';

$pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
    PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES => false,
]);

$servers = $pdo->query("SELECT server, COUNT(*) AS associations,
        COUNT(DISTINCT generation_session_key) AS generations,
        MIN(event_time) AS first_event, MAX(event_time) AS last_event
    FROM ovl_wireguard_shadow_generation_events
    GROUP BY server ORDER BY server")->fetchAll();

$registry = $pdo->prepare("SELECT server_uuid, canonical_slug, status
    FROM ovl_server_registry WHERE display_name=? ORDER BY legacy_server_id");
$nodes = $pdo->prepare("SELECT node_uuid, status FROM ovl_nodes WHERE server_uuid=? ORDER BY id");

$blocked = false;
$report = [
    'mode' => 'read-only-preflight',
    'producer_enabled' => false,
    'network_send' => false,
    'servers' => [],
];

foreach ($servers as $source) {
    $name = (string)$source['server'];
    $registry->execute([$name]);
    $registryRows = $registry->fetchAll();
    $entry = [
        'server' => $name,
        'associations' => (int)$source['associations'],
        'generations' => (int)$source['generations'],
        'registry_matches' => count($registryRows),
        'active_registry_matches' => count(array_filter($registryRows, static fn(array $r): bool => $r['status'] === 'active')),
        'active_nodes' => 0,
        'gate' => 'blocked',
        'reason' => '',
    ];

    if (count($registryRows) !== 1) {
        $entry['reason'] = 'server registry identity is not unique';
        $blocked = true;
    } elseif ($registryRows[0]['status'] !== 'active') {
        $entry['reason'] = 'server registry entry is not active';
        $blocked = true;
    } else {
        $nodes->execute([$registryRows[0]['server_uuid']]);
        $nodeRows = $nodes->fetchAll();
        $activeNodes = array_values(array_filter($nodeRows, static fn(array $r): bool => $r['status'] === 'active'));
        $entry['active_nodes'] = count($activeNodes);
        if (count($activeNodes) !== 1) {
            $entry['reason'] = 'exactly one active enrolled node is required';
            $blocked = true;
        } else {
            $entry['gate'] = 'ready-for-producer-implementation';
            $entry['reason'] = 'identity mapping is unique';
        }
    }
    $report['servers'][] = $entry;
}

$report['overall_gate'] = $blocked ? 'BLOCKED' : 'IDENTITY_MAPPING_READY';
$report['note'] = 'This command is read-only. It does not enroll nodes, export events, write spool files, or send network requests.';
echo json_encode($report, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), PHP_EOL;
exit($blocked ? 2 : 0);
