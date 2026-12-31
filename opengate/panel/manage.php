<?php
require_once('lib/config.inc.php');
$users->justUser();

$id_filter = null;

$term = isset($_GET['q']) && is_string($_GET['q']) ? trim(substr($_GET['q'],0,128)) : '';
if ($term !== '') {
    $dbSearch = new DB;
    $owner = $users->isAgent() ? ' AND user_id = ' . (int)$userData->id : '';
    $pattern = '%' . strtr($term, ['!' => '!!', '%' => '!%', '_' => '!_']) . '%';
    $dbSearch->query("SELECT * FROM users WHERE trash='no'{$owner} AND
       (profile_name LIKE ? ESCAPE '!' OR customer_name LIKE ? ESCAPE '!' OR mobile LIKE ? ESCAPE '!')
       ORDER BY id DESC", [$pattern,$pattern,$pattern]);
    $allCustomer = $dbSearch->results();
    $getCustomerByExpirationTime = [];
    $getCustomerExpired = [];
} else {
$getCustomerByExpirationTime    = $customer->getCustomerByExpirationTime();
$getCustomerExpired             = $customer->getCustomerExpired();

if($getCustomerByExpirationTime) {
    foreach($getCustomerByExpirationTime as $data ) {
        $id_filter[] = $data->id;
        $data->package_end_timestamp = (int)$data->date_end;
        $data->date_start   = jDateTime::date('Y/m/d', $data->date_start);
        $data->date_end     = jDateTime::date('Y/m/d', $data->date_end);
    }
}

if($getCustomerExpired) {
    foreach($getCustomerExpired as $data ) {
        $id_filter[] = $data->id;
        $data->package_end_timestamp = (int)$data->date_end;
        $data->date_start   = jDateTime::date('Y/m/d', $data->date_start);
        $data->date_end     = jDateTime::date('Y/m/d', $data->date_end);
    }
}

if($id_filter) {
    $allCustomer = $customer->getAllCustomer($id_filter);
} else
    $allCustomer = $customer->getAllCustomer();


}
$smarty->assign('searchTerm', $term);
$packageRows = array_merge($getCustomerByExpirationTime ?: [], $getCustomerExpired ?: [], $allCustomer ?: []);
$packageIds = [];
foreach ($packageRows as $row) $packageIds[(int)$row->id] = true;
$packageTotals = [];
if ($packageIds) {
    $idList = implode(',', array_keys($packageIds));
    $packageDb = new DB;
    $packageDb->query("SELECT u.id,
        COALESCE(d.total,0) + COALESCE(v.total,0) AS usage_mb
        FROM users u
        LEFT JOIN (SELECT cust_id,SUM(total) total FROM data_usage
          WHERE cust_id IN ($idList) AND LOWER(type) IN ('main','swap','openvpn','ovpn') GROUP BY cust_id) d ON d.cust_id=u.id
        LEFT JOIN (SELECT user_id,SUM(total_input_bytes+total_output_bytes)/1000000.0 total FROM ovl_vpn_sessions
          WHERE user_id IN ($idList) AND protocol IN ('ocserv','ikev2','l2tp','wireguard') GROUP BY user_id) v ON v.user_id=u.id
        WHERE u.id IN ($idList)");
    if (!$packageDb->error()) foreach ($packageDb->results() as $item) $packageTotals[(int)$item->id] = (float)$item->usage_mb;
}
$packageNow = time();
foreach ($packageRows as $row) {
    $row->package_time_ended = (int)($row->package_end_timestamp ?? $row->date_end) <= $packageNow;
    $row->package_known = array_key_exists((int)$row->id, $packageTotals);
    $row->package_quota_ended = $row->package_known && (int)$row->limit > 0
        && max(0, (int)$packageTotals[(int)$row->id] - (int)$row->base_limit) >= (int)$row->limit * 1000;
}

foreach ($allCustomer as $cust) {
    //remove milisecound from unix time
    //$cust->date_start = substr($cust->date_start,0,-3);
    //$cust->date_end = substr($cust->date_end,0,-3);
    //convert to jalali claneder
    $cust->date_start   = jDateTime::date('Y/m/d', $cust->date_start);
    $cust->date_end     = jDateTime::date('Y/m/d', $cust->date_end);

    //echo strtotime('+10 day', $cust->date_end);
    //strtotime('+120 day', $cust->date_end)
}



$title = "مدیریت مشترکین";
$msg = "مدیریت مشترکین";

$smarty->assign('title', $title);
$smarty->assign('msg', $msg);
$smarty->assign('allCust', $allCustomer);
$smarty->assign('custExpTime', $getCustomerByExpirationTime);
$smarty->assign('custExp', $getCustomerExpired);
$smarty->assign('translate', $GLOBALS['translate']);
$smarty->assign('status_filed', $GLOBALS['status_filed']);
$smarty->assign('clearing_filed', $GLOBALS['clearing_filed']);
$smarty->assign('server_list', $GLOBALS['server_list']);

$smarty->display('manage.tpl');





?>