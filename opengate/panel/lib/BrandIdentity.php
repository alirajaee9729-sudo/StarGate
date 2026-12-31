<?php
function brandDb(): PDO {
    return new PDO('mysql:host='.HOST.';dbname='.DBNAME.';charset=utf8mb4',USERNAME,PASSWORD,[PDO::ATTR_ERRMODE=>PDO::ERRMODE_EXCEPTION]);
}
function brandInfo(): array {
    $defaults=['name'=>'StarFast','subtitle'=>'مدیریت ارتباط امن استارفست','title'=>'ارتباط امن و پایدار','description'=>'مدیریت ارتباط امن استارفست','url'=>'https://ovl.starfast.ir','share_version'=>'1','sizes'=>[16,32,180,192,512]];
    try {
        $raw=brandDb()->query('SELECT settings FROM ovl_brand_identity WHERE id=1')->fetchColumn();
        $data=json_decode($raw ?: '',true);
        $result=is_array($data)?array_merge($defaults,$data):$defaults;
        $file=__DIR__.'/../asset/img/brand-share.png';
        $result['share_version']=is_file($file)?substr(hash_file('sha256',$file),0,16):'1';
        return $result;
    } catch (Throwable $e) { return $defaults; }
}
