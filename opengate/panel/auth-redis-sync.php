<?php
declare(strict_types=1);
require_once __DIR__ . '/lib/config.inc.php';
require_once __DIR__ . '/vendor/autoload.php';
use Predis\Client;

try {
    $db = new DB();
    $redis = new Client();

    $users = $db->query("SELECT id, profile_name, auth_password, onsession, blocked, trash, date_end FROM users", [])->results();
    $swaps = $db->query("SELECT s.profile_name, s.customer_id, u.blocked AS customer_blocked, u.date_end, u.trash FROM swap s JOIN users u ON u.id=s.customer_id", [])->results();

    $activeUsers = [];
    $activeSwaps = [];
    $downProfiles = [];
    $userIdMap = [];

    foreach ($users as $u) {
        $id=(string)$u->id; $name=(string)$u->profile_name;
        if ($name==='') continue;
        $downProfiles[$name]=$id;
        if ((string)$u->trash==='no') $userIdMap[$id][]=$name;
        if ((string)$u->trash==='no' && (string)$u->blocked==='no' && (int)$u->date_end>time()) {
            $activeUsers[$name]=['id'=>$id,'mobile'=>(string)$u->auth_password];
            $redis->set('user-dup:'.$id,max(0,(int)$u->onsession));
        } else {
            $redis->del('user-dup:'.$id);
        }
    }

    foreach ($swaps as $s) {
        $name=(string)$s->profile_name; $id=(string)$s->customer_id;
        if ($name==='') continue;
        $downProfiles[$name]=$id;
        $userIdMap[$id][]=$name;
        if ((string)$s->trash==='no' && (string)$s->customer_blocked==='no' && (int)$s->date_end>time()) {
            $activeSwaps[$name]=$id;
        }
    }

    foreach ($activeUsers as $name=>$v) {
        $redis->set('user:'.$name,$v['id']);
        $redis->set('user:soft:'.$name,$v['mobile']);
        $redis->set('user-radius:'.$name,$v['mobile']);
    }
    foreach ($activeSwaps as $name=>$id) $redis->set('user:'.$name,$id);
    foreach ($downProfiles as $name=>$id) $redis->set('down-user:'.$name,$id);

    $keepUser=$activeUsers+$activeSwaps;
    $patterns=['user:*'=>'user','user:soft:*'=>'soft','user-radius:*'=>'radius','down-user:*'=>'down'];
    foreach ($patterns as $pattern=>$kind) {
        $cursor='0';
        do {
            $scan=$redis->scan($cursor,['match'=>$pattern,'count'=>500]);
            $cursor=(string)$scan[0];
            foreach ($scan[1] as $key) {
                if ($kind==='user' && str_starts_with((string)$key,'user:soft:')) continue;
                $prefix=['user'=>'user:','soft'=>'user:soft:','radius'=>'user-radius:','down'=>'down-user:'][$kind];
                $name=substr((string)$key,strlen($prefix));
                $keep=($kind==='user') ? isset($keepUser[$name]) : (($kind==='down') ? isset($downProfiles[$name]) : isset($activeUsers[$name]));
                if (!$keep) $redis->del($key);
            }
        } while ($cursor!=='0');
    }

    foreach ($userIdMap as $id=>$names) {
        $key='user-id:'.$id; $redis->del($key);
        foreach (array_unique($names) as $name) $redis->sadd($key,$name);
    }
    $validIds=array_fill_keys(array_keys($userIdMap),true);
    $cursor='0';
    do {
        $scan=$redis->scan($cursor,['match'=>'user-id:*','count'=>500]);
        $cursor=(string)$scan[0];
        foreach ($scan[1] as $key) {
            $id=substr((string)$key,8);
            if (!isset($validIds[$id])) $redis->del($key);
        }
    } while ($cursor!=='0');

    echo 'OK active_users='.count($activeUsers).' active_swaps='.count($activeSwaps).' duplicate_limits='.count($activeUsers).' user_id_sets='.count($userIdMap).PHP_EOL;
} catch (Throwable $e) {
    fwrite(STDERR,'AUTH_REDIS_SYNC_FAILED: '.get_class($e).PHP_EOL);
    exit(1);
}
