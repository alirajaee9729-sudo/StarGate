<?php
declare(strict_types=1);
require_once dirname(__DIR__) . '/lib/config.inc.php';
require_once dirname(__DIR__) . '/lib/WgPool.php';
$users->justUser();
header('Cache-Control: no-store');
header('X-Content-Type-Options: nosniff');

function wg_json(int $status, array $data): never {
    http_response_code($status);
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode($data, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    exit;
}
function wg_pdo(): PDO {
    require_once dirname(__DIR__) . '/lib/config.db.php';
    return new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME, USERNAME, PASSWORD, [
        PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
        PDO::ATTR_EMULATE_PREPARES => false,
        PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC
    ]);
}
function wg_key(): string {
    $key = @file_get_contents('/etc/ovl/wg-private-key.key');
    if ($key === false || strlen($key) !== SODIUM_CRYPTO_SECRETBOX_KEYBYTES) throw new RuntimeException('WireGuard encryption key unavailable');
    return $key;
}
function wg_encrypt(string $plain): string {
    $nonce = random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES);
    return base64_encode($nonce . sodium_crypto_secretbox($plain, $nonce, wg_key()));
}
function wg_decrypt(string $encoded): string {
    $raw = base64_decode($encoded, true);
    if ($raw === false || strlen($raw) <= SODIUM_CRYPTO_SECRETBOX_NONCEBYTES) throw new RuntimeException('Invalid encrypted private key');
    $nonce = substr($raw, 0, SODIUM_CRYPTO_SECRETBOX_NONCEBYTES);
    $plain = sodium_crypto_secretbox_open(substr($raw, SODIUM_CRYPTO_SECRETBOX_NONCEBYTES), $nonce, wg_key());
    if ($plain === false) throw new RuntimeException('Unable to decrypt private key');
    return $plain;
}
function wg_preferences_table(PDO $pdo): void {
    $pdo->exec("CREATE TABLE IF NOT EXISTS ovl_wg_user_preferences (
        user_id INT NOT NULL PRIMARY KEY,
        selected_servers TEXT NOT NULL,
        updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci");
}
function wg_ensure_default_peers(PDO $pdo, array $user, bool $active, ?array $requested = null): array {
    $uid=(int)$user['id'];
    if ($requested !== null) {
        $validQ=$pdo->query("SELECT server_name FROM ovl_wireguard_servers WHERE enabled=1");
        $valid=array_column($validQ->fetchAll(PDO::FETCH_ASSOC),'server_name');
        $selected=array_values(array_unique(array_intersect(array_map('strval',$requested),$valid)));
        $save=$pdo->prepare("INSERT INTO ovl_wg_user_preferences(user_id,selected_servers) VALUES(?,?) ON DUPLICATE KEY UPDATE selected_servers=VALUES(selected_servers)");
        $save->execute([$uid,json_encode($selected,JSON_UNESCAPED_UNICODE)]);
        foreach($valid as $sn){
            if(in_array($sn,$selected,true)){
                $restore=$pdo->prepare("UPDATE ovl_vpn_peers SET enabled=IF(revoked=0 AND policy_disabled=0 AND ?=1,1,enabled) WHERE user_id=? AND server=?");
                $restore->execute([$active?1:0,$uid,$sn]);
            } else {
                $disable=$pdo->prepare("UPDATE ovl_vpn_peers SET enabled=0 WHERE user_id=? AND server=? AND revoked=0 AND policy_disabled=0");
                $disable->execute([$uid,$sn]);
            }
        }
    } else {
        $pref=$pdo->prepare("SELECT selected_servers FROM ovl_wg_user_preferences WHERE user_id=? LIMIT 1");
        $pref->execute([$uid]);
        $raw=$pref->fetchColumn();
        if ($raw===false) $selected=null; // legacy users: all currently enabled WireGuard servers
        else { $decoded=json_decode((string)$raw,true); $selected=is_array($decoded)?$decoded:[]; }
    }
    $q=$pdo->query("SELECT server_name,public_key FROM ovl_wireguard_servers WHERE enabled=1 ORDER BY server_name");
    $servers=$q->fetchAll(PDO::FETCH_ASSOC); $created=[]; $skipped=[];
    foreach($servers as $server){
        $sn=(string)$server['server_name'];
        $isSelected=($selected===null || in_array($sn,$selected,true));
        if($isSelected && $active){
            $restore=$pdo->prepare("UPDATE ovl_vpn_peers SET enabled=1,policy_disabled=0 WHERE user_id=? AND server=? AND revoked=0");
            $restore->execute([$uid,$sn]);
        } elseif(!$isSelected){
            $disable=$pdo->prepare("UPDATE ovl_vpn_peers SET enabled=0 WHERE user_id=? AND server=? AND revoked=0 AND policy_disabled=0");
            $disable->execute([$uid,$sn]);
        }
    }
    foreach($servers as $server){
        $sn=(string)$server['server_name'];
        if($selected!==null && !in_array($sn,$selected,true)) continue;
        // A manually revoked peer must never be silently re-enabled. When an
        // administrator explicitly selects this server again, provision a fresh
        // peer instead of treating the revoked row as an existing profile.
        $exists=$pdo->prepare("SELECT id FROM ovl_vpn_peers WHERE user_id=? AND server=? AND revoked=0 LIMIT 1");
        $exists->execute([$uid,$sn]);
        if($exists->fetchColumn()){ $skipped[]=$sn; continue; }
        $revokedQ=$pdo->prepare("SELECT COUNT(*) FROM ovl_vpn_peers WHERE user_id=? AND server=? AND revoked=1");
        $revokedQ->execute([$uid,$sn]);
        if((int)$revokedQ->fetchColumn()>0 && $requested===null){ $skipped[]=$sn; continue; }
        $deviceId='auto-'.bin2hex(random_bytes(12));
        $deviceName='OVL-'.$sn.'-'.strtoupper(substr(bin2hex(random_bytes(3)),0,6));
        $raw=random_bytes(32); $priv=base64_encode($raw); $pub=base64_encode(sodium_crypto_scalarmult_base($raw));
        $usedQ=$pdo->prepare("SELECT tunnel_ip FROM ovl_vpn_peers WHERE server=?"); $usedQ->execute([$sn]);
        $used=array_fill_keys($usedQ->fetchAll(PDO::FETCH_COLUMN),true); $ip=null;
        $ip=ovlPoolAddress($pdo,$sn,$used);
        if($ip===null) continue;
        $ins=$pdo->prepare("INSERT INTO ovl_vpn_peers(user_id,profile_name,device_id,device_name,server,public_key,private_key_enc,tunnel_ip,enabled,revoked,policy_disabled,last_input_bytes,last_output_bytes) VALUES(?,?,?,?,?,?,?,?,?,0,?,0,0)");
        $ins->execute([$uid,$user['profile_name'],$deviceId,$deviceName,$sn,$pub,wg_encrypt($priv),$ip,$active?1:0,0]);
        $created[]=$sn;
    }
    return ['created'=>$created,'already_present'=>$skipped,'selected'=>$selected];
}
function wg_build_config(array $peer, array $server): string {
    $privateKey=wg_decrypt((string)$peer['private_key_enc']);
    return "[Interface]\nPrivateKey = ".$privateKey."\nAddress = ".$peer['tunnel_ip']."/32\nDNS = 1.1.1.1, 1.0.0.1\nMTU = 1380\n\n[Peer]\nPublicKey = ".$server['public_key']."\nEndpoint = ".$server['endpoint'].":".(int)$server['listen_port']."\nAllowedIPs = 0.0.0.0/0\nPersistentKeepalive = 25\n";
}
function wg_customer_active(PDO $pdo, int $cid): array {
    $q = $pdo->prepare("SELECT id,profile_name,blocked,trash,date_end,onsession,`limit`,base_limit FROM users WHERE id=? LIMIT 1");
    $q->execute([$cid]);
    $user = $q->fetch();
    if (!$user) wg_json(404,['ok'=>false,'error'=>'not_found']);
    $u = $pdo->prepare("SELECT COALESCE((SELECT SUM(total) FROM data_usage WHERE cust_id=? AND LOWER(type) IN ('main','swap','openvpn','ovpn')),0) + COALESCE((SELECT SUM(total_input_bytes + total_output_bytes) / 1000000.0 FROM ovl_vpn_sessions WHERE user_id=? AND protocol IN ('ocserv','ikev2','l2tp','wireguard')),0)");
    $u->execute([$cid,$cid]);
    $usage = (int)$u->fetchColumn();
    $active = $user['blocked']==='no' && $user['trash']==='no' && (int)$user['date_end']>time()
        && (int)$user['onsession']>0
        && ((int)$user['limit']<=0 || ($usage-(int)$user['base_limit'])<((int)$user['limit']*1000));
    return [$user,$active];
}
try {
    if (($_SERVER['REQUEST_METHOD'] ?? '') !== 'POST') wg_json(405,['ok'=>false,'error'=>'method']);
    $origin=(string)($_SERVER['HTTP_ORIGIN'] ?? '');
    if ($origin!=='') {
        $originHost=parse_url($origin,PHP_URL_HOST);
        $requestHost=preg_replace('/:\\d+$/','',(string)($_SERVER['HTTP_HOST'] ?? ''));
        if (!$originHost || strcasecmp((string)$originHost,$requestHost)!==0) wg_json(403,['ok'=>false,'error'=>'origin']);
    }
    $payload=json_decode((string)file_get_contents('php://input'),true);
    if (!is_array($payload)) wg_json(400,['ok'=>false,'error'=>'payload']);
    $cid=filter_var($payload['cid'] ?? null,FILTER_VALIDATE_INT);
    if (!$cid || $cid<1) wg_json(400,['ok'=>false,'error'=>'customer']);
    if ($users->isAgent() && !$users->ownsCustomer((int)$cid)) wg_json(403,['ok'=>false,'error'=>'forbidden']);
    $pdo=wg_pdo();
    [$user,$active]=wg_customer_active($pdo,(int)$cid);
    $action=(string)($payload['action'] ?? '');

    if ($action==='list') {
        $autoResult=wg_ensure_default_peers($pdo,$user,$active);
        $servers=$pdo->query("SELECT server_name,endpoint,listen_port FROM ovl_wireguard_servers WHERE enabled=1 ORDER BY server_name")->fetchAll();
        foreach ($servers as &$server) {
            $q=$pdo->prepare("SELECT p.id,p.device_id,p.device_name,p.tunnel_ip,p.enabled,p.created_at,
                COALESCE(s.status,'stopped') session_status,COALESCE(s.last_update,0) last_update
                FROM ovl_vpn_peers p
                LEFT JOIN ovl_vpn_sessions s ON s.external_session_id=p.public_key AND s.protocol='wireguard' AND s.server=p.server
                WHERE p.user_id=? AND p.server=? ORDER BY p.created_at DESC");
            $q->execute([(int)$cid,$server['server_name']]);
            $server['devices']=$q->fetchAll();
            foreach ($server['devices'] as &$d) {
                $d['online']=(int)$d['enabled']===1 && $d['session_status']==='active' && (int)$d['last_update']>=time()-180;
                unset($d['session_status']);
            }
            unset($d);
        }
        unset($server);
        wg_json(200,['ok'=>true,'active_account'=>$active,'servers'=>$servers,'auto_provision'=>$autoResult]);
    }

    if ($action==='auto_create') {
        $requested=$payload['servers'] ?? [];
        if(!is_array($requested)) wg_json(400,['ok'=>false,'error'=>'servers']);
        $result=wg_ensure_default_peers($pdo,$user,$active,array_values(array_filter($requested,'is_string')));
        wg_json(200,['ok'=>true,'active_account'=>$active,'result'=>$result,'message'=>'پروفایل‌های WireGuard انتخاب‌شده ایجاد/بررسی شدند.']);
    }

    if ($action==='download_zip') {
        if(!$active) wg_json(409,['ok'=>false,'error'=>'disabled','message'=>'حساب کاربر مجاز به دریافت پروفایل نیست.']);
        if(!class_exists('ZipArchive')) wg_json(500,['ok'=>false,'error'=>'zip_unavailable']);
        $rows=$pdo->prepare("SELECT p.device_name,p.tunnel_ip,p.private_key_enc,p.server,s.endpoint,s.listen_port,s.public_key FROM ovl_vpn_peers p JOIN ovl_wireguard_servers s ON s.server_name=p.server WHERE p.user_id=? AND p.enabled=1 AND p.revoked=0 AND s.enabled=1 ORDER BY p.server");
        $rows->execute([$cid]); $items=$rows->fetchAll(PDO::FETCH_ASSOC);
        if(!$items) wg_json(404,['ok'=>false,'error'=>'no_profiles','message'=>'پروفایل فعالی برای بسته ZIP وجود ندارد.']);
        $tmp=tempnam(sys_get_temp_dir(),'ovlwg'); $zip=new ZipArchive();
        if($zip->open($tmp,ZipArchive::OVERWRITE)!==true) wg_json(500,['ok'=>false,'error'=>'zip_create']);
        foreach($items as $item){$filename='OVL-'.preg_replace('/[^A-Za-z0-9_-]/','-',(string)$item['server']).'-'.preg_replace('/[^A-Za-z0-9_-]/','-',(string)$item['device_name']).'.conf';$zip->addFromString($filename,wg_build_config($item,$item));}
        $zip->close(); $bytes=file_get_contents($tmp); @unlink($tmp);
        header('Content-Type: application/zip'); header('Content-Disposition: attachment; filename="OVL-WireGuard-Profiles.zip"'); header('Content-Length: '.strlen($bytes)); echo $bytes; exit;
    }

    $serverName=trim((string)($payload['server'] ?? 'ger2'));
    if (!preg_match('/^[a-zA-Z0-9_-]{1,30}$/D',$serverName)) wg_json(400,['ok'=>false,'error'=>'server']);
    $serverQ=$pdo->prepare("SELECT server_name,endpoint,listen_port,public_key FROM ovl_wireguard_servers WHERE server_name=? AND enabled=1 LIMIT 1");
    $serverQ->execute([$serverName]);
    $server=$serverQ->fetch();
    if (!$server) wg_json(404,['ok'=>false,'error'=>'server_unavailable','message'=>'این سرور هنوز برای WireGuard فعال نشده است.']);

    if ($action==='create') {
        if (!$active) wg_json(409,['ok'=>false,'error'=>'account_blocked','message'=>'حساب کاربر مسدود، منقضی یا فاقد حجم مجاز است.']);
        $deviceName=trim((string)($payload['device_name'] ?? ''));
        $deviceName=preg_replace('/[^\\p{L}\\p{N} _.-]/u','',$deviceName);
        $deviceName=mb_substr($deviceName,0,60);
        if ($deviceName==='') wg_json(400,['ok'=>false,'error'=>'device_name','message'=>'نام دستگاه را وارد کنید.']);
        $deviceId=bin2hex(random_bytes(16));
        $privateRaw=random_bytes(32);
        $privateKey=base64_encode($privateRaw);
        $publicKey=base64_encode(sodium_crypto_scalarmult_base($privateRaw));
        $pdo->beginTransaction();
        $lock=$pdo->prepare("SELECT id FROM users WHERE id=? FOR UPDATE");
        $lock->execute([$cid]);
        $usedQ=$pdo->prepare("SELECT tunnel_ip FROM ovl_vpn_peers WHERE server=?");
        $usedQ->execute([$serverName]);
        $used=array_fill_keys($usedQ->fetchAll(PDO::FETCH_COLUMN),true);
        $tunnelIp=null;
        $tunnelIp=ovlPoolAddress($pdo,$serverName,$used);
        if($tunnelIp===null){$pdo->rollBack();wg_json(409,['ok'=>false,'error'=>'pool_full']);}
        $ins=$pdo->prepare("INSERT INTO ovl_vpn_peers
            (user_id,profile_name,device_id,device_name,server,public_key,private_key_enc,tunnel_ip,enabled,last_input_bytes,last_output_bytes)
            VALUES (?,?,?,?,?,?,?,?,1,0,0)");
        $ins->execute([(int)$user['id'],$user['profile_name'],$deviceId,$deviceName,$serverName,$publicKey,wg_encrypt($privateKey),$tunnelIp]);
        $id=(int)$pdo->lastInsertId();
        $pdo->commit();
        wg_json(200,['ok'=>true,'id'=>$id,'device_id'=>$deviceId,'device_name'=>$deviceName,'server'=>$serverName,
            'tunnel_ip'=>$tunnelIp,'message'=>'پروفایل ساخته شد؛ پس از همگام‌سازی سرور آماده اتصال می‌شود.']);
    }

    if ($action==='revoke') {
        $id=filter_var($payload['id'] ?? null,FILTER_VALIDATE_INT);
        if(!$id) wg_json(400,['ok'=>false,'error'=>'id']);
        $q=$pdo->prepare("UPDATE ovl_vpn_peers SET enabled=0, revoked=1, policy_disabled=0 WHERE id=? AND user_id=? AND server=?");
        $q->execute([$id,$cid,$serverName]);
        if(!$q->rowCount()) wg_json(404,['ok'=>false,'error'=>'not_found']);
        wg_json(200,['ok'=>true,'message'=>'دستگاه غیرفعال شد؛ همگام‌سازی سرور حداکثر تا ۳۰ ثانیه انجام می‌شود.']);
    }

    if ($action==='download') {
        $id=filter_var($payload['id'] ?? null,FILTER_VALIDATE_INT);
        if(!$id) wg_json(400,['ok'=>false,'error'=>'id']);
        $q=$pdo->prepare("SELECT device_name,tunnel_ip,public_key,private_key_enc,enabled FROM ovl_vpn_peers WHERE id=? AND user_id=? AND server=? LIMIT 1");
        $q->execute([$id,$cid,$serverName]);
        $peer=$q->fetch();
        if(!$peer) wg_json(404,['ok'=>false,'error'=>'not_found']);
        if((int)$peer['enabled']!==1 || !$active) wg_json(409,['ok'=>false,'error'=>'disabled','message'=>'این پروفایل غیرفعال است یا حساب کاربر مجاز نیست.']);
        $config=wg_build_config($peer,$server);
        header('Content-Type: application/octet-stream');
        header('Content-Disposition: attachment; filename="OVL-'.preg_replace('/[^A-Za-z0-9_-]/','-',$serverName).'-'.preg_replace('/[^A-Za-z0-9_-]/','-',(string)$peer['device_name']).'.conf"');
        echo $config;
        exit;
    }
    wg_json(400,['ok'=>false,'error'=>'action']);
} catch(Throwable $e) {
    if(isset($pdo) && $pdo instanceof PDO && $pdo->inTransaction()) $pdo->rollBack();
    error_log('[OVL-WG-UI] '.get_class($e).': '.$e->getMessage());
    wg_json(500,['ok'=>false,'error'=>'internal','message'=>'خطای داخلی در مدیریت WireGuard']);
}
