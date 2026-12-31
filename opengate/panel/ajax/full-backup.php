<?php
declare(strict_types=1);
require_once dirname(__DIR__).'/lib/config.inc.php';
header('Cache-Control: no-store');
header('X-Content-Type-Options: nosniff');
header('Content-Type: application/json; charset=utf-8');
function fr(int $code,array $d): never {http_response_code($code);echo json_encode($d,JSON_INVALID_UTF8_SUBSTITUTE);exit;}
if (!$users->isLoggedIn() || $users->isAgent() || !$users->isMainAdmin()) fr(403,['ok'=>false,'error'=>'دسترسی مجاز نیست']);
if (!isset($_SESSION['ovl_full_csrf'])) $_SESSION['ovl_full_csrf']=bin2hex(random_bytes(32));
set_time_limit(0);
$dir='/var/lib/ovl-full-uploads';
function procfull(array $req,?string $path=null): array {
    $p=proc_open(['sudo','-n','/usr/local/sbin/ovl-full-backup'],[0=>['pipe','r'],1=>['pipe','w'],2=>['file','/dev/null','a']],$pipes);
    if (!$p) return ['ok'=>false,'error'=>'سرویس در دسترس نیست'];
    fwrite($pipes[0],json_encode($req,JSON_INVALID_UTF8_SUBSTITUTE)."\n");
    if ($path!==null) {$f=fopen($path,'rb');if ($f) {stream_copy_to_stream($f,$pipes[0]);fclose($f);}}
    fclose($pipes[0]);$out=stream_get_contents($pipes[1]);fclose($pipes[1]);proc_close($p);
    $d=json_decode($out,true);return is_array($d)?$d:['ok'=>false,'error'=>'پاسخ سرویس معتبر نیست'];
}
if ($_SERVER['REQUEST_METHOD']==='GET') {
    if (isset($_GET['download'])) {
        $t=$_GET['download'];
        if (!is_string($t) || !preg_match('/^[a-f0-9]{32}$/D',$t) || !isset($_SESSION['ovl_full_tickets'][$t])) fr(403,['ok'=>false]);
        $v=$_SESSION['ovl_full_tickets'][$t];unset($_SESSION['ovl_full_tickets'][$t]);
        if ($v['until']<time()) fr(403,['ok'=>false]);
        session_write_close();
        $p=proc_open(['sudo','-n','/usr/local/sbin/ovl-full-backup'],[0=>['pipe','r'],1=>['pipe','w'],2=>['file','/dev/null','a']],$pipes);
        if (!$p) fr(503,['ok'=>false]);
        fwrite($pipes[0],json_encode(['action'=>'download','id'=>$v['id']])."\n");fclose($pipes[0]);
        $magic=fread($pipes[1],8);
        if ($magic!=='OVLFULL1') {fclose($pipes[1]);proc_close($p);fr(400,['ok'=>false]);}
        header('Content-Type: application/octet-stream');
        header('Content-Disposition: attachment; filename="opengate-'.$v['id'].'.ovlfull"');
        echo $magic;fpassthru($pipes[1]);fclose($pipes[1]);proc_close($p);exit;
    }
    fr(200,['ok'=>true,'csrf'=>$_SESSION['ovl_full_csrf']]);
}
if ($_SERVER['REQUEST_METHOD']!=='POST' || !is_string($_SERVER['HTTP_X_OVL_CSRF']??null) ||
    !hash_equals($_SESSION['ovl_full_csrf'],$_SERVER['HTTP_X_OVL_CSRF'])) fr(403,['ok'=>false,'error'=>'فرم را تازه کنید']);
if (($_GET['action']??'')==='chunk') {
    $id=$_GET['id']??'';$offset=filter_var($_GET['offset']??null,FILTER_VALIDATE_INT);
    if (!is_string($id) || !preg_match('/^[a-f0-9]{32}$/D',$id) || $offset===false || !isset($_SESSION['ovl_full_uploads'][$id])) fr(400,['ok'=>false,'error'=>'بارگذاری معتبر نیست']);
    $path=$dir.'/'.$id;$size=$_SESSION['ovl_full_uploads'][$id];$data=file_get_contents('php://input',false,null,0,524289);
    if ($data===false || strlen($data)>524288 || $offset<0 || $offset+strlen($data)>$size || !is_file($path) || filesize($path)!==$offset)
        fr(400,['ok'=>false,'error'=>'بخش فایل معتبر نیست']);
    if (file_put_contents($path,$data,FILE_APPEND|LOCK_EX)!==strlen($data)) fr(503,['ok'=>false,'error'=>'فضای موقت در دسترس نیست']);
    fr(200,['ok'=>true]);
}
$d=json_decode(file_get_contents('php://input',false,null,0,4097),true);
if (!is_array($d)) fr(400,['ok'=>false,'error'=>'درخواست نامعتبر']);
$a=$d['action']??'';$id=$d['id']??'';
if ($a==='upload-start') {
    $n=$d['size']??0;
    if (!is_int($n) || $n<52 || $n>2147483648) fr(400,['ok'=>false,'error'=>'حداکثر حجم ۲ گیبی‌بایت است']);
    foreach (glob($dir.'/*')?:[] as $p) if (preg_match('/\/[a-f0-9]{32}$/D',$p) && filemtime($p)<time()-3600) unlink($p);
    $token=bin2hex(random_bytes(16));
    if (file_put_contents($dir.'/'.$token,'',LOCK_EX)===false) fr(503,['ok'=>false,'error'=>'فضای موقت در دسترس نیست']);
    chmod($dir.'/'.$token,0600);$_SESSION['ovl_full_uploads']=[$token=>$n];fr(200,['ok'=>true,'upload'=>$token]);
}
if ($a==='ticket') {
    if (!is_string($id) || !preg_match('/^[a-f0-9]{64}$/D',$id)) fr(400,['ok'=>false]);
    $token=bin2hex(random_bytes(16));$_SESSION['ovl_full_tickets']=[$token=>['id'=>$id,'until'=>time()+120]];
    fr(200,['ok'=>true,'url'=>'ajax/full-backup.php?download='.$token]);
}
if (!in_array($a,['status','export','stage','inspect','restore'],true)) fr(400,['ok'=>false,'error'=>'درخواست نامعتبر']);
$path=null;
if ($a==='stage') {
    $u=$d['upload']??'';
    if (!is_string($u) || !preg_match('/^[a-f0-9]{32}$/D',$u) || !isset($_SESSION['ovl_full_uploads'][$u])) fr(400,['ok'=>false,'error'=>'بارگذاری معتبر نیست']);
    $path=$dir.'/'.$u;
    if (!is_file($path) || filesize($path)!==$_SESSION['ovl_full_uploads'][$u]) fr(400,['ok'=>false,'error'=>'بارگذاری کامل نشده است']);
    unset($_SESSION['ovl_full_uploads'][$u]);
}
if (in_array($a,['export','stage','inspect','restore'],true) && (!is_string($d['password']??null) || strlen($d['password'])>1024))
    fr(400,['ok'=>false,'error'=>'گذرواژه معتبر نیست']);
session_write_close();
try {$r=procfull(['action'=>$a,'id'=>$id,'password'=>$d['password']??'',
    'confirm'=>$d['confirm']??'','ack'=>$d['ack']??false,'mapping'=>$d['mapping']??[]],$path);}
finally {if ($path!==null && is_file($path)) unlink($path);}
fr(!empty($r['ok'])?200:400,$r);
