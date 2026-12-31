<?php
declare(strict_types=1);
require_once dirname(__DIR__).'/lib/config.inc.php';
header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
header('X-Content-Type-Options: nosniff');
function reply(int $status,array $data): never {
    http_response_code($status);echo json_encode($data,JSON_INVALID_UTF8_SUBSTITUTE);exit;
}
if (!$users->isLoggedIn() || $users->isAgent() || !$users->isMainAdmin()) reply(403,['ok'=>false,'error'=>'دسترسی مجاز نیست']);
if (!isset($_SESSION['ovl_db_csrf'])) $_SESSION['ovl_db_csrf']=bin2hex(random_bytes(32));
if ($_SERVER['REQUEST_METHOD']==='GET') reply(200,['ok'=>true,'csrf'=>$_SESSION['ovl_db_csrf']]);
if ($_SERVER['REQUEST_METHOD']!=='POST' || !is_string($_SERVER['HTTP_X_OVL_CSRF']??null) ||
    !hash_equals($_SESSION['ovl_db_csrf'],$_SERVER['HTTP_X_OVL_CSRF'])) reply(403,['ok'=>false,'error'=>'فرم را تازه کنید']);
set_time_limit(0);
$dir='/var/lib/ovl-db-uploads';
function control(array $request,?string $path=null): array {
    $p=proc_open(['sudo','-n','/usr/local/sbin/ovl-db-control'],
        [0=>['pipe','r'],1=>['pipe','w'],2=>['file','/dev/null','a']],$pipes);
    if (!$p) return ['ok'=>false,'error'=>'سرویس در دسترس نیست'];
    fwrite($pipes[0],json_encode($request)."\n");
    if ($path!==null) {
        $f=fopen($path,'rb');
        if ($f) {stream_copy_to_stream($f,$pipes[0]);fclose($f);}
    }
    fclose($pipes[0]);$out=stream_get_contents($pipes[1]);fclose($pipes[1]);$rc=proc_close($p);
    $d=json_decode($out,true);
    return is_array($d)?$d:['ok'=>false,'error'=>'پاسخ سرویس معتبر نیست'];
}
if (($_GET['action']??'')==='chunk') {
    $id=$_GET['id']??'';$offset=filter_var($_GET['offset']??null,FILTER_VALIDATE_INT);
    if (!is_string($id) || !preg_match('/^[a-f0-9]{32}$/D',$id) || $offset===false ||
        !isset($_SESSION['ovl_db_uploads'][$id])) reply(400,['ok'=>false,'error'=>'بارگذاری معتبر نیست']);
    $entry=$_SESSION['ovl_db_uploads'][$id];$path=$dir.'/'.$id;
    $data=file_get_contents('php://input',false,null,0,524289);
    if ($data===false || strlen($data)>524288 || $offset<0 || $offset+strlen($data)>$entry['size'] ||
        !is_file($path) || filesize($path)!==$offset) reply(400,['ok'=>false,'error'=>'بخش فایل معتبر نیست']);
    if (file_put_contents($path,$data,FILE_APPEND|LOCK_EX)!==strlen($data)) reply(503,['ok'=>false,'error'=>'ذخیره بخش ناموفق بود']);
    reply(200,['ok'=>true]);
}
$body=json_decode(file_get_contents('php://input',false,null,0,4097),true);
if (!is_array($body)) reply(400,['ok'=>false,'error'=>'درخواست نامعتبر']);
$a=$body['action']??'';
if ($a==='upload-start') {
    $size=$body['size']??0;
    if (!is_int($size) || $size<1 || $size>134217728) reply(400,['ok'=>false,'error'=>'حداکثر حجم ۱۲۸ مگابایت است']);
    foreach (glob($dir.'/*')?:[] as $p) if (preg_match('/\/[a-f0-9]{32}$/D',$p) && filemtime($p)<time()-3600) unlink($p);
    $id=bin2hex(random_bytes(16));
    if (file_put_contents($dir.'/'.$id,'',LOCK_EX)===false) reply(503,['ok'=>false,'error'=>'فضای موقت در دسترس نیست']);
    chmod($dir.'/'.$id,0600);
    $_SESSION['ovl_db_uploads']=[$id=>['size'=>$size]];
    reply(200,['ok'=>true,'upload'=>$id]);
}
if ($a==='stage') {
    $id=$body['upload']??'';
    if (!is_string($id) || !preg_match('/^[a-f0-9]{32}$/D',$id) || !isset($_SESSION['ovl_db_uploads'][$id]))
        reply(400,['ok'=>false,'error'=>'بارگذاری معتبر نیست']);
    $path=$dir.'/'.$id;$expected=$_SESSION['ovl_db_uploads'][$id]['size'];
    if (!is_file($path) || filesize($path)!==$expected) reply(400,['ok'=>false,'error'=>'بارگذاری کامل نشده است']);
    unset($_SESSION['ovl_db_uploads'][$id]);session_write_close();
    try {$d=control(['action'=>'stage'],$path);} finally {unlink($path);}
    reply(!empty($d['ok'])?200:400,$d);
}
$id=$body['id']??'';
if (in_array($a,['download','restore'],true) && (!is_string($id) || !preg_match('/^[a-f0-9]{64}$/D',$id)))
    reply(400,['ok'=>false,'error'=>'شناسه نامعتبر']);
if (!in_array($a,['status','create','download','restore'],true)) reply(400,['ok'=>false,'error'=>'درخواست نامعتبر']);
session_write_close();
if ($a==='download') {
    $p=proc_open(['sudo','-n','/usr/local/sbin/ovl-db-control'],[0=>['pipe','r'],1=>['pipe','w'],2=>['file','/dev/null','a']],$pipes);
    if (!$p) reply(503,['ok'=>false,'error'=>'سرویس در دسترس نیست']);
    fwrite($pipes[0],json_encode(['action'=>'download','id'=>$id])."\n");fclose($pipes[0]);
    $magic=fread($pipes[1],2);
    if ($magic!=="\x1f\x8b") {fclose($pipes[1]);proc_close($p);reply(400,['ok'=>false,'error'=>'فایل موجود نیست']);}
    header('Content-Type: application/gzip');
    header('Content-Disposition: attachment; filename="opengate-'.$id.'.sql.gz"');
    echo $magic;fpassthru($pipes[1]);fclose($pipes[1]);proc_close($p);exit;
}
$d=control(['action'=>$a,'id'=>$id,'confirm'=>$body['confirm']??'']);
reply(!empty($d['ok'])?200:400,$d);
