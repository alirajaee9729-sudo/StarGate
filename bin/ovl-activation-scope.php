<?php
declare(strict_types=1);

// Parse only an explicit operator-approved binding. No database or network I/O.
function ovlActivationScope(string $raw): array
{
    $values = json_decode($raw, true, 4, JSON_THROW_ON_ERROR);
    // Only flat UUID and IPv4 strings are allowed. A fourth separator
    // indicates an extra member even if json_decode collapsed a duplicate.
    if (substr_count($raw, ':') !== 3 || !is_array($values) || count($values) !== 3 ||
        !isset($values['node_uuid'], $values['server_uuid'], $values['endpoint_ip'])) {
        throw new InvalidArgumentException('Incomplete activation scope');
    }
    foreach (['node_uuid', 'server_uuid'] as $name) {
        if (!is_string($values[$name]) ||
            !preg_match('/^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/D', $values[$name])) {
            throw new InvalidArgumentException('Invalid scope identity');
        }
    }
    if ($values['node_uuid'] === $values['server_uuid'] || !is_string($values['endpoint_ip']) ||
        !filter_var($values['endpoint_ip'], FILTER_VALIDATE_IP, FILTER_FLAG_IPV4)) {
        throw new InvalidArgumentException('Invalid activation binding');
    }
    return $values;
}
