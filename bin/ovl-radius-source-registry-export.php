#!/usr/bin/env php
<?php
declare(strict_types=1);

// Read-only export of canonical RADIUS endpoint identity. No secrets,
// accounting records, spool files, enrollment changes or network calls.
require_once '/var/www/ovs/lib/config.db.php';

$options = getopt('', ['server:', 'help']);
if (isset($options['help'])) {
    fwrite(STDOUT, "Usage: php bin/ovl-radius-source-registry-export.php --server=ger1|ger2\n");
    exit(0);
}
$server = strtolower(trim((string)($options['server'] ?? '')));
if (!in_array($server, ['ger1', 'ger2'], true)) {
    fwrite(STDERR, "export blocked: specify exactly --server=ger1 or --server=ger2\n");
    exit(2);
}

try {
    $pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
        PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
        PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
        PDO::ATTR_EMULATE_PREPARES => false,
    ]);
    // Set transaction characteristics before BEGIN. The DB enforces read-only.
    $pdo->exec('SET TRANSACTION READ ONLY');
    $pdo->beginTransaction();

    $serverQuery = $pdo->prepare("SELECT server_uuid, status FROM ovl_server_registry
        WHERE display_name=? AND canonical_slug=?");
    $serverQuery->execute([$server, $server . '-legacy-' . ($server === 'ger1' ? '1' : '2')]);
    $servers = $serverQuery->fetchAll();
    if (count($servers) !== 1 || $servers[0]['status'] !== 'active') {
        throw new RuntimeException('server identity is missing, ambiguous or inactive');
    }
    $serverUUID = (string)$servers[0]['server_uuid'];

    $nodeQuery = $pdo->prepare("SELECT node_uuid, status FROM ovl_nodes
        WHERE server_uuid=? ORDER BY id");
    $nodeQuery->execute([$serverUUID]);
    $nodes = $nodeQuery->fetchAll();
    $activeNodes = array_values(array_filter($nodes,
        static fn(array $row): bool => $row['status'] === 'active'));
    if (count($activeNodes) !== 1) {
        throw new RuntimeException('exactly one active enrolled node is required for selected server');
    }
    $nodeUUID = (string)$activeNodes[0]['node_uuid'];

    $endpointQuery = $pdo->prepare("SELECT endpoint_uuid, protocol, nas_identifier, nas_ip, status
        FROM ovl_radius_endpoints
        WHERE server_uuid=? AND transport='radius'
          AND protocol IN ('ocserv','l2tp','ikev2')
        ORDER BY protocol, nas_identifier, nas_ip, endpoint_uuid");
    $endpointQuery->execute([$serverUUID]);
    $rows = $endpointQuery->fetchAll();
    if (count($rows) === 0 || count($rows) > 256) {
        throw new RuntimeException('selected server has no supported RADIUS endpoints or exceeds export bound');
    }

    $bindings = [];
    $seen = [];
    foreach ($rows as $row) {
        if ($row['status'] !== 'active') {
            throw new RuntimeException('selected server has a non-active RADIUS endpoint; refusing partial snapshot');
        }
        $protocol = strtolower((string)$row['protocol']);
        $nasIdentifier = (string)($row['nas_identifier'] ?? '');
        $nasIP = (string)($row['nas_ip'] ?? '');
        if (!in_array($protocol, ['ocserv', 'l2tp', 'ikev2'], true) ||
            $nasIdentifier === '' || trim($nasIdentifier) !== $nasIdentifier || strlen($nasIdentifier) > 128 ||
            filter_var($nasIP, FILTER_VALIDATE_IP) === false) {
            throw new RuntimeException('endpoint has incomplete or invalid protocol/NAS identity');
        }
        $key = $protocol . "\0" . $nasIdentifier . "\0" . $nasIP;
        if (isset($seen[$key])) {
            throw new RuntimeException('duplicate protocol/NAS-Identifier/NAS-IP mapping');
        }
        $seen[$key] = true;
        $endpointUUID = strtolower((string)$row['endpoint_uuid']);
        if (!preg_match('/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/D', $endpointUUID)) {
            throw new RuntimeException('endpoint UUID is invalid');
        }
        $bindings[] = [
            'endpoint_uuid' => $endpointUUID,
            'protocol' => $protocol,
            'nas_identifier' => $nasIdentifier,
            'nas_ip' => $nasIP,
            'node_uuid' => $nodeUUID,
            'server_uuid' => $serverUUID,
            'enabled' => true,
        ];
    }

    $pdo->commit();
    echo json_encode($bindings, JSON_THROW_ON_ERROR | JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), PHP_EOL;
} catch (Throwable $error) {
    if (isset($pdo) && $pdo instanceof PDO && $pdo->inTransaction()) {
        $pdo->rollBack();
    }
    fwrite(STDERR, 'export blocked: ' . $error->getMessage() . PHP_EOL);
    exit(2);
}
