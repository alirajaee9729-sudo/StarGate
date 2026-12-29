#!/usr/bin/env php
<?php
declare(strict_types=1);

// One-shot, root-only, GER2-specific operator activation. No HTTP route.
// This changes only ovl_nodes.status and appends an audit row in one transaction.
if (PHP_SAPI !== 'cli' || !function_exists('posix_geteuid') || posix_geteuid() !== 0) {
    fwrite(STDERR, "This command is restricted to root CLI.\n");
    exit(77);
}
if (($argv[1] ?? '') !== 'activate-ger2') {
    fwrite(STDERR, "Usage: php bin/ovl-node-activate-ger2.php activate-ger2\n");
    exit(64);
}
require_once __DIR__ . '/ovl-activation-scope.php';
$scopeFile = '/etc/ovl/ger2-activation.json';
$stat = @lstat($scopeFile);
if (!$stat || ($stat['mode'] & 0177777) !== 0100600 || $stat['uid'] !== 0 ||
    $stat['nlink'] !== 1 || $stat['size'] > 2048 || realpath($scopeFile) !== $scopeFile) {
    fwrite(STDERR, "A private root-owned GER2 activation scope is required.\n");
    exit(78);
}
$scope = ovlActivationScope(file_get_contents($scopeFile));
define('NODE_UUID', $scope['node_uuid']);
define('SERVER_UUID', $scope['server_uuid']);
define('SOURCE_CIDR', $scope['endpoint_ip'] . '/32');
require_once '/var/www/ovs/lib/config.db.php';

const EXPECTED_SLUG = 'ger2-node-01';
const ACTOR = 'operator-approved';
const REASON = 'Explicit operator approval; signed health observation verified; shadow-only GER2 WireGuard enrollment';

$pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
    PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES => false,
]);
$pdo->beginTransaction();
try {
    $serverQuery = $pdo->prepare('SELECT status FROM ovl_server_registry WHERE server_uuid=? FOR UPDATE');
    $serverQuery->execute([SERVER_UUID]);
    $server = $serverQuery->fetch();
    if (!$server || $server['status'] !== 'active') {
        throw new RuntimeException('GER2 canonical server registry is missing or not active');
    }

    $nodeQuery = $pdo->prepare('SELECT node_uuid,server_uuid,slug,capabilities_json,source_cidrs_json,status FROM ovl_nodes WHERE node_uuid=? AND server_uuid=? FOR UPDATE');
    $nodeQuery->execute([NODE_UUID, SERVER_UUID]);
    $node = $nodeQuery->fetch();
    if (!$node || $node['slug'] !== EXPECTED_SLUG || $node['status'] !== 'pending') {
        throw new RuntimeException('Exact GER2 node is absent, mismatched, or not pending');
    }
    $capabilities = json_decode((string)$node['capabilities_json'], true, 16, JSON_THROW_ON_ERROR);
    $cidrs = json_decode((string)$node['source_cidrs_json'], true, 16, JSON_THROW_ON_ERROR);
    sort($capabilities);
    sort($cidrs);
    if ($capabilities !== ['wireguard'] || $cidrs !== [SOURCE_CIDR]) {
        throw new RuntimeException('GER2 capability or source-CIDR policy does not match the approved scope');
    }

    $endpointQuery = $pdo->prepare("SELECT COUNT(*) FROM ovl_radius_endpoints WHERE server_uuid=? AND protocol='wireguard' AND transport='api' AND nas_ip=? AND status='active'");
    $endpointQuery->execute([SERVER_UUID, $scope['endpoint_ip']]);
    if ((int)$endpointQuery->fetchColumn() !== 1) {
        throw new RuntimeException('GER2 active WireGuard API endpoint mapping is not unique');
    }

    $nodesQuery = $pdo->prepare('SELECT node_uuid,status FROM ovl_nodes WHERE server_uuid=? FOR UPDATE');
    $nodesQuery->execute([SERVER_UUID]);
    foreach ($nodesQuery->fetchAll() as $candidate) {
        if ($candidate['node_uuid'] !== NODE_UUID && $candidate['status'] === 'active') {
            throw new RuntimeException('Another active Node already exists for GER2');
        }
    }

    $update = $pdo->prepare("UPDATE ovl_nodes SET status='active' WHERE node_uuid=? AND server_uuid=? AND status='pending'");
    $update->execute([NODE_UUID, SERVER_UUID]);
    if ($update->rowCount() !== 1) {
        throw new RuntimeException('GER2 activation did not update exactly one pending row');
    }

    $audit = $pdo->prepare("INSERT INTO ovl_node_activation_audit (node_uuid,server_uuid,from_status,to_status,actor,reason) VALUES (?,?, 'pending','active',?,?)");
    $audit->execute([NODE_UUID, SERVER_UUID, ACTOR, REASON]);
    $auditId = (int)$pdo->lastInsertId();
    $pdo->commit();
    echo json_encode([
        'ok' => true,
        'node_uuid' => NODE_UUID,
        'server_uuid' => SERVER_UUID,
        'from_status' => 'pending',
        'to_status' => 'active',
        'capabilities' => ['wireguard'],
        'source_cidr' => SOURCE_CIDR,
        'audit_id' => $auditId,
        'agent_started' => false,
        'event_delivery' => false,
        'live_auth_or_quota_changed' => false,
    ], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), PHP_EOL;
} catch (Throwable $e) {
    if ($pdo->inTransaction()) $pdo->rollBack();
    fwrite(STDERR, 'Activation aborted: ' . $e->getMessage() . PHP_EOL);
    exit(1);
}
