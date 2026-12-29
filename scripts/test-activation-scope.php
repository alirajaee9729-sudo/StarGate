<?php
declare(strict_types=1);
require __DIR__ . '/../bin/ovl-activation-scope.php';
$fixture = [
    'node_uuid' => '123e4567-e89b-42d3-a456-426614174000',
    'server_uuid' => '223e4567-e89b-42d3-a456-426614174000',
    'endpoint_ip' => '192.0.2.10',
];
if (ovlActivationScope(json_encode($fixture)) !== $fixture) {
    throw new RuntimeException('Scope changed');
}
foreach ([[], ['extra' => true] + $fixture, ['node_uuid' => $fixture['server_uuid']] + $fixture,
          ['endpoint_ip' => '192.0.2.10/24'] + $fixture, ['server_uuid' => ''] + $fixture] as $bad) {
    try {
        ovlActivationScope(json_encode($bad));
        throw new RuntimeException('Invalid activation scope accepted');
    } catch (InvalidArgumentException $expected) {
    }
}
try {
    ovlActivationScope('{"endpoint_ip":"192.0.2.11",' . substr(json_encode($fixture), 1));
    throw new RuntimeException('Duplicate scope member accepted');
} catch (InvalidArgumentException $expected) {
}
echo "Scope checks passed\n";
