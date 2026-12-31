<?php
require_once dirname(__DIR__) . '/lib/config.inc.php';
$users->justUser();
header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
if (!$users->isLoggedIn()) { http_response_code(403); exit('{}'); }
$d = json_decode(@file_get_contents('/var/lib/ovl-dashboard/live.json') ?: '', true);
if (!is_array($d) || abs(time() - ($d['at'] ?? 0)) > 65) {
    http_response_code(503); exit('{}');
}
$names = [];
foreach ($d['sessions'] ?? [] as $session) {
    $name = $session[0] ?? '';
    if ($name !== '' && strtoupper($name) !== 'UNDEF') $names[$name] = true;
}
if ($users->isAgent()) {
    $db = new DB;
    $db->query("SELECT profile_name FROM users WHERE user_id=? AND trash='no'", [(int)$userData->id]);
    $allowed = [];
    foreach ($db->results() as $row) $allowed[$row->profile_name] = true;
    $names = array_intersect_key($names, $allowed);
}
echo json_encode(['profiles'=>array_map('strval',array_keys($names))]);
