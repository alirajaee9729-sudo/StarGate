<?php
function brandDb(): PDO {
    return new PDO('mysql:host='.HOST.';dbname='.DBNAME.';charset=utf8mb4',USERNAME,PASSWORD,[PDO::ATTR_ERRMODE=>PDO::ERRMODE_EXCEPTION]);
}
function brandInfo(): array {
    $defaults=['name'=>'StarFast','subtitle'=>'مدیریت ارتباط امن استارفست','title'=>'ارتباط امن و پایدار','description'=>'مدیریت ارتباط امن استارفست','url'=>'https://ovl.starfast.ir','sizes'=>[16,32,180,192,512]];
    try {
        $raw=brandDb()->query('SELECT settings FROM ovl_brand_identity WHERE id=1')->fetchColumn();
        $data=json_decode($raw ?: '',true);
        return is_array($data)?array_merge($defaults,$data):$defaults;
    } catch (Throwable $e) { return $defaults; }
}
