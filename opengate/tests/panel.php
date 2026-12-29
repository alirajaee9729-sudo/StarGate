<?php
declare(strict_types=1);
require __DIR__.'/PanelSettings.php';
$dir = getenv('OVL_PANEL_TEST_DIR');
if (!preg_match('~^/tmp/ovl-radius-[a-zA-Z0-9_-]+$~D', (string)$dir)) exit(2);
$db = new PDO("mysql:unix_socket=$dir/db.sock;dbname=ovl_radius_fixture", 'ovl_fixture', '',
    [PDO::ATTR_ERRMODE=>PDO::ERRMODE_EXCEPTION, PDO::ATTR_EMULATE_PREPARES=>false]);
$store = new Ovl\PanelSettings($db);
function expect(bool $ok): void {
    if (!$ok) throw new Exception('assertion failed');
}
function rejected(callable $fn, int $code): void {
    try { $fn(); } catch (RuntimeException|InvalidArgumentException $e) {
        expect($e->getCode() === $code); return;
    }
    throw new Exception('request accepted');
}
[$rev,$initial]=$store->read();
expect($rev===0);
$ticket=['actor'=>7,'csrf'=>'test-token','issued'=>1000];
$body=['csrf'=>'test-token','section'=>'general','revision'=>0,'values'=>['unit'=>'GiB']+$initial['general']];
rejected(fn()=>$store->change(8,$body,$ticket,1010),403);
rejected(fn()=>$store->change(7,['csrf'=>'bad']+$body,$ticket,1010),403);
rejected(fn()=>$store->change(7,$body,$ticket,1600),403);
rejected(fn()=>$store->change(7,['values'=>['unit'=>'bytes']+$body['values']]+$body,$ticket,1010),0);
rejected(fn()=>$store->change(7,['section'=>'network']+$body,$ticket,1010),0);
expect($store->change(7,$body,$ticket,1010)===1);
rejected(fn()=>$store->change(7,$body,$ticket,1010),409);
expect($store->read()[1]['general']['unit']==='GiB');
expect($store->change(7,['section'=>'security','values'=>['writeMinutes'=>'5'],'revision'=>1]+$body,$ticket,1020)===2);
$alerts=['section'=>'notifications','revision'=>2,'values'=>['diskPercent'=>'90']+$initial['notifications']]+$body;
rejected(fn()=>$store->change(7,$alerts,$ticket,1300),403);
expect($store->change(7,$alerts,$ticket,1030)===3);
expect($store->change(7,['section'=>'restore','values'=>['revision'=>1],'revision'=>3]+$body,$ticket,1040)===4);
expect($store->read()[1]===$store->read(1)[1]);
expect($store->change(7,['section'=>'restore','values'=>['revision'=>0],'revision'=>4]+$body,$ticket,1050)===5);
expect($store->read()[1]===$initial && count($store->history())===5 && count($store->history(3))===2);
echo "Settings permissions, validation, expiry, version conflicts, history and restore passed\n";
