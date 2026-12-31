<?php
require dirname(dirname(__FILE__), 2) . '/vendor/autoload.php';
use Hekmatinasser\Verta\Verta;
class customer {

    private $_db,
            $_errorHandler,
            $_messageHandler,
            $_lastId,
            $_lastServerUUID,
            $_per_page = 2000,
            $_customerData,
            $_files_name_list,
            $_mainFile,
            $_swapFile,
            $_swap_data,
            $_userOnlineCount,
            $_lastIdData_usage,
            $_serverFiles,
            $_date;


    private $_cmd_revoke = '';


    private $_cmd_add = '';


    private $_the_stop_cmd = '';
    private $_the_restart_cmd = '';


    /* private $_the_stop_cmd = 'cd /etc/openvpn/ccd/
    touch %s
    {
    echo "<file:add>"
    echo "script-security 2"
    echo "client-connect /etc/openvpn/redirect.sh"
    echo "</file>"
    } >> %s
    ';

    private $_the_restart_cmd = 'cd /etc/openvpn/ccd/
    rm %s'; */


    private $_message = [
        'add_customer' => 'مشترک با موفقیت اضافه شد',
        'addSwapOffline' => 'پروفایل پشتیبان آفلاین مشترک با موفقیت ثبت شد',
    ];

    private $_error = [
        'add_customer' => 'در ثبت اطلاعات در دیتابیس مشکلی پیش آمد. با مدیر سیستم تماس بگیرید',
        'addSwapOffline' => 'در ثبت اطلاعات در دیتابیس مشکلی پیش آمد. با مدیر سیستم هماهنگ کنید',
        'RevokeSwapServer' => 'در حذف مشترک در سرور پشتیبان مشکلی بوجود آمد',
        'DeleteSwapFromDB' => 'در حذف اطلاعات از دیتابیس سواپ مشکلی پیش آمد',
        'DeleteFileFromDB' => 'در حذف اطلاعات فایل ها از دیتابیس مشکلی پیش آمد',
        'removeFileFromHost' => 'در پاک کردن فایل های مشترک از حافظه سرور مشکلی پیش آمد',
        'RevokeMainFromServer' => 'در حذف مشترک از سرور اصلی اشکالی پیش آمد',
        'UpdateCustToTrash' => 'در انتقال مشترک به حذف شده ها در دیتابیس مشترکین مشکلی پیش آمد',
        'removeSwapFileFromHost' => 'در حذف فایل های پشتیبان مشترک از هاست مشکلی پیش آمد',
        'addClientToServer' => 'در ساخت سرور مشکلی پیش آمد ',
        'dontMakeDirectory' => 'در ساخت پوشه مشکلی پیش آمد',
        'DontCopyFileFrpmServer' => 'در انتقال فایل مشترک از سرور مشکلی پیش آمد',
        'DontCreateTunnelFile' => 'در ایجاد فایل های تانل مشکلی پیش آمد ',
        'DontCreateTunnelSwapFile'=> 'در ساخت فایل های پشتیبان مشکلی پیش آمد',
        'noCustomerFound' => 'مشترک یافت نشد',
        'noSwapDataFound' => 'اطلاعات فایل پشتیبان یافت نشد',
        'UpdateDataBase' => 'در بروزرسانی اطلاعات در دیتابیس مشکلی پیش آمد',
        'profile_name_exists' => 'پروفایلی با همین نام در این سرور موجود است',
        'profile_name_length_big' => 'نام پروفایل بیشتر از 64 بایت است و قادر به صادر کردن گواهی نیستیم',
        'update_failed' => 'در بروزرسانی اطلاعات در دیتابیس مشکلی پیش آمد',
        'StopSwapServer' => 'در مسدود کردن سرورهای پشتیبان مشکلی پیش آمد، اما سرور اصلی مسدود شده است',
        'UpdateCustToBlocked' => 'در بروزرسانی وضعیت مشترک در دیتابیس مشکلی پیش آمد',
        'StopMainFromServer' => 'در مسدودسازی مشترک در سرور اصلی مشکلی پیش آمد',
        'UpdateSwapDBstop' => 'در بروزرسانی وضعیت مشترک در دیتابیس پشتیبان مشکلی بوجود آمد',
        'ResumeSwapServer' => 'در آزادسازی سرورهای پشتیبان مشکلی پیش آمد، اما سرور اصلی آزاد شد',
        'ResumeMainFromServer' => 'در آزادسازی مشترک در سرور اصلی مشکلی پیش آمد',
        'NoLimitationForCustomer' => 'برای این مشترک محدودیت ترافیک ثبت نشده است.بازنشانی برای مشترکینی است که محدودیت مصرف دارند',

    ];


    
    public function __construct() {
        $this->_db = DB::getInstance();
        $this->_errorHandler = new ErrorHandler;
        $this->_messageHandler = new MessageHandler;
        $this->_date = new jDateTime(true, true, 'Asia/Tehran');
    }        

    public function add_offline_customer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type != 'cn') {
            $this->_errorHandler->addError('این سرور فقط مخصوص احراز هویت با نام کاربری و رمز می باشد!', 'add_offline_customer');
            return false;
        }
        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'add_offline_customer');
            return false;
        }
        $time = time();
        $data['date_create'] = $time;
        $data['user_id'] = $GLOBALS['userData']->id;
        $getlastRecord = $this->_db->getLastRecord('users', 'id');  // Before Insert Customer, Get Last id from db
        $lastID = $getlastRecord;
        $local_path = "files/" . $lastID; 
        $dirname = dirname(__FILE__, 3) .  "/files/" . $lastID ;
        $data['customer_id'] = $lastID;
        
        if($this->makedirectory($dirname)){
            if($this->copyFileFromServer($data, $dirname)) {
                $file_orgin = $dirname . "/" .$data['profile_name'] .".ovpn";
                if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                    unset($data['customer_id']);
                    if($this->_db->insert('users',$data)){
                        $this->_lastId = $this->_db->lastInsertId();
                        if (isset($data['auth_password'])) {
                            try {
                                $redis = new \Predis\Client();
                                $redis->set('user-radius:'.$data['profile_name'], $data['auth_password']);
                                $redis->set('user:soft:'.$data['profile_name'], $data['auth_password']);
                            } catch (Throwable $e) { error_log('[OVL password sync] '.get_class($e)); }
                        }
                        $this->insertProfileToDataUsage($data, $this->_lastId, 'main');
                        AgentAudit::log('create_user', $this->_lastId, $data['profile_name'] ?? null, null, ['server'=>$data['server'] ?? '', 'type'=>$data['type'] ?? '', 'limit_gb'=>(float)($data['limit'] ?? 0), 'base_limit'=>$data['base_limit'] ?? 0]);
                        return true;
                    }
                    $this->_errorHandler->addError($this->_error['add_customer'], 'add_offline_customer');
                    return false;
                }
                $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'add_offline_customer');
                return false;
            }
            $this->_errorHandler->addError($this->_error['DontCopyFileFrpmServer'], 'add_offline_customer');
            return false;
        }
        $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'add_offline_customer');
        return false;
        
    } // End Function




    public function add_radius_customer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type != 'ra') {
            $this->_errorHandler->addError('از این سرور جهت احراز هویت با نام کاربری و رمز عبور نمی توانید استفاده کنید!', 'add_radius_customer');
            return false;
        }
        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'add_radius_customer');
            return false;
        }
        $time = time();
        $data['date_create'] = $time;
        $data['user_id'] = $GLOBALS['userData']->id;
        $data['type'] = 'ra';
        $getlastRecord = $this->_db->getLastRecord('users', 'id');  // Before Insert Customer, Get Last id from db
        $lastID = $getlastRecord;
        $local_path = "files/" . $lastID; 
        $dirname = dirname(__FILE__, 3) .  "/files/" . $lastID ;
        $data['customer_id'] = $lastID;
        
        if($this->makedirectory($dirname)){
            $file_orgin = dirname(__FILE__, 3) .  "/files/" . "radius-org-file/" . 'orginal-radius-' . $data['server'] .".ovpn";
            $dir_copy_org_file = $dirname . "/" . $data['profile_name'] .".ovpn";
            copy($file_orgin, $dir_copy_org_file);
            if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                unset($data['customer_id']);
                if($this->_db->insert('users',$data)){
                    $this->_lastId = $this->_db->lastInsertId();
                    $this->insertProfileToDataUsage($data, $this->_lastId, 'main');
                    AgentAudit::log('create_user', $this->_lastId, $data['profile_name'] ?? null, null, ['server'=>$data['server'] ?? '', 'type'=>'ra', 'limit_gb'=>array_key_exists('limit', $data) ? (float)$data['limit'] : null, 'base_limit'=>$data['base_limit'] ?? 0]);
                    return true;
                }
                $this->_errorHandler->addError($this->_error['add_customer'], 'add_radius_customer');
                return false;
            }
            $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'add_radius_customer');
            return false;
           
        }
        $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'add_radius_customer');
        return false;
    } // End Function *****






    public function getAllCustomer($id_filter = 'no', $page = 1) {
		$params = ['1'];
		$start_point = ($page * $this->_per_page) - $this->_per_page;

        if($id_filter == 'no') {
            $owner = (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) ? ' AND `user_id` = ' . (int)$GLOBALS['userData']->id : '';
            $sql = "SELECT * FROM `users` WHERE `trash` = 'no'{$owner} ORDER BY `id` DESC LIMIT {$start_point}, {$this->_per_page} ";
            $this->_db->query($sql);
            $results = $this->_db->results();
        } else {
            $set = '';
            foreach($id_filter as $id) {
                $set .= "?,";
            }
            $set = substr($set,0,-1);
            $owner = (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) ? ' AND `user_id` = ' . (int)$GLOBALS['userData']->id : '';
            $sql = "SELECT * FROM `users` WHERE `id` NOT IN ({$set}) AND `trash` = 'no'{$owner} ORDER BY `id` DESC LIMIT {$start_point}, {$this->_per_page} ";
            $this->_db->query($sql, $id_filter);
            $results = $this->_db->results();
        }

		//$count = $this->getCountAllCustomer();
		//$this->_paginationNum = pagination($count, $this->_per_page, $page);

		
		return $results;
	} // end


    public function getCustomerByIDs($id_filter, $page = 1) {
		$params = ['1'];
		$start_point = ($page * $this->_per_page) - $this->_per_page;

        $set = '';
        foreach($id_filter as $id) {
            $set .= "?,";
        }
        $set = substr($set,0,-1);
        $owner = (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) ? ' AND `user_id` = ' . (int)$GLOBALS['userData']->id : '';
        $sql = "SELECT * FROM `users` WHERE `id` IN ({$set}) AND `trash` = 'no'{$owner} ORDER BY `id` DESC LIMIT {$start_point}, {$this->_per_page} ";
        $this->_db->query($sql, $id_filter);
        if($this->_db->count()) {
            $results = $this->_db->results();
            return $results;
        }
        
		//$count = $this->getCountAllCustomer();
		//$this->_paginationNum = pagination($count, $this->_per_page, $page);
		return false;
	} // end


    public function getCustomerByExpirationTime() {
        $param = ['1'];
        $owner = (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) ? ' AND `user_id` = ' . (int)$GLOBALS['userData']->id : '';
        $sql = "SELECT * FROM `users` WHERE UNIX_TIMESTAMP(CURRENT_TIMESTAMP + INTERVAL 2 DAY) >= `date_end` AND `date_end` >= UNIX_TIMESTAMP(CURRENT_TIMESTAMP) AND `trash` = 'no'{$owner}";

        $this->_db->query($sql);
        if($this->_db->count()) {
            $results = $this->_db->results();
            return $results;
        }
        return false;
        
    } // end


    public function getCustomerExpired() {
        $param = ['1'];
        $owner = (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) ? ' AND `user_id` = ' . (int)$GLOBALS['userData']->id : '';
        $sql = "SELECT * FROM `users` WHERE UNIX_TIMESTAMP(CURRENT_TIMESTAMP) > `date_end`  AND `trash` = 'no'{$owner}";

        $this->_db->query($sql);
        if($this->_db->count()) {
            $results = $this->_db->results();
            return $results;
        }
        return false;
        
    } // end


    //Get Count CLient Expire
    public function getCustomerDataForChartByDateEnd() {
        $sql['total_cust']          = "SELECT COUNT(*) as `total_users` FROM `users` WHERE `trash` = 'no'";
        $sql['exp_cust']            = "SELECT COUNT(*) as `total_users` FROM `users` WHERE UNIX_TIMESTAMP(CURRENT_TIMESTAMP) > `date_end`  AND `trash` = 'no'";
        $sql['with_two_days_left']  = "SELECT COUNT(*) as `total_users` FROM `users` WHERE date_end > UNIX_TIMESTAMP(NOW()) AND date_end <= UNIX_TIMESTAMP(DATE_ADD(NOW(), INTERVAL 2 DAY))  AND `trash` = 'no'";
        $sql['clean_users']         = "SELECT COUNT(*) AS `total_users` FROM `users` WHERE date_end > UNIX_TIMESTAMP(NOW()) AND date_end > UNIX_TIMESTAMP(DATE_ADD(NOW(), INTERVAL 2 DAY)) AND `trash` = 'no'";
        $sql['debtor_users']        = "SELECT COUNT(*) as `total_users` FROM `users` WHERE `clearing` = 'debtor'";
        $sql['start_users']         = "SELECT COUNT(*) as `total_users` FROM `users` WHERE `status` = 'start' AND `trash` = 'no'";
        foreach($sql as $key => $value) {
            $this->_db->query($value);
            if($this->_db->count()) 
                $results[] = [$key => $this->_db->first()->total_users];
             else 
                $results[] = [$key => 0];
            
        } 
        return $results;
    } // end



    public function getTrashCustomer() {
        if (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) {
            $this->_db->query("SELECT * FROM users WHERE trash = 'yes' AND user_id = ? ORDER BY id DESC", [(int)$GLOBALS['userData']->id]);
        } else {
            $where = ['trash','=','yes']; $this->_db->get('users',$where);
        }
        if($this->_db->count()) {
            $this->_customerData = $this->_db->results();
            return true;
        }
        return false;
    } //end




    public function update_status($id, $status, $month, $clearing) {
        $time = time();
        if($this->checkCustomerID($id)) {
            $customerData = $this->getCustomerData();
            if($status == 'extension' && $month != '') {
                $date_end = $customerData->date_end;
                if($customerData->type == "ra") {
                    $date_end = time();
                }
                $startDateVerta = Verta::createTimestamp($date_end);
                $newDateVerta = $startDateVerta->addMonths($month);
                $newDateUnix = $newDateVerta->timestamp;
                $sql = "UPDATE `users` 
                SET `date_end` = {$newDateUnix}, `status` = \"{$status}\" , `clearing` = \"{$clearing}\" , `date_edit` = {$time}
                WHERE `id` = {$id};";
    
                //strtotime('+120 day', $cust->date_end)
                $this->_db->query($sql);
                if($this->_db->isDone()) {
                    AgentAudit::log('change_status', $id, $customerData->profile_name ?? null, $customerData->price ?? null, ['status'=>['before'=>$customerData->status ?? null,'after'=>$status], 'date_end'=>['before'=>$customerData->date_end ?? null,'after'=>$newDateUnix], 'clearing'=>['before'=>$customerData->clearing ?? null,'after'=>$clearing], 'months'=>(int)$month, 'days_delta'=>($newDateUnix-(int)($customerData->date_end ?? $newDateUnix))/86400]);
                    return true;
                }
                return false;
            } elseif($status == 'start') {
                $sql = "UPDATE `users` SET `status` = \"{$status}\" , `clearing` = \"{$clearing}\", `date_edit` = {$time}  WHERE `id` = {$id}";
                $this->_db->query($sql);
                if($this->_db->isDone()) {
                    return true;
                }
            } elseif($status == 'unknown') {
                $sql = "UPDATE `users` SET `status` = \"{$status}\" , `clearing` = \"{$clearing}\", `date_edit` = {$time}   WHERE `id` = {$id}";
                $this->_db->query($sql);
                if($this->_db->isDone()) {
                    return true;
                }
            } elseif($status == 'extension' && $month == '') {
                $sql = "UPDATE `users` SET `clearing` = \"{$clearing}\", `date_edit` = {$time}   WHERE `id` = {$id}";
                $this->_db->query($sql);
                if($this->_db->isDone()) {
                    return true;
                }
            }else {
                $this->_errorHandler->addError("درخواست معتبر نیست!", 'update_status');
                return false;
            }
        }
        $this->_errorHandler->addError($this->_error['noCustomerFound'], 'update_status');
        return false;
        
    } // END


    public function checkCustomerID($id, $trash = 'no') {
        $sql = "SELECT * FROM `users` WHERE `trash` = ? AND `id` = ?";
        $params = [$trash, $id];
        if (!empty($GLOBALS['users']) && $GLOBALS['users']->isAgent()) { $sql .= ' AND user_id = ?'; $params[] = (int)$GLOBALS['userData']->id; }
        $sql .= ' ORDER BY id DESC LIMIT 1';
        $this->_db->query($sql, $params);
        if($this->_db->count()) {
            $this->_customerData = $this->_db->first();
            return true;
        }
        return false;
    }


    public function edit_customer($data, $id, $auditEnabledOverride = true) {
        $data['date_edit'] = time();
        $auditEnabled = $auditEnabledOverride && !empty($GLOBALS['users']) && ($GLOBALS['users']->isAgent() || $GLOBALS['users']->isMainAdmin()) && !empty($GLOBALS['userData']);
        $before = null;
        if ($auditEnabled) {
            $row = $this->_db->query("SELECT * FROM users WHERE id = ?", [(int)$id])->first();
            if ($row) $before = (array)$row;
        }
        if($this->_db->update('users', $id, $data)) {
            if (array_key_exists('auth_password', $data)) {
                try {
                    $u = $this->_db->query("SELECT profile_name,auth_password FROM users WHERE id=? AND blocked='no' AND trash='no' AND date_end>UNIX_TIMESTAMP()", [(int)$id])->first();
                    if ($u) {
                        $redis = new \Predis\Client();
                        $redis->set('user-radius:'.$u->profile_name, $u->auth_password);
                        $redis->set('user:soft:'.$u->profile_name, $u->auth_password);
                    }
                } catch (Throwable $e) { error_log('[OVL password sync] '.get_class($e)); }
            }

            if ($auditEnabled && $before) {
                $changes = AgentAudit::changedFields($before, $data);
                if (!empty($changes)) {
                    $action = isset($changes['limit']) ? 'change_limit' : (isset($changes['base_limit']) ? 'reset_traffic' : 'change_user');
                    $details = ['changes'=>$changes];
                    if ($action === 'reset_traffic') {
                        $oldBase = (float)($before['base_limit'] ?? 0);
                        $newBase = (float)($data['base_limit'] ?? $oldBase);
                        $quota = (float)($before['limit'] ?? 0);
                        $details['reset'] = [
                            'quota_gb'=>$quota,
                            'usage_before_reset_gb'=>max(0, $newBase - $oldBase) / 1000,
                            'available_after_reset_gb'=>$quota > 0 ? $quota : null,
                            'unlimited'=>$quota <= 0
                        ];
                    }
                    AgentAudit::log($action, $id, $before['profile_name'] ?? null, null, $details);
                }
            }
            return true;
        }
        return false;
    }


    public function delete_customer($id) {
        $where = ['id', '=', $id];
        $this->_db->delete('users', $where);
        if($this->_db->isDone()) {
            return true;
        }
        return false;
    }


    public function DeleteFromDBByField($field, $value, $table) {
        $where = [$field, '=', $value];
        $this->_db->delete($table, $where);
        if($this->_db->isDone()) {
            return true;
        }
        return false;
    }


    public function removeAgentID($agent_id, $reagent_id) {
        $where = ['id', '=', $agent_id];
        $this->_db->get('users', $where);
        $agent_data = $this->_db->first();
        $agent_field = explode(',', $agent_data->agent);
        $key = array_search($reagent_id, $agent_field);
        if($agent_field[$key] == $reagent_id) {
            unset($agent_field[$key]);
            if(count($agent_field) > 1){
                $agent_field_text = implode(',', $agent_field); 
            } else {
                $agent_field_text = (count($agent_field) == 1) ?  implode(',', $agent_field) : "";
            }
            $data_update = [
                'agent' => $agent_field_text,
                'date_edit' => time(),
            ];
            $this->edit_customer($data_update, $agent_id);
        }
        return false;     
    }

    //********************************************************************* */
    //********************************************************** */
    //********************************************** */
    //******ّFOR Online create OVPN */
    public function getServerList() {
        $where = ['1','=','1'];
        $this->_db->get('server',$where);
        return $this->_db->results();
    }


    public function getNotInServerList($server) {
        $set = '';
        foreach($server as $srv) {
            $set .= "?,";
        }
        $set = substr($set,0,-1);
        $sql = "SELECT * FROM `server` WHERE `name` NOT IN ({$set});";
        return $this->_db->query($sql,$server)->results();
    }


    public function insertOfflineSwapProfile($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type != 'cn') {
            $this->_errorHandler->addError('این سرور فقط مخصوص احراز هویت با نام کاربری و رمز می باشد!', 'insertOfflineSwapProfile');
            return false;
        }
        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'insertOfflineSwapProfile');
            return false;
        }
        $data['date_create']    = time();
        $data['user_id']        = $GLOBALS['userData']->id;
        $data['type']           = "off";
        
        $local_path = "files/" . $data['customer_id'] . "/" . "swap-" . $data['date_create']; // for insert to file DB - path field
        $dirname = dirname(__FILE__, 3) .  "/files/" . $data['customer_id'] . "/" . "swap-" . $data['date_create'];
        if($this->makedirectory($dirname)){
            if($this->copyFileFromServer($data, $dirname)) {
                $file_orgin = $dirname . "/" .$data['profile_name'] .".ovpn";
                if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                    $data_db_swap['profile_name']   = $data['profile_name'];
                    $data_db_swap['server']         = $data['server'];
                    $data_db_swap['customer_id']    = $data['customer_id'];
                    $data_db_swap['date_create']    = $data['date_create'];
                    $data_db_swap['user_id']        = $GLOBALS['userData']->id;

                    if($this->_db->insert('swap',$data_db_swap)){
                        $this->_lastId = $this->_db->lastInsertId();
                        $this->insertProfileToDataUsage($data, $data_db_swap['customer_id'], 'swap');
                        AgentAudit::log('create_swap', $data_db_swap['customer_id'], $data_db_swap['profile_name'], null, ['server'=>$data_db_swap['server']]);
                        return true;
                    }
                    $this->_errorHandler->addError($this->_error['addSwapOffline'], 'insertOfflineSwapProfile');
                    return false;
                }
                $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'insertOfflineSwapProfile');
                return false;
            }
            $this->_errorHandler->addError($this->_error['DontCopyFileFrpmServer'], 'insertOfflineSwapProfile');
            return false;
        }
        $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'insertOfflineSwapProfile');
        return false;

    }  //***********End OF  oFFLINE SWAP **************************** */



    public function revokeMainClientFromServer($cust_id) {
        if($this->checkCustomerID($cust_id)) {
            $customer_data = $this->_customerData;
            $data['server']         =  $customer_data->server;
            $data['profile_name']   =  $customer_data->profile_name;
            if(($customer_data->type == 'cn' && $this->sshForRevokeClientFromServer($data)) || $customer_data->type == 'ra') {
                if($this->HasSwapFile($cust_id)) {
                    $customer_swap_data = $this->getSwapData();
                    foreach($customer_swap_data as $value) {
                        $data_swap['server']            = $value->server;
                        $data_swap['profile_name']      =  $value->profile_name;
                        if(!$this->sshForRevokeClientFromServer($data_swap)) {
                            $this->_errorHandler->addError($this->_error['RevokeSwapServer'] . $data_swap['server'], 'revoke_customer');
                            return false;
                        }
                    }
                    if(!$this->DeleteFromDBByField('customer_id',$cust_id, 'swap')) {
                        $this->_errorHandler->addError($this->_error['DeleteSwapFromDB'], 'revoke_customer');
                        return false;
                    }
                }
                if($this->DeleteFromDBByField('cust_id',$cust_id, 'file')) {
                    $dir = dirname(__FILE__, 3) . '/files' . DIRECTORY_SEPARATOR . $cust_id;
                    $this->removeFileFromHost($dir);
                } else {    
                    $this->_errorHandler->addError($this->_error['DeleteFileFromDB'], 'revoke_customer');
                    return false;
                }
                $cust_trash['trash'] = "yes";
                $cust_trash['limit'] = 0;
                $cust_trash['base_limit'] = 0;
                if($this->edit_customer($cust_trash, $cust_id)) {
                    $this->removeProfileFromDataUsage($data['profile_name'], $cust_id);
                    return true;
                }
                $this->_errorHandler->addError($this->_error['UpdateCustToTrash'], 'revoke_customer');
                return false; 
            }
            $this->_errorHandler->addError($this->_error['RevokeMainFromServer'], 'revoke_customer');
            return false;    
        }
        $this->_errorHandler->addError('مشترک یافت نشد', 'revoke_customer');
        return false;
    }



    public function revokeSwapClientFromServer($cust_id) {
        if($this->checkCustomerID($cust_id)) {
            $customer_data = $this->_customerData;
            if($this->HasSwapFile($cust_id)) {
                $customer_swap_data = $this->getSwapData();
                foreach($customer_swap_data as $value) {
                    $data_swap['server']            = $value->server;
                    $data_swap['profile_name']      =  $value->profile_name;

                    if($value->type == 'on') {
                        if(!$this->sshForRevokeClientFromServer($data_swap)) {
                            $this->_errorHandler->addError($this->_error['RevokeSwapServer'] . $data_swap['server'], 'revokeSwapClientFromServer');
                            return false;
                        }
                    }
                    
                    if($this->DeleteFromDBByField('profile_name',$value->profile_name, 'file')) {
                        $dir = dirname(__FILE__, 3) . '/files/' . $cust_id . '/' . 'swap-' . $value->date_create;
                        $this->removeFileFromHost($dir);
                    } else {    
                        $this->_errorHandler->addError($this->_error['DeleteFileFromDB'], 'revokeSwapClientFromServer');
                        return false;
                    }
                    $this->removeProfileFromDataUsage($data_swap['profile_name']);
                }
                if(!$this->DeleteFromDBByField('customer_id',$cust_id, 'swap')) {
                    $this->_errorHandler->addError($this->_error['DeleteSwapFromDB'], 'revokeSwapClientFromServer');
                    return false;
                }
                return true;
            }
            $this->_errorHandler->addError('مشترک هیچ فایل پشتیبانی ندارد', 'revokeSwapClientFromServer');
            return false;
        }
        $this->_errorHandler->addError('مشترک یافت نشد', 'revokeSwapClientFromServer');
        return false;
    }




    public function RemoveSwapByID($cust_id, $swap_id) {

        if($this->HasSwapFile($cust_id, $swap_id)) {
            $customer_swap_data = $this->getSwapData();
            foreach($customer_swap_data as $value) {
                $data_swap['server']            = $value->server;
                $data_swap['profile_name']      =  $value->profile_name;
                
                if($value->type == 'on') {
                    if(!$this->sshForRevokeClientFromServer($data_swap)) {
                        $this->_errorHandler->addError($this->_error['RevokeSwapServer'] . $data_swap['server'], 'RemoveSwapByID');
                        return false;
                    }
                }
                
                if($this->DeleteFromDBByField('profile_name',$value->profile_name, 'file')) {
                    $dir = dirname(__FILE__, 3) . '/files/' . $cust_id . '/' . 'swap-' . $value->date_create;
                    $this->removeFileFromHost($dir);
                } else {    
                    $this->_errorHandler->addError($this->_error['DeleteFileFromDB'], 'RemoveSwapByID');
                    return false;
                }
                $this->removeProfileFromDataUsage($data_swap['profile_name']);
            }
            if(!$this->DeleteFromDBByField('id',$swap_id, 'swap')) {
                $this->_errorHandler->addError($this->_error['DeleteSwapFromDB'], 'RemoveSwapByID');
                return false;
            }
            return true;
        }
        $this->_errorHandler->addError('مشترک هیچ فایل پشتیبانی ندارد', 'RemoveSwapByID');
        return false;

    }



    public function stopCustomer($cust_id) {
        if($this->checkCustomerID($cust_id)) {
            $customer_data = $this->_customerData;
            if($customer_data->blocked == 'yes') {
                $this->_errorHandler->addError('مشترک قبلا مسدود شده است', 'stopCustomer');
                return false;
            }
            $data['server']         =  $customer_data->server;
            $data['profile_name']   =  $customer_data->profile_name;
            if(($customer_data->type == 'cn' && $this->sshForStopClientFromServer($data)) || $customer_data->type == 'ra') {
                if($this->HasSwapFile($cust_id)) {
                    $customer_swap_data = $this->getSwapData();
                    foreach($customer_swap_data as $value) {
                        $data_swap['server']            = $value->server;
                        $data_swap['profile_name']      =  $value->profile_name;
                        if(!$this->sshForStopClientFromServer($data_swap)) {
                            $this->_errorHandler->addError($this->_error['StopSwapServer'] . $data_swap['server'], 'stopCustomer');
                            return false;
                        }
                    }
                    if(!$this->EditSwapTableForStop($cust_id, 'yes')) {
                        $this->_errorHandler->addError($this->_error['UpdateSwapDBstop'], 'stopCustomer');
                        return false;
                    }
                }
                
                $cust_block['blocked'] = "yes";
                if($this->edit_customer($cust_block, $cust_id)) {
                    return true;
                }
                $this->_errorHandler->addError($this->_error['UpdateCustToBlocked'], 'stopCustomer');
                return false; 
            }
            $this->_errorHandler->addError($this->_error['StopMainFromServer'], 'stopCustomer');
            return false;    
        }
        $this->_errorHandler->addError('مشترک یافت نشد', 'stopCustomer');
        return false;
    }



    public function ResumeCustomer($cust_id) {
        if($this->checkCustomerID($cust_id)) {
            $customer_data = $this->_customerData;
            if($customer_data->blocked == 'no') {
                $this->_errorHandler->addError('مشترک قبلا آزاد شده است', 'ResumeCustomer');
                return false;
            }
            $data['server']         =  $customer_data->server;
            $data['profile_name']   =  $customer_data->profile_name;
            if(($customer_data->type == 'cn' && $this->sshForResumeClientFromServer($data)) || $customer_data->type == 'ra') {
                if($this->HasSwapFile($cust_id)) {
                    $customer_swap_data = $this->getSwapData();
                    foreach($customer_swap_data as $value) {
                        $data_swap['server']            = $value->server;
                        $data_swap['profile_name']      =  $value->profile_name;
                        if(!$this->sshForResumeClientFromServer($data_swap)) {
                            $this->_errorHandler->addError($this->_error['ResumeSwapServer'] . $data_swap['server'], 'ResumeCustomer');
                            return false;
                        }
                    }
                    if(!$this->EditSwapTableForStop($cust_id, 'no')) {
                        $this->_errorHandler->addError($this->_error['UpdateSwapDBstop'], 'ResumeCustomer');
                        return false;
                    }
                }
                
                $cust_block['blocked'] = "no";
                if($this->edit_customer($cust_block, $cust_id)) {
                    return true;
                }
                $this->_errorHandler->addError($this->_error['UpdateCustToBlocked'], 'ResumeCustomer');
                return false; 
            }
            $this->_errorHandler->addError($this->_error['ResumeMainFromServer'], 'ResumeCustomer');
            return false;    
        }
        $this->_errorHandler->addError('مشترک یافت نشد', 'ResumeCustomer');
        return false;
    }




    private function sshForRevokeClientFromServer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $host       = $server_define->domain;
        $user       = $server_define->user;
        $password   = $server_define->pass;
        $port       = $server_define->port;

        $connection = ssh2_connect($host, $port);
        if(!ssh2_auth_password($connection, $user, $password)) {
            return false;
        }

        $cmd = sprintf($this->_cmd_revoke, $data['profile_name']);
        //die($cmd);
        $stream = ssh2_exec($connection, $cmd);
        $errorStream = ssh2_fetch_stream($stream, SSH2_STREAM_STDERR);

        // Enable blocking for both streams
        stream_set_blocking($errorStream, true);
        stream_set_blocking($stream, true);

        // Whichever of the two below commands is listed first will receive its appropriate output.  The second command receives nothing
        $output = "Output: " . stream_get_contents($stream);
        $output .= "Error: " . stream_get_contents($errorStream);
        // Close the streams        
        fclose($errorStream);
        fclose($stream);

        $server_msg_pattern_success = "Data Base Updated";
        if(str_contains($output, $server_msg_pattern_success)){
            return true;
        }
        return false;
    }



    private function sshForStopClientFromServer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $host       = $server_define->domain;
        $user       = $server_define->user;
        $password   = $server_define->pass;
        $port       = $server_define->port;

        $connection = ssh2_connect($host, $port);
        if(!ssh2_auth_password($connection, $user, $password)) {
            return false;
        }

        $cmd = sprintf($this->_the_stop_cmd, $data['profile_name'],$data['profile_name']);
        $stream = ssh2_exec($connection, $cmd);
        $errorStream = ssh2_fetch_stream($stream, SSH2_STREAM_STDERR);

        // Enable blocking for both streams
        stream_set_blocking($errorStream, true);
        stream_set_blocking($stream, true);

        // Whichever of the two below commands is listed first will receive its appropriate output.  The second command receives nothing
        $output = "Output: " . stream_get_contents($stream);
        $output .= "Error: " . stream_get_contents($errorStream);
        // Close the streams        
        fclose($errorStream);
        fclose($stream);

        return true;
    }



    private function sshForResumeClientFromServer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $host       = $server_define->domain;
        $user       = $server_define->user;
        $password   = $server_define->pass;
        $port       = $server_define->port;

        $connection = ssh2_connect($host, $port);
        if(!ssh2_auth_password($connection, $user, $password)) {
            return false;
        }

        $cmd = sprintf($this->_the_restart_cmd, $data['profile_name']);
        //die($cmd);
        $stream = ssh2_exec($connection, $cmd);
        $errorStream = ssh2_fetch_stream($stream, SSH2_STREAM_STDERR);

        // Enable blocking for both streams
        stream_set_blocking($errorStream, true);
        stream_set_blocking($stream, true);

        // Whichever of the two below commands is listed first will receive its appropriate output.  The second command receives nothing
        $output = "Output: " . stream_get_contents($stream);
        $output .= "Error: " . stream_get_contents($errorStream);
        // Close the streams        
        fclose($errorStream);
        fclose($stream);

        return true;
    }



    private function sshForAddClient($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $host = $server_define->domain;
        $user = $server_define->user;
        $password = $server_define->pass;
        $port = $server_define->port;

        $cmd = sprintf($this->_cmd_add, $data['profile_name']);

        $connection = @ssh2_connect($host, $port);
        if(!$connection || !@ssh2_auth_password($connection, $user, $password)) {
            return false;
        }

        $stream = @ssh2_exec($connection, $cmd);
        if (!$stream) return false;
        $errorStream = ssh2_fetch_stream($stream, SSH2_STREAM_STDERR);

        // Enable blocking for both streams
        stream_set_blocking($errorStream, true);
        stream_set_blocking($stream, true);

        // Whichever of the two below commands is listed first will receive its appropriate output.  The second command receives nothing
        $output = "Output: " . stream_get_contents($stream);
        $output .= "Error: " . stream_get_contents($errorStream);
        // Close the streams        
        fclose($errorStream);
        fclose($stream);

        $server_msg_pattern_success = "Data Base Updated";
        if(str_contains($output, $server_msg_pattern_success)){
            return true;
        }
        return false;

    }




    public function add_online_customer($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type != 'cn') {
            $this->_errorHandler->addError('این سرور فقط مخصوص احراز هویت با نام کاربری و رمز می باشد!', 'add_online_customer');
            return false;
        }
        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'add_online_customer');
            return false;
        }

       if($this->sshForAddClient($data)) {
            $time = time();
            $data['date_create'] = $time;
            $data['user_id'] = $GLOBALS['userData']->id;
            $getlastRecord = $this->_db->getLastRecord('users', 'id');  // Before Insert Customer, Get Last id from db
            $lastID = $getlastRecord;
            $local_path = "files/" . $lastID; 
            $dirname = dirname(__FILE__, 3) .  "/files/" . $lastID ;
            $data['customer_id'] = $lastID;

            if($this->makedirectory($dirname)){
                if($this->copyFileFromServer($data, $dirname)) {
                    $file_orgin = $dirname . "/" .$data['profile_name'] .".ovpn";
                    if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                        unset($data['customer_id']);
                        if($this->_db->insert('users',$data)){
                            $this->_lastId = $this->_db->lastInsertId();
                            $this->insertProfileToDataUsage($data, $this->_lastId, 'main');
                            AgentAudit::log('create_user', $this->_lastId, $data['profile_name'] ?? null, null, ['server'=>$data['server'] ?? '', 'type'=>$data['type'] ?? '', 'limit_gb'=>(float)($data['limit'] ?? 0), 'base_limit'=>$data['base_limit'] ?? 0]);
                            return true;
                        }
                        $this->_errorHandler->addError($this->_error['add_customer'], 'add_online_customer');
                        return false;
                    }
                    $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'add_online_customer');
                    return false;
                }
                $this->_errorHandler->addError($this->_error['DontCopyFileFrpmServer'], 'add_online_customer');
                return false;
            }
            $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'add_online_customer');
            return false;
       }
       $this->_errorHandler->addError($this->_error['addClientToServer'] . $data['server'], 'add_online_customer');
       return false;
    }





    public function RecoveryOnlineCustomer($data, $id) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type == 'ra')
            return $this->RecoveryOnlineCustomerRadius($data, $id);

        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'RecoveryOnlineCustomer');
            return false;
        }    
        

        if($this->sshForAddClient($data)) {
            $data['user_id'] = $GLOBALS['userData']->id;
            $local_path = "files/" . $id; 
            $dirname = dirname(__FILE__, 3) .  "/files/" . $id ;
            if($this->makedirectory($dirname)) {
                $data['customer_id'] = $id;
                if($this->copyFileFromServer($data, $dirname)) {
                    $file_orgin = $dirname . "/" .$data['profile_name'] .".ovpn";
                    if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                        unset($data['customer_id']);
                        $data['type'] = 'cn';
                        if($this->edit_customer($data, $id)){
                            $this->insertProfileToDataUsage($data, $id, 'main');
                            return true;
                        }
                        $this->_errorHandler->addError($this->_error['update_failed'], 'RecoveryOnlineCustomer');
                        return false;
                    }
                    $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'RecoveryOnlineCustomer');
                    return false;
                }
                $this->_errorHandler->addError($this->_error['DontCopyFileFrpmServer'], 'RecoveryOnlineCustomer');
                return false;
            }
            $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'RecoveryOnlineCustomer');
            return false;
       }
       $this->_errorHandler->addError($this->_error['addClientToServer'] . $data['server'], 'RecoveryOnlineCustomer');
       return false;
    }



    public function RecoveryOnlineCustomerRadius($data, $id) {
        if(strlen($data['profile_name']) > 64) {
            $this->_errorHandler->addError($this->_error['profile_name_length_big'] , 'RecoveryOnlineCustomer');
            return false; 
        }

        $data['user_id'] = $GLOBALS['userData']->id;
        $data['type'] = 'ra';
        $local_path = "files/" . $id; 
        $dirname = dirname(__FILE__, 3) .  "/files/" . $id ;
        $data['customer_id'] = $id;

        if($this->makedirectory($dirname)) {
            $file_orgin = dirname(__FILE__, 3) .  "/files/" . "radius-org-file/" . 'orginal-radius-' . $data['server'] .".ovpn";
            $dir_copy_org_file = $dirname . "/" . $data['profile_name'] .".ovpn";
            copy($file_orgin, $dir_copy_org_file);

            if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                unset($data['customer_id']);
                if($this->edit_customer($data, $id)){
                    $this->insertProfileToDataUsage($data, $id, 'main');
                    return true;
                }
                $this->_errorHandler->addError($this->_error['update_failed'], 'RecoveryOnlineCustomer');
                return false;
            }
            $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'RecoveryOnlineCustomer');
            return false;
        }
        $this->_errorHandler->addError($this->_error['dontMakeDirectory'], 'RecoveryOnlineCustomer');
        return false; 
        
    }




    public function insertOnlineSwapProfile($data) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        if($server_define->type != 'cn') {
            $this->_errorHandler->addError('این سرور فقط مخصوص احراز هویت با نام کاربری و رمز می باشد!', 'insertOnlineSwapProfile');
            return false;
        }

        if(!$this->checkProfileUniqInDBandLength($data['server'], $data['profile_name'])) {
            $this->_errorHandler->addError('نام پروفایل تکراری یا بیشتر از 64 کاراکتر می باشد', 'insertOnlineSwapProfile');
            return false;
        }
        if(!$this->sshForAddClient($data)) {
            $this->_errorHandler->addError($this->_error['addClientToServer'] . $data['server'] . ' || ' . $data['profile_name'], 'insertOnlineSwapProfile');
            return false;
        }
       
        $local_path = "files/" . $data['customer_id'] . "/" . "swap-" . $data['date_create']; // for insert to file DB - path field
        $dirname = dirname(__FILE__, 3) .  "/files/" . $data['customer_id'] . "/" . "swap-" . $data['date_create'];
        if($this->makedirectory($dirname)){
            if($this->copyFileFromServer($data, $dirname)) {
                $file_orgin = $dirname . "/" .$data['profile_name'] .".ovpn";
                if($this->createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path)) {
                    $data_db_swap['profile_name']   = $data['profile_name'];
                    $data_db_swap['server']         = $data['server'];
                    $data_db_swap['customer_id']    = $data['customer_id'];
                    $data_db_swap['date_create']    = $data['date_create'];
                    $data_db_swap['user_id']        = $GLOBALS['userData']->id;

                    if($this->_db->insert('swap',$data_db_swap)){
                        $this->_lastId = $this->_db->lastInsertId();
                        $this->insertProfileToDataUsage($data, $data_db_swap['customer_id'], 'swap');
                        AgentAudit::log('create_swap', $data_db_swap['customer_id'], $data_db_swap['profile_name'], null, ['server'=>$data_db_swap['server']]);
                        return true;
                    }
                    
                }
                $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'insertOnlineSwapProfile');
                return false;
            }
            $this->_errorHandler->addError($this->_error['DontCopyFileFrpmServer'], 'insertOnlineSwapProfile');
            return false;
        }
        
        return false;

    }



    //**********Change Swap Profile To Main */
    public function changeSwapToMain($cust_id, $swap_id) {

        if($this->checkCustomerID($cust_id)) {
            $cust_data = $this->getCustomerData();
            // get Swap Data
            $this->_db->get('swap', ['id', '=', $swap_id]);
            if($this->_db->count()) {
                $swap_data = $this->_db->first();
                //Remove Main From Server
                $data_remove_main['server']         = $cust_data->server;
                $data_remove_main['profile_name']   = $cust_data->profile_name;
                if($this->sshForRevokeClientFromServer($data_remove_main)) {

                    $dir = dirname(__FILE__,3) .'/files/' . $cust_data->id;
                    $this->removejustFile($dir);

                    if($this->DeleteFromDBByField('profile_name', $cust_data->profile_name,'file') && $this->DeleteFromDBByField('profile_name', $swap_data->profile_name,'file')) {
                        $this->removeProfileFromDataUsage($cust_data->profile_name);
                        $file_orgin = dirname(__FILE__, 3) .  "/files/" . $cust_id . "/" . "swap-" . $swap_data->date_create . '/' .$swap_data->profile_name . '.ovpn';
                        $new_path = dirname(__FILE__, 3) .  "/files/" . $cust_id . "/" . $swap_data->profile_name . '.ovpn';
                        $local_path = "files/" . $cust_id; 
                        $dirname = dirname(__FILE__, 3) .  "/files/" . $cust_id;
                        $data_for_create_file['server'] = $swap_data->server;
                        $data_for_create_file['profile_name'] = $swap_data->profile_name;
                        $data_for_create_file['customer_id'] = $cust_id;
                        $data_for_create_file['date_create'] = $swap_data->date_create;
                        if(!copy($file_orgin, $new_path)) {
                            $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $new_pach , 'changeSwapToMain');
                            return false;
                        }
                        if($this->createOvpnWhiteTunFile($data_for_create_file, $file_orgin, $dirname, $local_path)) {
                            $data_update['server'] = $swap_data->server;
                            $data_update['profile_name'] = $swap_data->profile_name;
                            $data_update['date_create'] = $swap_data->date_create;
                            if($this->edit_customer($data_update,$cust_id) && $this->DeleteFromDBByField('profile_name', $swap_data->profile_name, 'swap')) {
                                $this->updateDataUsage('profile_name', $cust_data->profile_name, $swap_data->profile_name);
                                $this->removeFileFromHost(dirname(__FILE__, 3) .  "/files/" . $cust_id . "/" . "swap-" . $swap_data->date_create);
                                return true;
                            }
                            $this->_errorHandler->addError($this->_error['UpdateDataBase'], 'changeSwapToMain');
                            return false;
                        }
                        $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'changeSwapToMain');
                        return false;
                    }
                    $this->_errorHandler->addError($this->_error['DeleteFileFromDB'], 'changeSwapToMain');
                    return false;
                }
                $this->_errorHandler->addError($this->_error['RevokeMainFromServer'], 'changeSwapToMain');
                return false;
            }
            $this->_errorHandler->addError($this->_error['noSwapDataFound'], 'changeSwapToMain');
            return false;
        }
        $this->_errorHandler->addError($this->_error['noCustomerFound'], 'changeSwapToMain');
        return false;
    }




    public function copyFileFromServer($data, $dirname) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $host = $server_define->domain;
        $user = $server_define->user;
        $password = $server_define->pass;
        $port = $server_define->port;

        $connection = ssh2_connect($host, $port);
        ssh2_auth_password($connection, $user, $password);
        if(@ssh2_scp_recv($connection, "/root/". $data['profile_name'] .".ovpn", $dirname . "/" .$data['profile_name'] .".ovpn")) {
            return true;
        }
        return false;
    }


    public function createOvpnWhiteTunFile($data, $file_orgin, $dirname, $local_path) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$data['server']]];
        $tunnel_list = $this->getTunnelList($data['server']);
        //$oldMessage = "remote " . $server_define->ip . " " . $server_define->ovpn_port;

        foreach($tunnel_list as $tunnel) {
            $file_name =  $data['server'] . '-' . $data['profile_name'] . "-" . $tunnel->name . "-" . $tunnel->typetun .".ovpn";
            $dir_whit_name = $dirname . "/" . $file_name;
            if(!copy($file_orgin, $dir_whit_name)) {
                $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $dir_whit_name , 'createOvpnWhiteTunFile');
                return false;
            }
            // change domain Old Version By word 
            /*$str=file_get_contents($dir_whit_name);
            $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
            $str=str_replace($oldMessage, $deletedFormat,$str);
            file_put_contents($dir_whit_name, $str);*/

            // change domain with Line Number
            $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
            $arr = file($dir_whit_name);
            $arr[2] = $deletedFormat . PHP_EOL;
            if(!file_put_contents($dir_whit_name, $arr)) {
                $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'createOvpnWhiteTunFile');
                return false;
            }
        
            $files_name_list[] = $local_path . "/" . $file_name;
            $values[] = "('{$file_name}', '{$local_path}', '{$data['server']}', '{$tunnel->id}', '{$data['profile_name']}', '{$data['customer_id']}', '{$data['date_create']}', '{$GLOBALS['userData']->id}')";
        }

        $fields = ['file_name', 'path', 'server', 'tunnel', 'profile_name', 'cust_id', 'date_create', 'user_id'];
        if($this->_db->insertMultiRows('file', $fields, $values)) {
            $this->_files_name_list = $files_name_list;
            return true;
        }
        return false;
    }





    public function RebuildOvpnWhiteTunFile($cid) {
        
        if($this->checkCustomerID($cid)) {
            $customer_data      = $this->_customerData;
            $customer_files_db  = $this->_db->get('file', ['cust_id', '=', $cid])->results();
            $tunnel_list = $this->getTunnelList($customer_data->server);
            $local_path = "files/" .$cid;
            //step 1 - Delete All Files FROM DB & Delete Main Files
            foreach($customer_files_db as $file) {
                if($file->profile_name == $customer_data->profile_name) {
                    unlink(dirname(__FILE__,3) . '/' . $file->path . '/' . $file->file_name);
                }
            }
            $sql_delete_file = "DELETE FROM `file` WHERE `profile_name` = '{$customer_data->profile_name}' AND `date_create` = '{$customer_data->date_create}' AND `cust_id` = '{$customer_data->id}'";
            $this->_db->query($sql_delete_file, []);

            //Step-2 Create New Main File
            $dirname = dirname(__FILE__, 3) .  "/" .$local_path;
            $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$customer_data->server]];
            $file_orgin = $dirname . '/' . $customer_data->profile_name .'.ovpn';

            if($server_define->type == 'ra') {
                $file_orgin = dirname(__FILE__, 3) .  "/" . "files/radius-org-file" . '/' . "orginal-radius-" . $customer_data->server .'.ovpn';
            }
            

            foreach($tunnel_list as $tunnel) {
                $file_name =  $customer_data->server . '-' . $customer_data->profile_name . "-" . $tunnel->name . "-" . $tunnel->typetun .".ovpn";
                $dir_whit_name = $dirname . "/" . $file_name;
                if(!copy($file_orgin, $dir_whit_name)) {
                    $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $dir_whit_name , 'RebuildOvpnWhiteTunFile');
                    return false;
                }
    
                // change domain with Line Number
                $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
                $arr = file($dir_whit_name);
                $arr[2] = $deletedFormat . PHP_EOL;
                if(!file_put_contents($dir_whit_name, $arr)) {
                    $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'RebuildOvpnWhiteTunFile');
                    return false;
                }
            
                $values[] = "('{$file_name}', '{$local_path}', '{$customer_data->server}', '{$tunnel->id}', '{$customer_data->profile_name}', '{$cid}', '{$customer_data->date_create}', '{$GLOBALS['userData']->id}')";
            }
    
            $fields = ['file_name', 'path', 'server', 'tunnel', 'profile_name', 'cust_id', 'date_create', 'user_id'];
            $this->_db->insertMultiRows('file', $fields, $values);

            //Step-3 Create Swap File
            if($this->HasSwapFile($cid)) {
                $customer_swap_data = $this->getSwapData();
                foreach($customer_swap_data as $value) {
                    $data_swap['server']            = $value->server;
                    $data_swap['profile_name']      =  $value->profile_name;
                    $values_swap = null;
                    //step 1 - Delete All Files FROM DB & Delete Swap Files
                    foreach($customer_files_db as $file) {
                        if($file->profile_name == $value->profile_name) {
                            unlink(dirname(__FILE__,3) . '/' . $file->path . '/' . $file->file_name);
                        }
                    }

                    $sql_delete_file = "DELETE FROM `file` WHERE `profile_name` = '{$value->profile_name}' AND `date_create` = '{$value->date_create}' AND `cust_id` = '{$cid}'";
                    $this->_db->query($sql_delete_file, []);

                    //Step-2 Create New Swap File
                    $local_path_swap = "files/" . $cid . '/' . 'swap-' . $value->date_create;
                    $dirname = dirname(__FILE__, 3) .  "/" . $local_path_swap;
                    $file_orgin = $dirname . '/' . $value->profile_name .'.ovpn';
                    $tunnel_list = $this->getTunnelList($value->server);
                    foreach($tunnel_list as $tunnel) {
                        $file_name =  $value->server . '-' . $value->profile_name . "-" . $tunnel->name . "-" . $tunnel->typetun .".ovpn";
                        $dir_whit_name = $dirname . "/" . $file_name;
                        if(!copy($file_orgin, $dir_whit_name)) {
                            $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $dir_whit_name , 'RebuildOvpnWhiteTunFile');
                            return false;
                        }
            
                        // change domain with Line Number
                        $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
                        $arr = file($dir_whit_name);
                        $arr[2] = $deletedFormat . PHP_EOL;
                        if(!file_put_contents($dir_whit_name, $arr)) {
                            $this->_errorHandler->addError($this->_error['DontCreateTunnelSwapFile'], 'RebuildOvpnWhiteTunFile');
                            return false;
                        }
                    
                        $values_swap[] = "('{$file_name}', '{$local_path_swap}', '{$value->server}', '{$tunnel->id}', '{$value->profile_name}', '{$cid}', '{$value->date_create}', '{$GLOBALS['userData']->id}')";
                    }
        
                    $fields = ['file_name', 'path', 'server', 'tunnel', 'profile_name', 'cust_id', 'date_create', 'user_id'];
                    $this->_db->insertMultiRows('file', $fields, $values_swap);     
                }                    
            }
            return true;
        }
        $this->_errorHandler->addError("مشترک یافت نشد!", 'RebuildOvpnWhiteTunFile');
        return false;
    } //*******END Of function******************** */






    //Server File Build
    public function createServerTunFile($data, $file_orgin, $dirname, $local_path) {
        $tunnel_list = $this->getTunnelList($data['server']);

        foreach($tunnel_list as $tunnel) {
            $file_name =  $data['server'] . '-' . $tunnel->name . "-" . $tunnel->typetun .".ovpn";
            $dir_whit_name = $dirname . "/" . $file_name;
            if(!copy($file_orgin, $dir_whit_name)) {
                $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $dir_whit_name , 'createOvpnWhiteTunFile');
                return false;
            }

            $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
            $arr = file($dir_whit_name);
            $arr[2] = $deletedFormat . PHP_EOL;
            if(!file_put_contents($dir_whit_name, $arr)) {
                $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'createOvpnWhiteTunFile');
                return false;
            }
            $time = time();
            $files_name_list[] = $local_path . "/" . $file_name;
            $values[] = "('{$file_name}', '{$local_path}', '{$data['server']}', '{$data['id']}', '{$tunnel->id}', '{$time}', '{$GLOBALS['userData']->id}')";
        }

        $fields = ['file_name', 'path', 'server', 'server_id', 'tunnel_id', 'date_create', 'user_id'];
        if($this->_db->insertMultiRows('file_server', $fields, $values)) {
            $this->_files_name_list = $files_name_list;
            return true;
        }
        return false;
    }



    //Rebuild Server File
    public function ServerRebuildTunFile($server) {
        $this->_db->get('server', ['name', '=', $server]);
        if($this->_db->count()) {
            $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$server]];
            if($server_define->type == 'cn') {
                $this->_errorHandler->addError('این سرور فایل ندارد و از نوع سرتیفیکت می باشد' , 'ServerRebuildTunFile');
                return false;
            }
            $server_files_db  = $this->_db->get('file_server', ['server', '=', $server])->results();
            $tunnel_list = $this->getTunnelList($server);
            $local_path = "files/radius-org-file/" .$server;
            //step 1 - Delete All Files FROM DB & Delete Main Files
            foreach($server_files_db as $file) {
                unlink(dirname(__FILE__,3) . '/' . $file->path . '/' . $file->file_name);
            }
            $sql_delete_file = "DELETE FROM `file_server` WHERE `server` = '{$server}';";
            $this->_db->query($sql_delete_file, []);

            //Step-2 Create New Main File
            $dirname = dirname(__FILE__, 3) .  "/" .$local_path;
            $file_orgin = dirname(__FILE__, 3) .  "/" . "files/radius-org-file" . '/' . "orginal-radius-" . $server .'.ovpn';
            $time = time();

            foreach($tunnel_list as $tunnel) {
                $file_name =  $server . '-' . $tunnel->name . "-" . $tunnel->typetun .".ovpn";
                $dir_whit_name = $dirname . "/" . $file_name;
                if(!copy($file_orgin, $dir_whit_name)) {
                    $this->_errorHandler->addError('Dont Copy File From::' . $file_orgin . ' To::' . $dir_whit_name , 'ServerRebuildTunFile');
                    return false;
                }
    
                // change domain with Line Number
                $deletedFormat = "remote " . $tunnel->domain . " " . $tunnel->port;
                $arr = file($dir_whit_name);
                $arr[2] = $deletedFormat . PHP_EOL;
                if(!file_put_contents($dir_whit_name, $arr)) {
                    $this->_errorHandler->addError($this->_error['DontCreateTunnelFile'], 'ServerRebuildTunFile');
                    return false;
                }
            
                $values[] = "('{$file_name}', '{$local_path}', '{$server}', '{$server_define->id}', '{$tunnel->id}','{$time}', '{$GLOBALS['userData']->id}')";
            }
    
            $fields = ['file_name', 'path', 'server', 'server_id', 'tunnel_id', 'date_create', 'user_id'];
            $this->_db->insertMultiRows('file_server', $fields, $values);

            return true;
        }
        $this->_errorHandler->addError("سرور یافت نشد!", 'ServerRebuildTunFile');
        return false;
    } //*******END Of function******************** */



    public function removeFileFromHost($directory) {
        if (!is_dir($directory)) {
            echo "The specified path is not a directory.";
            return;
        }
    
        $files = new RecursiveIteratorIterator(
            new RecursiveDirectoryIterator($directory, FilesystemIterator::SKIP_DOTS),
            RecursiveIteratorIterator::CHILD_FIRST
        );
    
        foreach ($files as $fileinfo) {
            $action = ($fileinfo->isDir() ? 'rmdir' : 'unlink');
            if (!$action($fileinfo->getRealPath())) {
                echo "Failed to delete " . $fileinfo->getRealPath() . "\n";
            }
        }
    
        if (!rmdir($directory)) {
            echo "Failed to delete the directory itself.";
        }
        
    } // End of removeFileFromHost


    public function removejustFile($directory) {
        if (!is_dir($directory)) {
            echo "The specified path is not a directory.";
            return;
        }
    
        $files = new FilesystemIterator($directory, FilesystemIterator::SKIP_DOTS);
    
        foreach ($files as $fileinfo) {
            if ($fileinfo->isFile()) {
                if (!unlink($fileinfo->getRealPath())) {
                    echo "Failed to delete file: " . $fileinfo->getRealPath() . "\n";
                }
            }
        }
    }




    public function getTunnelList($server = null) {
        $where = ($server)? "AND `server` = '{$server}'" : '';
        $sql = "SELECT * FROM tunnel WHERE `make` = 'on'" . $where;
        if($this->_db->query($sql, [])->count())
            return $this->_db->results();
        return false;
    }


    public function insertServer($data) {
        $sqL_check_dup = "SELECT COUNT(*) as `id` FROM `server` WHERE `domain` = '{$data['domain']}'";
        $this->_db->query($sqL_check_dup, []);
        if($this->_db->first()->id) {
            $this->_errorHandler->addError("سرور تکراری می باشد", "insertServer");
            return false;
        }
        $this->_db->query("SELECT COUNT(*) AS `id` FROM `ovl_server_registry` WHERE `display_name` = ? AND `status` <> 'decommissioned'", [(string)$data['name']]);
        if((int)$this->_db->first()->id > 0) {
            $this->_errorHandler->addError("نام نمایشی این سرور قبلاً استفاده شده است؛ برای جلوگیری از ابهام در RADIUS نام یکتا انتخاب کنید.", "insertServer");
            return false;
        }
        $file_orgin = dirname(__FILE__, 3) .  "/" . "files/radius-org-file" . '/' . "orginal-radius-" . $data['name'] .'.ovpn';
        if($data['type'] == 'ra' AND !file_exists($file_orgin)) {
            $this->_errorHandler->addError("فایل سرور یافت نشد. با مدیر پشتیبان تماس بگیرید", "insertServer");
            return false;
        }
        $sql_id = "SELECT MAX(id) AS `lastid` FROM `server`";
        $last_id = $this->_db->query($sql_id,[])->first()->lastid;
        $data['id'] = $last_id + 1;
        $uuidHex = bin2hex(random_bytes(16));
        $serverUuid = sprintf('%s-%s-%s-%s-%s', substr($uuidHex,0,8), substr($uuidHex,8,4), substr($uuidHex,12,4), substr($uuidHex,16,4), substr($uuidHex,20,12));
        $data['server_uuid'] = $serverUuid;
        if($this->_db->insert('server',$data)) {
            $this->_lastId = $data['id'];
            $this->_lastServerUUID = $serverUuid;
            $slugBase = strtolower(trim((string)preg_replace('/[^A-Za-z0-9]+/', '-', (string)$data['name']), '-'));
            if($slugBase === '') $slugBase = 'server';
            $registryOk = $this->_db->insert('ovl_server_registry', [
                'server_uuid' => $serverUuid,
                'legacy_server_id' => (int)$data['id'],
                'display_name' => (string)$data['name'],
                'canonical_slug' => $slugBase . '-legacy-' . (int)$data['id'],
                'status' => 'active'
            ]);
            if(!$registryOk) {
                $this->_db->delete('server', ['id', '=', (int)$data['id']]);
                $this->_errorHandler->addError('ثبت هویت ثابت سرور انجام نشد؛ عملیات متوقف شد.', 'insertServer');
                return false;
            }
            $aliasOk = $this->_db->insert('ovl_server_aliases', [
                'server_uuid' => $serverUuid,
                'alias' => (string)$data['name'],
                'alias_type' => 'legacy_name',
                'is_primary' => 1
            ]);
            if(!$aliasOk) {
                $this->_db->delete('ovl_server_registry', ['server_uuid', '=', $serverUuid]);
                $this->_db->delete('server', ['id', '=', (int)$data['id']]);
                $this->_errorHandler->addError('ثبت نام مستعار سرور انجام نشد؛ عملیات متوقف شد.', 'insertServer');
                return false;
            }
            $data_tunnel = [
                'ip'        => $data['ip'],
                'domain'    => $data['domain'],
                'name'      => 'org',
                'port'      => $data['ovpn_port'],
                'typetun'   => 'stun',
                'server'    => $data['name']
            ];
            $this->_db->insert('tunnel',$data_tunnel);
                        
            //insert online user count
            $data_countUserOnline = [
                'server'        => $data['name'],
                'user_count'    => 0,
                'date_update'   => 1717948372
            ];
            $this->_db->insert('count_user_online',$data_countUserOnline);
            //File Tunnel Build
            $dirname = dirname(__FILE__, 3) .  "/" . "files/radius-org-file/" . $data['name'];
            $local_path = "files/radius-org-file/" . $data['name'];
            $data_file = [
                'server' => $data['name'],
                'id'     => $data['id'],
            ];
            if(file_exists($file_orgin)) {
                $this->makedirectory($dirname);
                $this->createServerTunFile($data_file, $file_orgin, $dirname, $local_path);
            }
            return true;

        }
        $this->_errorHandler->addError("در ثبت اطلاعات مشکلی پیش آمد!", "insertServer");
        return false;
    }


    public function DeleteServer($server_id) {
        $this->_db->get('server', ['id', '=', (int)$server_id]);
        if(!$this->_db->count()) {
            $this->_errorHandler->addError("سرور یافت نشد!", "DeleteServer");
            return false;
        }

        $serverRow = $this->_db->first();
        $serverName = (string)$serverRow->name;

        // Fail closed: never delete a node while any live, historical, or
        // accounting record still refers to its current legacy server key.
        $referenceTables = [
            'users', 'data_usage', 'daily_usage', 'daily_usage_customer',
            'online_customer', 'soft_online', 'state_connect', 'swap', 'file', 'file_server', 'tunnel',
            'ovl_vpn_sessions', 'ovl_vpn_accounting_events', 'ovl_vpn_peers',
            'data_usage_wg_kib_bak_20261225'
        ];
        foreach($referenceTables as $table) {
            $exists = $this->_db->query("SHOW TABLES LIKE ?", [$table])->count();
            if(!$exists) continue;
            $columns = $this->_db->query("SHOW COLUMNS FROM `{$table}`")->results();
            $hasServer = false;
            foreach($columns as $column) {
                if(isset($column->Field) && $column->Field === 'server') { $hasServer = true; break; }
            }
            if($hasServer && $this->_db->query("SELECT 1 FROM `{$table}` WHERE `server` = ? LIMIT 1", [$serverName])->count()) {
                $this->_errorHandler->addError("حذف مسدود شد؛ در جدول {$table} هنوز اطلاعات وابسته به این سرور وجود دارد. ابتدا وابستگی‌ها را به‌صورت امن منتقل یا آرشیو کنید.", "DeleteServer");
                return false;
            }
        }

        // Registered accounting nodes are also protected by their stable slug.
        foreach(['ovl_nodes' => 'slug', 'ovl_accounting_shadow_sessions' => 'node_slug', 'ovl_accounting_shadow_events' => 'node_slug'] as $table => $column) {
            if(!$this->_db->query("SHOW TABLES LIKE ?", [$table])->count()) continue;
            if($this->_db->query("SELECT 1 FROM `{$table}` WHERE `{$column}` = ? LIMIT 1", [$serverName])->count()) {
                $this->_errorHandler->addError("حذف مسدود شد؛ این سرور در رجیستری یا Accounting ثبت شده است ({$table}).", "DeleteServer");
                return false;
            }
        }

        // Retain the immutable registry record as a decommissioned identity.
        $serverUuid = (string)($serverRow->server_uuid ?? '');
        if($serverUuid !== '') {
            $this->_db->query("UPDATE ovl_server_registry SET status='decommissioned' WHERE server_uuid=?", [$serverUuid]);
            $this->_db->query("UPDATE ovl_server_aliases SET valid_until=NOW(), is_primary=0 WHERE server_uuid=? AND valid_until IS NULL", [$serverUuid]);
            $this->_db->query("UPDATE ovl_radius_endpoints SET status='disabled' WHERE server_uuid=?", [$serverUuid]);
            $this->_db->query("INSERT INTO ovl_server_identity_outbox (event_uuid,server_uuid,event_type,payload_json,status) VALUES (UUID(),?,?,?,'pending')", [$serverUuid, 'server.decommissioned', json_encode(['legacy_server_id'=>(int)$server_id,'legacy_name'=>$serverName], JSON_UNESCAPED_UNICODE)]);
        }

        // Only disposable configuration rows are removed after the reference audit.
        $this->_db->delete('server', ['id','=', (int)$server_id]);
        $this->_db->delete('tunnel', ['server', '=', $serverName]);
        $this->_db->delete('count_user_online', ['server', '=', $serverName]);
        $this->_db->delete('file_server', ['server', '=', $serverName]);
        if($serverRow->type == 'ra') {
            $this->removeFileFromHost(dirname(__FILE__, 3) . "/files/radius-org-file/" . $serverName);
        }
        return true;
    }



    public function EditServerRAS($data, $server_id) {
        $this->_db->get('server', ['id', '=', (int)$server_id]);
        if(!$this->_db->count()) {
            $this->_errorHandler->addError("سرور یافت نشد!", "EditServerRAS");
            return false;
        }
        if(!$this->_db->update('server', (int)$server_id, $data)) {
            $this->_errorHandler->addError("خطا در ذخیره تنظیمات RAS", "EditServerRAS");
            return false;
        }
        return true;
    }

    public function isServerRASSecretConfigured($server_id) {
        $this->_db->get('server', ['id', '=', (int)$server_id]);
        if(!$this->_db->count()) return false;
        $row = $this->_db->first();
        return isset($row->radius_secret) && trim((string)$row->radius_secret) !== '';
    }

    public function EditServer($data, $server_id) {
        $this->_db->get('server', ['id', '=', $server_id]);
        if($this->_db->count()) {
            $srv_data = $this->_db->first();
            $file_orgin = dirname(__FILE__, 3) .  "/" . "files/radius-org-file" . '/' . "orginal-radius-" . $srv_data->name .'.ovpn';
            if($data['type'] == 'ra' AND !file_exists($file_orgin)) {
                $this->_errorHandler->addError("فایل سرور یافت نشد. با پشتیبان تماس بگیرید", "EditServer");
                return false;
            }
            $sql_tun = "SELECT * FROM `tunnel` WHERE `server` = ? AND `name` = 'org' LIMIT 1;";
            if($this->_db->query($sql_tun, [$srv_data->name])->count()) {
                $result = $this->_db->first();
                $data_tun = [
                    'ip'        => $data['ip'],
                    'domain'    => $data['domain'],
                    'port'      => $data['ovpn_port'],
                ];
                if(!$this->_db->update('tunnel', (int)$result->id, $data_tun)) {
                    $this->_errorHandler->addError("خطا در به‌روزرسانی اطلاعات تانل", "EditServer");
                    return false;
                }
            }
            if(!$this->_db->update('server', (int)$server_id, $data)) {
                $this->_errorHandler->addError("خطا در ذخیره اطلاعات سرور", "EditServer");
                return false;
            }
            return true;
        }
        $this->_errorHandler->addError("سرور یافت نشد!", "EditServer");
        return false;
    }



    public function insertTunnel($data) {
        $sqL_check_dup = "SELECT COUNT(*) as `id` FROM `tunnel` WHERE `domain` = '{$data['domain']}' AND `port` = '{$data['port']}' AND `server` = '{$data['server']}'";
        $this->_db->query($sqL_check_dup, []);
        if($this->_db->first()->id) {
            $this->_errorHandler->addError("تانل تکراری می باشد", "insertTunnel");
            return false;
        }
        if($this->_db->insert('tunnel',$data)) {
            $this->_lastId = $this->_db->lastInsertId();
            return true;
        }
        $this->_errorHandler->addError("در ثبت اطلاعات مشکلی پیش آمد!", "insertTunnel");
        return false;
    }



    public function DeleteTunnel($tunnelId) {
        $this->_db->get('tunnel', ['id', '=', $tunnelId]);
        if($this->_db->count()) {
            $this->_db->delete('tunnel', ['id','=', $tunnelId]);
            return true;
        }
        $this->_errorHandler->addError("تانل یافت نشد!", "DeleteTunnel");
        return false;
    }



    public function EditTunnel($data, $tunnelId) {
        $this->_db->get('tunnel', ['id', '=', $tunnelId]);
        if($this->_db->count()) {
            $this->_db->update('tunnel', $tunnelId, $data);
            return true;
        }
        $this->_errorHandler->addError("تانل یافت نشد!", "EditTunnel");
        return false;
    }


    public function HasMainFile($cid, $profile_name) {
        $this->checkCustomerID($cid);
        $customer_data = $this->getCustomerData();
        //$sql = "SELECT * FROM `file` WHERE `cust_id` = ? AND `profile_name` = ? ORDER BY `id`";
        //$new_sql = "select `users`.`profile_name` as `profile_name`,`file`.`cust_id` as `cust_id`,`file`.`date_create` as `date_create`,`file`.`file_name` as `file_name`,`file`.`id` as `id`,`file`.`path` as `path`,`file`.`profile_name` as `profile_name_actual`,`file`.`server` as `server`,`file`.`tunnel` as `tunnel`,`file`.`user_id` as `user_id`,`tunnel`.`name` as `name`,`tunnel`.`typetun` as `typetun` from `tunnel`,`file`,`users` where ((`users`.`profile_name`=?)) and ((`users`.`id`=?)) and (`tunnel`.`id`=`file`.`tunnel`) and (`file`.`cust_id`=`users`.`id`) group by `users`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`file`.`file_name`,`file`.`id`,`file`.`path`,`file`.`profile_name`,`file`.`server`,`file`.`tunnel`,`file`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun` order by `users`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`file`.`file_name`,`file`.`id`,`file`.`path`,`file`.`profile_name`,`file`.`server`,`file`.`tunnel`,`file`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun`";
        $new_sql = "select `users`.`profile_name` as `profile_name`,`file`.`cust_id` as `cust_id`,`file`.`date_create` as `date_create`,`file`.`file_name` as `file_name`,`file`.`id` as `id`,`file`.`path` as `path`,`file`.`profile_name` as `profile_name_actual`,`file`.`server` as `server`,`file`.`tunnel` as `tunnel`,`file`.`user_id` as `user_id`,`tunnel`.`name` as `name`,`tunnel`.`typetun` as `typetun` from `users`,`tunnel`,`file` where ((`file`.`path` not like " . '"%swap%"' .")) and ((`file`.`date_create`= ? )) and ((`users`.`profile_name`= ? )) and (`users`.`id`=`file`.`cust_id`) and (`tunnel`.`id`=`file`.`tunnel`) group by `users`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`file`.`file_name`,`file`.`id`,`file`.`path`,`file`.`profile_name`,`file`.`server`,`file`.`tunnel`,`file`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun` order by `users`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`file`.`file_name`,`file`.`id`,`file`.`path`,`file`.`profile_name`,`file`.`server`,`file`.`tunnel`,`file`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun`";
        $this->_db->query($new_sql, [$customer_data->date_create, $profile_name]);
        if($this->_db->count()) {
            $this->_mainFile = $this->_db->results();
            return true;
        }
        return false;
    }


    public function HasSwapFile($cid, $swap_id = null) {
        $where = ($swap_id) ? ['id','=', $swap_id] : ['customer_id','=', $cid];
        $this->_db->get('swap',$where);
        if($this->_db->count()) {
            $this->_swap_data = $this->_db->results();
            // اگر مشترک بیش از یک اکانت پشتیبان داشت
            if(count($this->_swap_data) > 1) {
                
                $set = '';
                foreach($this->_swap_data as $swap_data) {
                    $set .= "?,";
                    $profile_filter[] = $swap_data->profile_name;
                }
                $set = substr($set,0,-1);
                //$sql = "SELECT * FROM `file` WHERE `profile_name` IN ({$set}) AND `cust_id` = ? ORDER BY `id`";

                $new_sql = "select `file`.`id` as `id`,`file`.`file_name` as `file_name`,`file`.`path` as `path`,`file`.`server` as `server`,`file`.`tunnel` as `tunnel`,`file`.`profile_name` as `profile_name`,`file`.`cust_id` as `cust_id`,`file`.`date_create` as `date_create`,`tunnel`.`domain` as `domain`,`tunnel`.`name` as `name`,`tunnel`.`typetun` as `typetun` from `tunnel`,`swap`,`users`,`file` where (`tunnel`.`id`=`file`.`tunnel`) and (`swap`.`profile_name`=`file`.`profile_name`) and (`users`.`id`=`file`.`cust_id`) and  (`swap`.`profile_name` in ({$set})) and (`users`.`id` in (?)) group by `file`.`id`,`file`.`file_name`,`file`.`path`,`file`.`server`,`file`.`tunnel`,`file`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`tunnel`.`domain`,`tunnel`.`name`,`tunnel`.`typetun` order by `file`.`id`,`file`.`file_name`,`file`.`path`,`file`.`server`,`file`.`tunnel`,`file`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`tunnel`.`domain`,`tunnel`.`name`,`tunnel`.`typetun`";

                $profile_filter[] = $cid;
                $this->_db->query($new_sql, $profile_filter);
                if($this->_db->count()) {
                    $this->_swapFile = $this->_db->results();
                    return true;
                }
            } else {
                //$where = ['profile_name','=', $this->_swap_data[0]->profile_name];
                $new_sql = "select `file`.`id` as `id`,`file`.`file_name` as `file_name`,`file`.`path` as `path`,`file`.`server` as `server`,`file`.`tunnel` as `tunnel`,`file`.`profile_name` as `profile_name`,`file`.`cust_id` as `cust_id`,`file`.`date_create` as `date_create`,`tunnel`.`domain` as `domain`,`tunnel`.`name` as `name`,`tunnel`.`typetun` as `typetun` from `tunnel`,`swap`,`users`,`file` where (`tunnel`.`id`=`file`.`tunnel`) and (`swap`.`profile_name`=`file`.`profile_name`) and (`users`.`id`=`file`.`cust_id`) and  (`swap`.`profile_name` in (?)) and (`users`.`id` in (?)) group by `file`.`id`,`file`.`file_name`,`file`.`path`,`file`.`server`,`file`.`tunnel`,`file`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`tunnel`.`domain`,`tunnel`.`name`,`tunnel`.`typetun` order by `file`.`id`,`file`.`file_name`,`file`.`path`,`file`.`server`,`file`.`tunnel`,`file`.`profile_name`,`file`.`cust_id`,`file`.`date_create`,`tunnel`.`domain`,`tunnel`.`name`,`tunnel`.`typetun`";
                $profile_filter[] = $this->_swap_data[0]->profile_name;
                $profile_filter[] = $cid;
                $this->_db->query($new_sql, $profile_filter);
                //$this->_db->get('file',$where);
                if($this->_db->count()) {
                    $this->_swapFile = $this->_db->results();
                    return true;
                }
            }
            return true;
        }
        return false;
    }



    public function HasServerFiles($server) {
        if($server == 'all') {
            $where = "";
            $params = [];
        } else {
            $set = '';
            foreach($server as $srv) {
                $set .= "?,";
            }
            $set = substr($set,0,-1);
            $params = $server;
            $where = " `file_server`.`server` NOT IN({$set}) and";
        }
        
        $new_sql = "select `file_server`.`server_id` as `server_id`,`file_server`.`date_create` as `date_create`,`file_server`.`file_name` as `file_name`,`file_server`.`id` as `id`,`file_server`.`path` as `path`, `file_server`.`server` as `server`,`file_server`.`tunnel_id` as `tunnel_id`,`file_server`.`user_id` as `user_id`,`tunnel`.`name` as `name`,`tunnel`.`typetun` as `typetun` from `tunnel`,`file_server` where". $where ." (`tunnel`.`id`=`file_server`.`tunnel_id`) group by `file_server`.`server`,`file_server`.`date_create`,`file_server`.`file_name`,`file_server`.`id`,`file_server`.`path`,`file_server`.`tunnel_id`,`file_server`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun` order by `file_server`.`server`,`file_server`.`server_id`,`file_server`.`date_create`,`file_server`.`file_name`,`file_server`.`id`,`file_server`.`path`,`file_server`.`tunnel_id`,`file_server`.`user_id`,`tunnel`.`name`,`tunnel`.`typetun`";
        $this->_db->query($new_sql, $params);
        if($this->_db->count()) {
            $this->_serverFiles = $this->_db->results();
            return true;
        }
        return false;
    }


    

    public function EditSwapTableForStop($cust_id, $state = 'yes') {
        $time = time();
        $sql = "UPDATE `swap` SET `date_edit`= {$time}, `blocked` = '{$state}' WHERE `customer_id` = {$cust_id}";
        if(!$this->_db->query($sql, [])->error()) {
            return true;
        }
        return fales;
    }



    public function checkProfileUniqInDBandLength($server, $profile_name, $id = null) {
        if(strlen($profile_name) > 64) {
            $this->_errorHandler->addError($this->_error['profile_name_length_big'] , 'checkProfileUniqInDBandLength');
            return false; 
        }
        $sql_users_prefix   = "";
        $sql_swap_prefix    = "";
        if($id) {
            $sql_users_prefix   = " AND `id` != {$id}";
            $sql_swap_prefix    = " AND `customer_id` != {$id}";
        }
        $sql_users = "SELECT `id` FROM `users` WHERE `profile_name` = ?" . $sql_users_prefix;
        $sql_swap = "SELECT `id` FROM `swap` WHERE `profile_name` = ?" . $sql_swap_prefix;
        //$params['server'] = $server;
        $params['profile_name'] = $profile_name;
        $this->_db->query($sql_users, $params);
        if($this->_db->count()) {
            $this->_errorHandler->addError($this->_error['profile_name_exists'] , 'checkProfileUniqInDBandLength');
            return false;
        }
        $this->_db->query($sql_swap, $params);
        if($this->_db->count()) {
            $this->_errorHandler->addError($this->_error['profile_name_exists'] , 'checkProfileUniqInDBandLength');
            return false;
        }
        return true;
    }



    //********Get Status From Server */

    public function getOnlineUserFromServer($server) {
        $server_define = $GLOBALS['server_list'][$GLOBALS['server_list_name'][$server]];
        // Use the private management IP configured in the server record.
        $host = $server_define->ip;
        $user = $server_define->user;
        $port = (int)$server_define->port;
        $key = '/var/lib/ovs-ssh/id_ed25519';
        $knownHosts = '/var/lib/ovs-ssh/known_hosts';

        $command = [
            '/usr/bin/ssh',
            '-i', $key,
            '-o', 'BatchMode=yes',
            '-o', 'IdentitiesOnly=yes',
            '-o', 'ConnectTimeout=8',
            '-o', 'StrictHostKeyChecking=yes',
            '-o', 'UserKnownHostsFile=' . $knownHosts,
            '-p', (string)$port,
            $user . '@' . $host,
            'cat /var/log/openvpn/status.log'
        ];
        $descriptors = [
            0 => ['pipe', 'r'],
            1 => ['pipe', 'w'],
            2 => ['pipe', 'w']
        ];
        $process = @proc_open($command, $descriptors, $pipes);
        if (!is_resource($process)) return false;
        fclose($pipes[0]);
        stream_set_blocking($pipes[1], true);
        stream_set_blocking($pipes[2], true);
        $stdout = stream_get_contents($pipes[1]);
        $stderr = stream_get_contents($pipes[2]);
        fclose($pipes[1]);
        fclose($pipes[2]);
        $exitCode = proc_close($process);
        if ($exitCode !== 0 || $stdout === false || !str_contains($stdout, 'OpenVPN CLIENT LIST')) {
            error_log('[ovs-cron] SSH status command failed for ' . $server . ': ' . trim((string)$stderr));
            return false;
        }

        $output = $stdout;
        $dir_with_name_file = dirname(__FILE__, 3) . '/status/' . $server;
        if (@file_put_contents($dir_with_name_file, $output, LOCK_EX) === false) {
            error_log('[ovs-cron] Cannot write status cache for ' . $server);
            return false;
        }

        $arr = file($dir_with_name_file, FILE_IGNORE_NEW_LINES);
        if (!is_array($arr) || count($arr) < 3) return false;
        unset($arr[0], $arr[1], $arr[2]);

        $new_arr = [];
        foreach ($arr as $line) {
            if (strpos($line, 'ROUTING TABLE') !== false || strpos($line, 'GLOBAL STATS') !== false || strpos($line, 'END') !== false) break;
            $line_new_arr = explode(',', $line);
            if (count($line_new_arr) < 6) continue;
            $line_new_arr[4] = strtotime($line_new_arr[4]);
            $line_new_arr[3] = (int)($line_new_arr[3] / 1000000);
            $line_new_arr[2] = (int)($line_new_arr[2] / 1000000);
            $new_arr[] = [
                'profile_name' => $line_new_arr[0],
                'ip' => $line_new_arr[1],
                'br' => $line_new_arr[2],
                'bs' => $line_new_arr[3],
                'date_connect' => $line_new_arr[4],
                'server' => $server
            ];
        }
        $this->_userOnlineCount = count($new_arr);
        return $new_arr;
    } // End Function *************************************



    public function getUserOnlineCount() {
        return $this->_userOnlineCount;
    }


    public function UpdateUserOnlineCount() {
        $sql = "UPDATE `count_user_online` o
        JOIN (
        SELECT server, COUNT(*) AS `server_count`
            FROM `online_customer`
            GROUP BY `server`
        ) t ON o.server = t.server
        SET o.user_count = t.server_count, o.date_update = UNIX_TIMESTAMP();";

        $this->_db->query($sql, []);
        return true;
    }


    public function UpdateUserOnlineCountByServer($server, $total) {
        if($this->_db->get('count_user_online', ['server', '=', $server])->count()) {
            $time = time();
            $sql = "UPDATE `count_user_online` SET `user_count`= ?,`date_update`= ? WHERE `server` = ?;";
            if($this->_db->query($sql, [$total, $time, $server])->error()) {
                return true;
            }
        }
        return false;
    }


    public function getUserOnlineFromDB($server = 'all') {
        if($server == 'all') {
            $this->_db->get('online_customer', [1,'=', 1]);
            return $this->_db->results();
        }
        $this->_db->get('online_customer', ['server','=', $server]);
        return $this->_db->results();
    }


    // get profile_name is array
    public function getUserOnlineFromDBByProfileName($profile_name) {
        $set = '';
        foreach($profile_name as $pofile) {
            $set .= "'{$pofile}',";
        }
        $set = substr($set,0,-1);
        $sql = "SELECT * FROM `online_customer` WHERE `profile_name` IN ({$set}) ORDER BY `profile_name`";
        $this->_db->query($sql, []);
        if($this->_db->count()) {
            $results = $this->_db->results();
            return $results;
        }
        return false;
    }


    public function getCountUserOnlineFromDB($server = 'all') {
        if($server == 'all') {
            $this->_db->get('count_user_online', [1,'=', 1]);
            return $this->_db->results();
        }
        $this->_db->get('count_user_online', ['server','=', $server]);
        return $this->_db->first();
    }


    public function insertProfileToDataUsage($data, $cust_id, $type) {
        $data_needel['profile_name']    = $data['profile_name'];
        $data_needel['server']          = $data['server'];
        $data_needel['cust_id']         = $cust_id;
        $data_needel['type']            = $type;

        if($this->_db->insert('data_usage',$data_needel)){
            return $this->_db->lastInsertId();
        }
        return true;
    }//*****End Function */



    public function getLastInsertIdFromDataUsage() {
        return $this->_lastIdData_usage;
    }


    public function removeProfileFromDataUsage($profile_name, $cust_id = null) {
        if($cust_id) {
            $where = ['cust_id', '=', $cust_id];
            $this->_db->delete('data_usage', $where);
            if($this->_db->isDone()) {
                return true;
            }
            return true;
        }
        $where = ['profile_name', '=', $profile_name];
        $this->_db->delete('data_usage', $where);
        if($this->_db->isDone()) {
            return true;
        }
        return true;
    }


    public function getTotalUsageCustomer($cust_id) {
        return $this->_db->query("SELECT COALESCE((SELECT SUM(total) FROM data_usage WHERE cust_id = ? AND LOWER(type) IN ('main','swap','openvpn','ovpn')),0) + COALESCE((SELECT SUM(total_input_bytes + total_output_bytes) / 1000000.0 FROM ovl_vpn_sessions WHERE user_id = ? AND protocol IN ('ocserv','ikev2','l2tp','wireguard')),0) AS total_usage",[$cust_id,$cust_id])->first()->total_usage;
    }

    public function ResetTraffic($cust_id) {
        if($this->checkCustomerID($cust_id)) {
            $custData = $this->getCustomerData();
            if($custData->limit) {
                $oldBase = (float)($custData->base_limit ?? 0);
                $totalUsage = (float)$this->getTotalUsageCustomer($cust_id);
                $newBase = $totalUsage;
                $data['base_limit'] = $newBase;
                if($this->edit_customer($data, $cust_id, false)){
                    if (!empty($GLOBALS['users']) && ($GLOBALS['users']->isAgent() || $GLOBALS['users']->isMainAdmin()) && !empty($GLOBALS['userData'])) {
                        $quota = (float)$custData->limit;
                        AgentAudit::log('reset_traffic', $cust_id, $custData->profile_name ?? null, null, [
                            'reset'=>[
                                'quota_gb'=>$quota,
                                'usage_before_reset_gb'=>max(0, $totalUsage - $oldBase) / 1000,
                                'available_after_reset_gb'=>$quota,
                                'unlimited'=>false
                            ],
                            'changes'=>[
                                'base_limit'=>['label'=>'مبنای محاسبه مصرف','before'=>$oldBase,'after'=>$newBase]
                            ]
                        ]);
                    }
                    return true;
                }
                $this->_errorHandler->addError($this->_error['UpdateDataBase'] , 'ResetTraffic');
                return false;
            }
            $this->_errorHandler->addError($this->_error['NoLimitationForCustomer'] , 'ResetTraffic');
            return false;
        }
        $this->_errorHandler->addError($this->_error['noCustomerFound'] , 'ResetTraffic');
        return false;
    }

    public function updateDataUsage($filed, $old_value, $new_value) {
        $sql = "UPDATE `data_usage` SET `{$filed}` = '{$new_value}' WHERE `{$filed}` = '{$old_value}'";
		$this->_db->query($sql);
    }



    public function getCustomerDataFromDataUsage($data_filed) {
        $filed = "profile_name";
        if(is_numeric($data_filed))
            $filed = "cust_id";
        $this->_db->get('data_usage', [$filed, '=', $data_filed]);
        if($this->_db->count()) {
            return $this->_db->results();
        }
        return false;
    }


    //Daily Report Data Usage Cystomer
    public function getTop10CustomerDataUsage() {
        $sql = "SELECT data_usage.profile_name, data_usage.total, data_usage.date_update, data_usage.cust_id, users.customer_name, users.mobile, users.date_create FROM `data_usage` JOIN users ON data_usage.cust_id = users.id WHERE (data_usage.profile_name not LIKE '%admin%') ORDER BY total DESC LIMIT 10;";
        $this->_db->query($sql, []);
        if($this->_db->count()) {
            return $this->_db->results();
        }
        return false;
    }   



    public function getServarDataUsageDaily( $server = 'all') {
        if($server == 'all') {
            //$sql = "SELECT server,date,SUM(total_usage) AS total_usage FROM daily_usage GROUP BY date ORDER BY date LIMIT 30;";
            $sql = "SELECT server, date, SUM(total_usage) AS total_usage FROM daily_usage WHERE date >= UNIX_TIMESTAMP(CURRENT_DATE - INTERVAL 30 DAY) GROUP BY date ORDER BY date ASC LIMIT 30;";
        }
        else {
            //$sql = "SELECT server,date,SUM(total_usage) AS total_usage FROM daily_usage WHERE `server` = '{$server}' GROUP BY date ORDER BY date LIMIT 30;";
            $sql = "SELECT server, date, SUM(total_usage) AS total_usage FROM daily_usage WHERE `server` = '{$server}' AND date >= UNIX_TIMESTAMP(CURRENT_DATE - INTERVAL 30 DAY) GROUP BY date ORDER BY date ASC LIMIT 30;";
        }
        $this->_db->query($sql, []);
        if($this->_db->count()) {
            $res = $this->_db->results();
            $base_usage = $res[0]->total_usage;
            unset($res[0]);
            $new_res = [];
            foreach($res as $row) {
                $temp = $row->total_usage;
                $row->total_usage = $row->total_usage - $base_usage;
                $base_usage = $temp;
                $new_res[] = $row;
            }
            return $new_res;
        }
        return false;
    }



    public function getCustomerDataUsageDailyChart($cust_id) {
        $results_dataUsage = $this->getCustomerDataFromDataUsage($cust_id);
        foreach($results_dataUsage as $row) {
            $sql = "SELECT * FROM daily_usage_customer WHERE `profile_name` = '{$row->profile_name}' AND `cust_id` = '{$cust_id}' AND `server` = '{$row->server}' AND date >= UNIX_TIMESTAMP(CURRENT_DATE - INTERVAL 30 DAY) ORDER BY date ASC LIMIT 30;";
            $this->_db->query($sql, []);
            if($this->_db->count()) {
                $res = $this->_db->results();
                $base_usage = $res[0]->total_usage;
                unset($res[0]);
                $new_res = [];
                foreach($res as $row) {
                    $temp = $row->total_usage;
                    $row->total_usage = $row->total_usage - $base_usage;
                    $base_usage = $temp;
                    $row->date = jDateTime::date('j F' , $row->date);
                    $new_res[] = $row;
                    //$row->total_usage = (int)($row->total_usage / 1000);
                }
                $final_result[] = $new_res;
            }  
        }
        return $final_result;
    }



    //*********************************API******************************* */
    public function clientConnect($profile_name, $server, $local_ip) {
        $data['profile_name'] = $profile_name;
        $data['server'] = $server;
        $data['ip'] = $local_ip;
        $data['date_connect'] = time();
        $data['br'] = 55;
        $data['bs'] = 55;

        if($this->_db->insert('online_customer',$data)){
            return true;
        }
    }


    public function clientDisconnect($data) {
        //$sql_delete = "DELETE FROM `online_customer` WHERE `profile_name` = ? AND `server` = ?";
        //$this->_db->query($sql_delete, [$data['profile_name'], $data['server']]);

        $bs             = (int)($data['bs'] / 1000000);
        $br             = (int)($data['br'] / 1000000);
        $total          = $bs + $br;
        $date_update    = time();
        $profile_name   = $data['profile_name'];
        $server         = $data['server'];
        $cust_id        = $data['cust_id'];

        //******Insert Data FOR State Connect */
        $data_state = [
            'profile_name'      => $profile_name,
            'cust_id'           => $cust_id,
            'server'            => $server,
            'br'                => $br,
            'bs'                => $bs,
            'data_usage'        => $total,
            'date_disconnect'   => $date_update
        ];
        $this->_db->insert('state_connect', $data_state);
        
        //******Update Data Usage Table ******* */
        //$sql_du = "UPDATE `data_usage` SET `br` = '{$br}', `bs` = '{$bs}', `total` = `total` + '{$total}', `date_update` = '{$date_update}'  WHERE `profile_name` = '{$profile_name}' AND `server` = '{$server}'";
        $sql_du = "INSERT INTO data_usage (profile_name, server, cust_id, type, br, bs, total, date_update)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)
        ON DUPLICATE KEY UPDATE
        br = VALUES(br),
        bs = VALUES(bs),
        total = total + VALUES(total),
        date_update = VALUES(date_update)";
        if($this->_db->query($sql_du,[$profile_name, $server, $cust_id, "swap", $br, $bs, $total, $date_update])->error())
            return true;
        return false;
    }



    public function checkBlockClient($profile_name, $server) {
        $sql_cust = "SELECT users.id, users.blocked
        FROM users
        INNER JOIN data_usage ON users.id = data_usage.cust_id
        WHERE data_usage.profile_name = '{$profile_name}' AND data_usage.server = '{$server}';";
        //$this->_db->query($sql_cust, []);
        if($this->_db->query($sql_cust, [])->count()) {
            //$data_usage_res = $this->_db->first();
            if($this->_db->first()->blocked == 'no')
                return true;
        }
        return false;
    }



    public function insertToDataUsage($profile_name, $server, $cust_id, $total_usage, $br, $bs, $acction) {
        $sqlCheck = "SELECT * FROM data_usage WHERE profile_name = ? AND server = ?";
        $time = time();
        //when new - total update total = total + br(old) + bs(old) AND update br AND bs ba value jadid
        // just br = br and bs = bs ba value jadid
        if($this->_db->query($sqlCheck, [$profile_name, $server])->count()) {
            //new sessoin
            if($acction == 'new') {
                $sqlUpdate = "UPDATE data_usage SET total = total + (SELECT br FROM data_usage WHERE profile_name = ? AND server = ?) + (SELECT bs FROM data_usage WHERE profile_name = ? AND server = ?),br = ?, bs = ?, date_update = ? WHERE profile_name = ? AND server = ? ";
                $this->_db->query($sqlUpdate,[$profile_name, $server,$profile_name, $server,$br,$bs,$time,$profile_name, $server]);
                return true;
            }
            //old session
            $sqlUpdate = "UPDATE data_usage SET br = ?, bs = ?, date_update = ? WHERE profile_name = ? AND server = ? ";
            $this->_db->query($sqlUpdate,[$br,$bs,$time,$profile_name, $server]);
            return true;
        }
        $sqlInsert = "INSERT INTO data_usage (profile_name, server, cust_id, type, br, bs, total, date_update) VALUES (?, ?, ?, ?, ?, ?, ?, ?)";
        $this->_db->query($sqlInsert,[$profile_name, $server, $cust_id, 'swap', $br, $bs, 0, $time]);
        return true;
    }



    public function AuthCutomerForRadius($profile_name, $mobile) {
        $sql = "SELECT `id` FROM users WHERE `profile_name` = ? AND `mobile` = ? AND `date_end` >= UNIX_TIMESTAMP(CURRENT_TIMESTAMP) AND `trash` = 'no' AND `blocked` = 'no' LIMIT 1";
        $this->_db->query($sql, [$profile_name, $mobile]);
        if($this->_db->count()) {
            return true;
        }
        return false;
    }


    public function AuthCutomerForRadiusSoftEther($profile_name, $mobile) {
        $sql = "SELECT * FROM users WHERE `profile_name` = ? AND `mobile` = ? AND `date_end` >= UNIX_TIMESTAMP(CURRENT_TIMESTAMP) AND `trash` = 'no' AND `blocked` = 'no' LIMIT 1";
        $this->_db->query($sql, [$profile_name, $mobile]);
        if($this->_db->count()) {
            $sql_soft = "SELECT * FROM `soft_online` WHERE `profile_name` = '{$profile_name}'";
            if($this->_db->query($sql_soft,[])->count())
                return false;
            return true;
        }
        return false;
    }



    public function insertSoftOnlineSession($usernames, $iso_server) {
        
        //*****Insert Soft Online Customer****** */ 
        //Delete Old Session*******************
        $sql_delete = "DELETE FROM `soft_online` WHERE `server` = '{$iso_server}'";
        $this->_db->query($sql_delete,[]);

        $sql = "INSERT INTO `soft_online` (`profile_name`, `server`, `proto`, `time`) VALUES ";
        $time = time();
        foreach($usernames as $user) {
            $user = trim($user);
            $sql .= "('{$user}', '{$iso_server}', 'openvpn', {$time}), ";
        }
        $sql = substr($sql, 0, -2);
        $this->_db->query($sql,[]);

        //*****Insert Online Customer****** */   
        //Delete Old Session******************* 
        $sql_delete = "DELETE FROM `online_customer` WHERE `server` = '{$iso_server}'";
        $this->_db->query($sql_delete,[]);

        $sql = "INSERT INTO `online_customer` (`profile_name`, `ip`, `br`, `bs`, `date_connect`, `server`) VALUES ";
        $time = time();
        foreach($usernames as $user) {
            $user = trim($user);
            $sql .= "('{$user}', '192.168.1.1' , '1', '1',{$time}, '{$iso_server}'), ";
        }
        $sql = substr($sql, 0, -2);
        $this->_db->query($sql,[]);
        
        return false;
    }



    public function getAllUserOnlineSoftether($server = 'all') {
        $sql = "SELECT * FROM `soft_online`;";
        if($server != 'all')
            $sql .= " WHERE `server` = {$server}";
        $this->_db->query($sql,[]);
        return $this->_db->results();
    }

    public function countUserOnlineSoftether($server = 'all') {
        $sql = "SELECT COUNT(*) AS count FROM `soft_online`";
        if($server != 'all')
            $sql .= " WHERE `server` = {$server}";
        return $this->_db->query($sql,[])->first();
    }



    public function mktime($string, $hours = null) {
		if(mb_strlen($string) <= 10 ) {
			$array = explode('/', $string);
			if(count($array) == 3) {
				$year = $array[0];
				$mo = $array[1];
				$day = $array[2];
				$hours = ($hours) ? $hours : 0;

				if(@$date = $this->_date->mktime($hours,0,0, $mo, $day, $year)){
					return $date;
				}
				return null;
			}

			return null;

		} else {
			return null;
		}
		
	} //end mktime


    public function makedirectory($path) {
        if (is_dir($path)) {
            return true;
        }
        return @mkdir($path, 0755, true) || is_dir($path);
    }



    public function short_url_yun($title, $url) {
        $data = json_encode([
            "title" => $title,
            "url" => $url,
        ]);

        $ch = curl_init('https://yun.ir/api/v1/urls');
        curl_setopt($ch, CURLOPT_CUSTOMREQUEST, "POST");
        curl_setopt($ch, CURLOPT_POSTFIELDS, $data);
        curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
        curl_setopt($ch, CURLOPT_HTTPHEADER, [
                'Content-Type: application/json',
                'X-API-Key: 2032:do5bc2hg6v40ggcc4gwgskk04gccgw8',
                'Content-Length: ' . strlen($data)
        ]);

        $result = curl_exec($ch);
        return json_decode($result, 1);
    }




    public function errors() {
		return $this->_errorHandler;
	} // END errors


    public function ErrorDB() {
        return $this->_db->getErrorInfo();
    }
    
    
    public function getCustomerData() {
        return $this->_customerData;
    }

    public function getLastID() {
        return $this->_lastId;
    }

    public function getLastServerUUID() {
        return $this->_lastServerUUID;
    }

    public function getFilesList() {
        return $this->_files_name_list;
    }


    public function getServerFiles() {
        return $this->_serverFiles;
    }

    public function getMainFile() {
        return $this->_mainFile;
    }

    public function getSwapFile() {
        return $this->_swapFile;
    }

    public function getSwapData() {
        return $this->_swap_data;
    }

    
}




?>