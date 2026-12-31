<?php
require_once dirname(__DIR__).'/lib/config.inc.php';
if ($_SERVER['REQUEST_METHOD']!=='POST' || !$users->isLoggedIn() || $users->isAgent() || !$users->isMainAdmin() ||
    !is_string($_POST['csrf'] ?? null) || !hash_equals($_SESSION['brand_csrf'],$_POST['csrf'])) {http_response_code(403);exit;}
try {
 $db=brandDb();
 $data=brandInfo();
 foreach (['name','subtitle','title','description','url'] as $k) {
    if (!isset($_POST[$k]) || !is_string($_POST[$k]) || strlen($_POST[$k])>2000) throw new Exception();
    $data[$k]=trim($_POST[$k]);
 }
 $url=parse_url($data['url']);
 if (!$url || ($url['scheme']??'')!=='https' || empty($url['host']) || !empty($url['path']) && $url['path']!=='/' || isset($url['query']) || isset($url['fragment']) || isset($url['user'])) throw new Exception();
 $data['url']=rtrim($data['url'],'/');
 $sizes=array_unique(array_map('intval',array_filter(explode(',',$_POST['sizes'] ?? ''),static fn($v)=>trim($v)!=='')));
 if (!$sizes || count($sizes)>32 || min($sizes)<16 || max($sizes)>2048) throw new Exception();
 $data['sizes']=array_values($sizes);
 $images=[];
 $decode=function($file) {
    if (($file['error']??1)!==UPLOAD_ERR_OK || ($file['size']??0)>10000000) throw new Exception();
    $info=@getimagesize($file['tmp_name']);
    if (!$info || $info[2]!==IMAGETYPE_PNG || $info[0]*$info[1]>16000000) throw new Exception();
    $im=@imagecreatefrompng($file['tmp_name']);
    if (!$im) throw new Exception();
    return $im;
 };
 $render=function($src,$w,$h) {
    $out=imagecreatetruecolor($w,$h);
    imagealphablending($out,false);imagesavealpha($out,true);
    $clear=imagecolorallocatealpha($out,0,0,0,127);imagefill($out,0,0,$clear);
    $sw=imagesx($src);$sh=imagesy($src);$scale=min($w/$sw,$h/$sh);
    $nw=max(1,(int)round($sw*$scale));$nh=max(1,(int)round($sh*$scale));
    imagecopyresampled($out,$src,(int)(($w-$nw)/2),(int)(($h-$nh)/2),0,0,$nw,$nh,$sw,$sh);
    ob_start();imagepng($out);return ob_get_clean();
 };
 if (isset($_FILES['logo']) && $_FILES['logo']['error']!==UPLOAD_ERR_NO_FILE) {
    $src=$decode($_FILES['logo']);
    $images['logo']=$render($src,imagesx($src),imagesy($src));
    foreach (array_unique(array_merge($sizes,[16,32,180])) as $n) $images[(string)$n]=$render($src,$n,$n);
    $images['share']=$render($src,1200,630);
 } else {
    $q=$db->prepare('SELECT png FROM ovl_brand_images WHERE slot=?');$q->execute(['logo']);$raw=$q->fetchColumn();
    $src=$raw?imagecreatefromstring($raw):imagecreatefrompng(dirname(__DIR__).'/asset/img/starfast-vpn-logo.png');
    $exists=$db->prepare('SELECT 1 FROM ovl_brand_images WHERE slot=?');
    foreach ($sizes as $n) {
      $exists->execute([(string)$n]);
      if (!$exists->fetchColumn()) $images[(string)$n]=$render($src,$n,$n);
    }
 }
 if (isset($_FILES['share']) && $_FILES['share']['error']!==UPLOAD_ERR_NO_FILE)
    $images['share']=$render($decode($_FILES['share']),1200,630);
 foreach ($_FILES['custom']['name'] ?? [] as $n=>$name) {
    if (($_FILES['custom']['error'][$n]??1)===UPLOAD_ERR_NO_FILE) continue;
    if (!in_array((int)$n,$sizes,true)) throw new Exception();
    $file=[];foreach (['tmp_name','size','error'] as $k) $file[$k]=$_FILES['custom'][$k][$n];
    $images[(string)$n]=$render($decode($file),(int)$n,(int)$n);
 }
 $db->beginTransaction();
 $q=$db->prepare('INSERT INTO ovl_brand_images(slot,png) VALUES (?,?) ON DUPLICATE KEY UPDATE png=VALUES(png)');
 foreach ($images as $slot=>$png) $q->execute([(string)$slot,$png]);
 $q=$db->prepare('INSERT INTO ovl_brand_identity(id,settings) VALUES (1,?) ON DUPLICATE KEY UPDATE settings=VALUES(settings)');
 $q->execute([json_encode($data,JSON_THROW_ON_ERROR|JSON_UNESCAPED_UNICODE)]);
 $db->commit();
 $q=$db->prepare('SELECT png FROM ovl_brand_images WHERE slot=?');$q->execute(['share']);
 $share=$q->fetchColumn();
 if (!$share || file_put_contents(dirname(__DIR__).'/asset/img/brand-share.png',$share,LOCK_EX)===false)
    throw new Exception('Public share image write failed');
 $_SESSION['brand_result']='تنظیمات ذخیره شد';
} catch(Throwable $e) {
 if (isset($db) && $db->inTransaction()) $db->rollBack();
 $_SESSION['brand_result']='ذخیره انجام نشد. اطلاعات و فایل PNG را بررسی کنید';
}
header('Location: ../adminpanel.php#brand',true,303);
