<?php
declare(strict_types=1);
require_once dirname(__DIR__).'/lib/config.inc.php';
header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
header('X-Content-Type-Options: nosniff');
if (!$users->isLoggedIn() || $users->isAgent() || !$users->isMainAdmin()) {
    http_response_code(403); echo '{"ok":false}'; exit;
}
if ($_SERVER['REQUEST_METHOD']!=='GET') {
    http_response_code(405); echo '{"ok":false}'; exit;
}
$p='/var/lib/ovl-monitoring/snapshot.json';
if (!is_file($p) || !is_readable($p) || filesize($p)>1048576) {
    http_response_code(503); echo '{"ok":false}'; exit;
}
$data=json_decode(file_get_contents($p),true);
if (!is_array($data) || !isset($data['time'],$data['nodes'])) {
    http_response_code(503); echo '{"ok":false}'; exit;
}
echo json_encode(['ok'=>true,'snapshot'=>$data,'now'=>time()],JSON_INVALID_UTF8_SUBSTITUTE);
