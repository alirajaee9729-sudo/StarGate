<?php
header("Content-Type: application/json");
require_once __DIR__ . '/lib/config.inc.php';
require_once __DIR__ . '/vendor/autoload.php';
use Predis\Client;
try {
    if(!isset($GLOBALS['argv']))
    {
        Redirect::to('login');
        exit();
    }
    $db = new DB;
    $redis = new Client();

    // Find Online session and without session in online cutomer**************
	$time = time();
	$allSession = $redis->keys('on:*');
	foreach ($allSession as $key) {
		$session = $redis->hgetall($key);
		
		if($time - 600 > $session['connection_time']) {
			$sqlCheck = "SELECT * FROM online_customer WHERE profile_name = ? AND server = ?";
			if($db->query($sqlCheck, [$session['username'], $session['server_name']])->count()) {
				echo "Find Session in Online Customer DB:: {$session['username']}<br/>";
			} else {
                $custid = $session['cust_id'];
				$redis->multi();
                $redis->srem('on-id:' . $custid, $session['username'] . ":" . $session['server_name']);
                $redis->del($key);
				$redis->lPush('lost-session', $custid . ":" . $session['username'] . ":"  . $session['server_name'] . ":" . $time);
                $redis->exec();
                echo "Dont find the session in online Customer:: {$session['username']}<br/>";
			}
		}
	}

    //*****Delete on-id without online user in on:*:profilename********* */
    /*
    $pattern = 'on-id:*';
    $cursor = '0';

    do {
        // استفاده از دستور SCAN برای پیدا کردن کلیدها
        $result = $redis->scan($cursor, ['match' => $pattern, 'count' => 100]);
        $cursor = $result[0];
        $keys = $result[1];

        foreach ($keys as $key) {
            // بررسی نوع داده کلید
            $type = $redis->type($key);

            // فقط اگر نوع داده "list" باشد، ادامه بده
            if ($type == 'list') {
                // دریافت تمامی مقادیر درون لیست
                $listLength = $redis->llen($key);
                for ($i = 0; $i < $listLength; $i++) {
                    $member = $redis->lindex($key, $i);

                    // بررسی وجود کلیدی به شکل on:*:مقدار
                    $searchPattern = 'on:*:' . $member;
                    $searchCursor = '0';
                    $exists = false;

                    do {
                        $searchResult = $redis->scan($searchCursor, ['match' => $searchPattern, 'count' => 100]);
                        $searchCursor = $searchResult[0];
                        if (!empty($searchResult[1])) {
                            $exists = true;
                            break;
                        }
                    } while ($searchCursor != '0');

                    // اگر کلید موجود نیست، حذف مقدار از لیست
                    if (!$exists) {
                        $redis->lrem($key, 0, $member);
                        echo "Removed $member from $key\n";
                        //echo "this is>>>> $member from $key\n***************";
                    }
                }
            } else {
                echo "Skipping key $key of type $type\n";
            }
        }
    } while ($cursor != '0');

    echo "Done.\n";
    */

    // Delete OLD Key*******************
    $pattern = 'user*';
    $cursor = '0';
    do {
        $result = $redis->scan($cursor, ['match' => $pattern, 'count' => 100]);
        $cursor = $result[0];
        $keys = $result[1];

        if (!empty($keys)) {
            $redis->del($keys);
        }
    } while ($cursor != '0');



    //*********Get All User Profile without trash and block  */
    $sql_getUsers = "SELECT `id`, `profile_name`, `auth_password` FROM `users` WHERE `trash` = 'no' AND `blocked` = 'no' AND users.date_end > UNIX_TIMESTAMP();"; // "SELECT `id`, `profile_name`, `auth_password` FROM `users` WHERE `trash` = 'no' AND `blocked` = 'no';"
    $results = $db->query($sql_getUsers,[])->results();

    foreach($results as $user) {
        $redisKey = "user:" . $user->profile_name;
        $redisValue = $user->id;
        $redis->set($redisKey, $redisValue);
    }

    //*****Get Swap Account Without Block AND radius swap Account is Exp  */
    $sql_getswap = "SELECT swap.* FROM swap JOIN users ON swap.customer_id = users.id WHERE users.date_end > UNIX_TIMESTAMP() AND users.blocked = 'no' ORDER BY id ASC"; // "SELECT swap.* FROM swap JOIN users ON swap.customer_id = users.id WHERE NOT (users.type = 'ra' AND users.date_end < UNIX_TIMESTAMP()) AND users.blocked = 'no' ORDER BY id ASC";
    $results_swap = $db->query($sql_getswap,[])->results();

    foreach($results_swap as $user) {
        $redisKey = "user:" . $user->profile_name;
        $redisValue = $user->customer_id;
        $redis->set($redisKey, $redisValue);
    }


    //*******Get Radius Auth Users FROM users DB For Autentication************ */
    $sql_getUsers_auth = "SELECT `profile_name`, `auth_password` FROM `users` WHERE `trash` = 'no' AND `blocked` = 'no' AND date_end > UNIX_TIMESTAMP();"; //AND `type` = 'ra' AND `date_end` > UNIX_TIMESTAMP()
    $results_auth = $db->query($sql_getUsers_auth,[])->results();

    foreach($results_auth as $user) {
        $redisKey = "user-radius:" . $user->profile_name;
        $redisValue = $user->auth_password;
        $redis->set($redisKey, $redisValue);
    }

    //********Get Users For SoftEther Radius API Autentication************ */
    $sql_getUsers_soft = "SELECT `id`, `profile_name`, `auth_password` FROM `users` WHERE `trash` = 'no' AND `blocked` = 'no' AND date_end > UNIX_TIMESTAMP();";
    $results_soft = $db->query($sql_getUsers_soft,[])->results();

    foreach($results_soft as $user) {
        $redisKeySoftEther = "user:soft:" . $user->profile_name;
        $redisValueSoftEther = $user->auth_password;
        $redis->set($redisKeySoftEther, $redisValueSoftEther);
    }


    //*********Get All User Profile without tash and block For Duplicate Session */
    $sql_getUsers = "SELECT `id`, `profile_name`, `onsession` FROM `users` WHERE `trash` = 'no' AND `blocked` = 'no';";
    $results = $db->query($sql_getUsers,[])->results();

    foreach($results as $user) {
        $redisKey = "user-dup:" . $user->id;
        $redisValue = $user->onsession;
        $redis->set($redisKey, $redisValue);
    }


	//*********Get All User Profile For Down Client  New!!!!!! */
    $sql_getUsers = "SELECT `id`, `profile_name`, `auth_password` FROM `users`;";
    $results = $db->query($sql_getUsers,[])->results();

    foreach($results as $user) {
        $redisKey = "down-user:" . $user->profile_name;
        $redisValue = $user->id;
        $redis->set($redisKey, $redisValue);
    }

    //*****Get Swap Account For Down Client New!!!!!!  */
    $sql_getswap = "SELECT swap.* FROM swap JOIN users ON swap.customer_id = users.id ORDER BY id ASC";
    $results_swap = $db->query($sql_getswap,[])->results();

    foreach($results_swap as $user) {
        $redisKey = "down-user:" . $user->profile_name;
        $redisValue = $user->customer_id;
        $redis->set($redisKey, $redisValue);
    }
    


    /***Get All User Profile without Trash***************** */
    $sql_getAllUsers = "SELECT `id`, `profile_name` FROM `users` WHERE `trash` = 'no';";
    $results_getAllUsers = $db->query($sql_getAllUsers,[])->results();
     //*****Get Swap Profile  */
     $sql_getAllswap = "SELECT `id`, `customer_id`, `profile_name` FROM `swap`;";
     $results_Allswap = $db->query($sql_getAllswap,[])->results();

    foreach($results_getAllUsers as $user) {
        $redis->del("user-id:" . $user->id);
        $redis->sAdd("user-id:" . $user->id, $user->profile_name);
        foreach($results_Allswap as $user_swap) {
            if($user->id == $user_swap->customer_id) {
                $redis->sAdd("user-id:" . $user_swap->customer_id, $user_swap->profile_name);
            }
        }
    }

    
    ///***************************END *************************** */
    echo "redis cron successfully run....";
    exit();
     
 } catch(Exception $e) {
     echo 'Error::'. $e->getMessage() .'\n';
     exit();
}

