<?php
require_once dirname(__DIR__).'/lib/config.inc.php';
header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
function maintenanceReply($code,$data){http_response_code($code);echo json_encode($data,JSON_INVALID_UTF8_SUBSTITUTE);exit;}
if (!$users->isLoggedIn() || !$users->isMainAdmin()) maintenanceReply(403,['ok'=>false]);
if ($_SERVER['REQUEST_METHOD']!=='POST') maintenanceReply(405,['ok'=>false]);
$body=json_decode(file_get_contents('php://input',false,null,0,8193),true);
if (!is_array($body) || !is_string($body['csrf'] ?? null) || !hash_equals($_SESSION['brand_csrf'],$body['csrf'])) maintenanceReply(403,['ok'=>false]);
if (!in_array($body['action'] ?? '',['status','save','dry-run'],true)) maintenanceReply(400,['ok'=>false]);
unset($body['csrf']);
$proc=proc_open(['sudo','-n','/usr/local/sbin/ovl-maintenance-control'],[0=>['pipe','r'],1=>['pipe','w'],2=>['pipe','w']],$pipes);
if (!$proc) maintenanceReply(503,['ok'=>false]);
fwrite($pipes[0],json_encode($body));fclose($pipes[0]);
$out=stream_get_contents($pipes[1]);fclose($pipes[1]);
$err=stream_get_contents($pipes[2]);fclose($pipes[2]);$rc=proc_close($proc);
$data=json_decode($out,true);
if ($rc!==0 || !is_array($data) || empty($data['ok'])) maintenanceReply(400,['ok'=>false,'message'=>'درخواست انجام نشد. تنظیمات و وضعیت سرویس را بررسی کنید.']);
maintenanceReply(200,$data);
