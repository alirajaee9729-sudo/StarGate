<?php
class AgentAudit {
    public static function log($action, $customerId=null, $profileName=null, $amount=null, $details=[]) {
        if (empty($GLOBALS['users']) || !($GLOBALS['users']->isAgent() || $GLOBALS['users']->isMainAdmin()) || empty($GLOBALS['userData'])) return false;
        try {
            $db=DB::getInstance();
            $db->insert('agent_activity_log', [
                'agent_id'=>(int)$GLOBALS['userData']->id,
                'action_type'=>(string)$action,
                'customer_id'=>$customerId ? (int)$customerId : null,
                'profile_name'=>$profileName !== null ? (string)$profileName : null,
                'amount'=>$amount !== null && $amount !== '' ? (float)$amount : null,
                'details'=>json_encode($details, JSON_UNESCAPED_UNICODE|JSON_UNESCAPED_SLASHES),
                'created_at'=>time()
            ]);
            return true;
        } catch (Throwable $e) { error_log('AgentAudit: '.$e->getMessage()); return false; }
    }

    public static function changedFields($before, $after) {
        $fields=['auth_password'=>'رمز عبور','mobile'=>'موبایل','customer_name'=>'نام مشترک','limit'=>'حجم مجاز (GB)','base_limit'=>'مبنای محاسبه مصرف','status'=>'وضعیت','clearing'=>'وضعیت تسویه','date_end'=>'تاریخ پایان','price'=>'قیمت ثبت‌شده','blocked'=>'مسدودی','onsession'=>'تعداد نشست'];
        $changes=[];
        foreach($fields as $key=>$label) {
            if (array_key_exists($key,$after) && (string)($before[$key] ?? '') !== (string)$after[$key]) {
                $changes[$key]=$key==='auth_password' ? ['label'=>$label,'before'=>null,'after'=>'تغییر کرد'] : ['label'=>$label,'before'=>$before[$key] ?? null,'after'=>$after[$key]];
            }
        }
        return $changes;
    }
}
