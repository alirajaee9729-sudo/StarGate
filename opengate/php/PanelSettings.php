<?php
declare(strict_types=1);

namespace Ovl;

use PDO;
use RuntimeException;
use InvalidArgumentException;

final class PanelSettings
{
    private const RULES = [
        'general' => [
            'calendar' => ['persian', 'gregory'],
            'zone' => ['Asia/Tehran', 'UTC'],
            'unit' => ['MiB', 'GiB'],
            'density' => ['normal', 'compact'],
            'digits' => ['arabext', 'latn'],
        ],
        'security' => ['writeMinutes' => ['10', '5', '15', '30']],
        'notifications' => [
            'serviceAlerts' => ['on', 'off'], 'nodeAlerts' => ['on', 'off'],
            'diskPercent' => ['85', '75', '90', '95'],
            'backupDays' => ['14', '7', '30', '60'],
        ],
    ];

    public function __construct(private PDO $db) {}

    public static function defaults(): array
    {
        $result = [];
        foreach (self::RULES as $group => $fields) {
            foreach ($fields as $key => $choices) {
                $result[$group][$key] = $choices[0];
            }
        }
        return $result;
    }

    private static function validate(string $group, array $values): void
    {
        $rules = self::RULES[$group] ?? null;
        if (!$rules || count($values) !== count($rules)) {
            throw new InvalidArgumentException('group');
        }
        foreach ($rules as $key => $choices) {
            if (!in_array($values[$key] ?? null, $choices, true)) {
                throw new InvalidArgumentException('field');
            }
        }
    }

    public function read(?int $version = null): array
    {
        if ($version === 0) {
            return [0, self::defaults()];
        }
        $query = $this->db->prepare('SELECT revision,settings_json FROM ovl_panel_revisions ' .
            ($version === null ? 'ORDER BY revision DESC LIMIT 1' : 'WHERE revision=?'));
        $query->execute($version === null ? [] : [$version]);
        $row = $query->fetch(PDO::FETCH_ASSOC);
        if (!$row) {
            if ($version !== null) {
                throw new InvalidArgumentException('revision');
            }
            return [0, self::defaults()];
        }
        $config = json_decode($row['settings_json'], true, 6, JSON_THROW_ON_ERROR);
        if (!is_array($config) || count($config) !== count(self::RULES)) {
            throw new RuntimeException('invalid history');
        }
        foreach (self::RULES as $section => $_) {
            self::validate($section, $config[$section] ?? []);
        }
        return [(int)$row['revision'], $config];
    }

    // One append is both the complete new state and its audit record.
    // The primary key prevents two editors from winning the same revision.
    public function change(int $actor, array $request, array $ticket, int $now): int
    {
        [$current, $config] = $this->read();
        $age = $now - ($ticket['issued'] ?? 0);
        if ($actor < 1 || ($ticket['actor'] ?? null) !== $actor ||
            !is_string($request['csrf'] ?? null) || empty($ticket['csrf']) ||
            !hash_equals($ticket['csrf'], $request['csrf']) ||
            $age < 0 || $age >= 60 * (int)$config['security']['writeMinutes']) {
            throw new RuntimeException('forbidden', 403);
        }
        if (($request['revision'] ?? null) !== $current) {
            throw new RuntimeException('conflict', 409);
        }
        $section = $request['section'] ?? '';
        $values = $request['values'] ?? null;
        if (!is_string($section) || !is_array($values) || count($request) !== 4) {
            throw new InvalidArgumentException('payload');
        }
        $from = null;
        if ($section === 'restore') {
            $from = $values['revision'] ?? null;
            if (count($values) !== 1 || !is_int($from) || $from < 0 || $from >= $current) {
                throw new InvalidArgumentException('target');
            }
            [, $config] = $this->read($from);
        } else {
            self::validate($section, $values);
            $config[$section] = $values;
        }
        $insert = $this->db->prepare('INSERT INTO ovl_panel_revisions
            (revision,actor_id,section,changed_at,restored_from,settings_json) VALUES (?,?,?,?,?,?)');
        try {
            $insert->execute([$current+1, $actor, $section, $now, $from, json_encode($config, JSON_THROW_ON_ERROR)]);
        } catch (\PDOException $e) {
            if (($e->errorInfo[1] ?? null) === 1062) {
                throw new RuntimeException('conflict', 409);
            }
            throw $e;
        }
        return $current+1;
    }

    public function history(int $before = 0): array
    {
        $q = $this->db->prepare('SELECT revision,actor_id,section,changed_at,restored_from
            FROM ovl_panel_revisions WHERE revision < ? ORDER BY revision DESC LIMIT 100');
        $q->execute([$before ?: PHP_INT_MAX]);
        return $q->fetchAll(PDO::FETCH_ASSOC);
    }
}
