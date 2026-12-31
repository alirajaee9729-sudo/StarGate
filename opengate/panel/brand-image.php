<?php
require_once __DIR__.'/lib/config.db.php';
require_once __DIR__.'/lib/BrandIdentity.php';
$slot=$_GET['slot'] ?? 'logo';
if (!is_string($slot) || !preg_match('/^(logo|share|[1-9][0-9]{0,3})$/D',$slot)) {http_response_code(404);exit;}
try {
 $db=brandDb();
 $q=$db->prepare('SELECT png FROM ovl_brand_images WHERE slot=?');$q->execute([$slot]);
 $png=$q->fetchColumn();
 if (!$png && $slot!=='logo') {$q->execute(['logo']);$png=$q->fetchColumn();}
} catch(Throwable $e) {$png=false;}
if (!$png) $png=@file_get_contents(__DIR__.'/asset/img/starfast-vpn-logo.png');
header('Content-Type: image/png');
header('Cache-Control: no-cache');
header('ETag: "'.hash('sha256',$png ?: '').'"');
echo $png;
