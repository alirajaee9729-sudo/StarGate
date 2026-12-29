<?php
declare(strict_types=1);
require_once dirname(__DIR__) . '/lib/config.inc.php';
require_once dirname(__DIR__) . '/lib/PanelSettings.php';
header('Cache-Control: no-store');
header('Content-Type: application/json; charset=utf-8');
header('X-Content-Type-Options: nosniff');

function settingsReply(int $code, array $data = []): never
{
    http_response_code($code);
    echo json_encode($data, JSON_THROW_ON_ERROR | JSON_INVALID_UTF8_SUBSTITUTE);
    exit;
}

if (!$users->isLoggedIn() || $users->isAgent() || !$users->isMainAdmin()) {
    settingsReply(403);
}
$actor = (int)$users->data()->id;
if ($actor <= 0) {
    settingsReply(403);
}
try {
    $db = new PDO('mysql:host='.HOST.';dbname='.DBNAME.';charset=utf8mb4', USERNAME, PASSWORD,
        [PDO::ATTR_ERRMODE=>PDO::ERRMODE_EXCEPTION, PDO::ATTR_EMULATE_PREPARES=>false]);
    $panel = new Ovl\PanelSettings($db);
    if ($_SERVER['REQUEST_METHOD'] === 'POST') {
        if (explode(';', $_SERVER['CONTENT_TYPE'] ?? '')[0] !== 'application/json') {
            settingsReply(415);
        }
        $raw = file_get_contents('php://input', false, null, 0, 4097);
        if (strlen($raw) > 4096) {
            settingsReply(413);
        }
        $body = json_decode($raw, true, 6);
        if (!is_array($body)) {
            settingsReply(422);
        }
        $version = $panel->change($actor, $body, $_SESSION['ovlSettings'] ?? [], time());
        unset($_SESSION['ovlSettings']);
        settingsReply(200, ['revision'=>$version]);
    }
    if ($_SERVER['REQUEST_METHOD'] !== 'GET') {
        settingsReply(405);
    }
    if (isset($_GET['before'])) {
        $before = filter_var($_GET['before'], FILTER_VALIDATE_INT, ['options'=>['min_range'=>1]]);
        if (!$before) {
            settingsReply(422);
        }
        settingsReply(200, ['history'=>$panel->history($before)]);
    }
    [$revision, $config] = $panel->read();
    $ticket = $_SESSION['ovlSettings'] ?? [];
    $now = time();
    if (($ticket['actor'] ?? null) !== $actor || $now < ($ticket['issued'] ?? 0) ||
        $now - ($ticket['issued'] ?? 0) >= 60 * (int)$config['security']['writeMinutes']) {
        $ticket = $_SESSION['ovlSettings'] = ['actor'=>$actor,'issued'=>$now,'csrf'=>bin2hex(random_bytes(32))];
    }
    $file = '/var/lib/ovl-panel/settings-status.json';
    $snapshot = null;
    if (is_readable($file) && is_file($file) && !is_link($file) && filesize($file) < 131072) {
        $snapshot = json_decode(file_get_contents($file), true, 8);
    }
    settingsReply(200, compact('revision','config','snapshot','now') + [
        'history'=>$panel->history(), 'csrf'=>$ticket['csrf'],
        'expires'=>$ticket['issued']+60*(int)$config['security']['writeMinutes']
    ]);
} catch (InvalidArgumentException $e) {
    settingsReply(422);
} catch (Throwable $e) {
    settingsReply(in_array($e->getCode(), [403,409], true) ? $e->getCode() : 503);
}
