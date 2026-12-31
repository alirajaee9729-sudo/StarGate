<?php
require_once('lib/config.inc.php');
$users->justUser();
if (!$users->isMainAdmin()) { Redirect::to('denied.php'); exit; }

$agents=$users->getAgents();
$admin=$users->data();
array_unshift($agents,(object)['id'=>$admin->id,'username'=>$admin->username,'name'=>'مدیر اصلی']);
$agentId=isset($_GET['agent']) && ctype_digit((string)$_GET['agent']) ? (int)$_GET['agent'] : 0;
$from=isset($_GET['from']) && preg_match('/^\d{4}-\d{2}-\d{2}$/',$_GET['from']) ? strtotime($_GET['from'].' 00:00:00') : strtotime(date('Y-m-01 00:00:00'));
$to=isset($_GET['to']) && preg_match('/^\d{4}-\d{2}-\d{2}$/',$_GET['to']) ? strtotime($_GET['to'].' 23:59:59') : time();
$db=DB::getInstance();
$where=' WHERE l.created_at BETWEEN ? AND ?'; $params=[$from,$to];
if($agentId){$where.=' AND l.agent_id = ?';$params[]=$agentId;}
$db->query("SELECT l.*, a.name AS agent_name, a.username AS agent_username, COALESCE(u.profile_name,l.profile_name) AS customer_username, u.trash AS customer_trash, u.date_edit AS customer_edit_time
 FROM agent_activity_log l
 LEFT JOIN admin a ON a.id=l.agent_id
 LEFT JOIN users u ON u.id=l.customer_id".$where."
 ORDER BY l.created_at ASC, l.id ASC LIMIT 5000",$params);
$logs=$db->results();
foreach($logs as $x){
    $x->date_text=jDateTime::date('Y/m/d H:i',$x->created_at);
    $x->details_data=json_decode($x->details ?: '{}',true) ?: [];
    // Older deletions were recorded as a quota change when moving to trash.
    $legacyLimit=$x->details_data['changes']['limit'] ?? null;
    if ($x->action_type==='change_limit' && $x->customer_trash==='yes'
        && is_array($legacyLimit) && isset($legacyLimit['after'])
        && (float)$legacyLimit['after']===0.0 && (int)$x->customer_edit_time===(int)$x->created_at)
        $x->action_type='delete_user';

    $x->action_text=[
        'create_user'=>'ساخت کاربر',
        'delete_user'=>'حذف کاربر',
        'reset_traffic'=>'ریست ترافیک',
        'change_limit'=>'تغییر حجم مجاز',
        'change_user'=>'ویرایش مشخصات کاربر',
        'change_status'=>'تغییر وضعیت / تمدید',
        'create_swap'=>'ساخت پروفایل پشتیبان'
    ][$x->action_type] ?? $x->action_type;
    $parts=[];
    if($x->action_type==='create_user') {
        if (array_key_exists('limit_gb', $x->details_data) && $x->details_data['limit_gb'] !== null) {
            $gb=(float)$x->details_data['limit_gb'];
            $parts[]='حجم اولیه: '.($gb>0 ? rtrim(rtrim(number_format($gb,2,'.',''),'0'),'.').' گیگابایت' : 'نامحدود');
        } else {
            $parts[]='حجم اولیه: در گزارش قدیمی ثبت نشده';
        }
    }
    foreach(($x->details_data['changes'] ?? []) as $key=>$c) {
        $label=$c['label'] ?? $key;
        if($key==='limit') {
            $old=(float)($c['before'] ?? 0); $new=(float)($c['after'] ?? 0);
            $fmt=function($v){return $v>0 ? rtrim(rtrim(number_format($v,2,'.',''),'0'),'.').' گیگ' : 'نامحدود';};
            $parts[]=$label.': '.$fmt($old).' ← '.$fmt($new);
        } elseif($key==='base_limit') {
            $parts[]=$label.' تغییر کرد (مقدار ذخیره‌شده قبل: '.number_format((float)($c['before'] ?? 0)).'، بعد: '.number_format((float)($c['after'] ?? 0)).')';
        } else {
            $old=$c['before'] ?? '—'; $new=$c['after'] ?? '—';
            if($key==='date_end') { $old=$old ? jDateTime::date('Y/m/d',$old) : '—'; $new=$new ? jDateTime::date('Y/m/d',$new) : '—'; }
            $parts[]=$label.': '.$old.' ← '.$new;
        }
    }
    if($x->action_type==='reset_traffic') {
        $reset=$x->details_data['reset'] ?? [];
        if (array_key_exists('available_after_reset_gb', $reset) && $reset['available_after_reset_gb'] !== null) {
            $v=(float)$reset['available_after_reset_gb'];
            $parts[]='ریست ترافیک انجام شد؛ حجم قابل‌استفاده مجدد: '.rtrim(rtrim(number_format($v,2,'.',''),'0'),'.').' گیگابایت';
        } elseif (!empty($reset['unlimited'])) {
            $parts[]='ریست ترافیک انجام شد؛ این کاربر حجم نامحدود دارد';
        } else {
            $parts[]='ریست ترافیک انجام شد؛ سهمیه قابل‌استفاده مجدد ثبت نشده';
        }
        if (isset($reset['usage_before_reset_gb'])) {
            $v=(float)$reset['usage_before_reset_gb'];
            $parts[]='مصرف از آخرین ریست: '.rtrim(rtrim(number_format($v,2,'.',''),'0'),'.').' گیگابایت';
        }
    }
    if($x->action_type==='create_swap') $parts[]='پروفایل پشتیبان ایجاد شد';
    $x->change_text=implode('؛ ',$parts);
    $x->report_changes=[];
    $fmt=function($value) {
        if ($value===null || $value==='') return 'ثبت نشده';
        if (is_bool($value)) return $value?'فعال':'غیرفعال';
        if (is_array($value)) return 'چند مقدار';
        return (string)$value;
    };
    $gb=function($v) {return (float)$v>0 ? rtrim(rtrim(number_format((float)$v,2,'.',''),'0'),'.').' گیگابایت' : 'نامحدود';};
    if ($x->action_type==='create_user') {
        $x->report_changes[]=['label'=>'حجم اولیه','before'=>null,'after'=>isset($x->details_data['limit_gb'])?$gb($x->details_data['limit_gb']):'ثبت نشده'];
    }
    if ($x->action_type==='create_user') {
        $x->report_changes[]=['label'=>'مدت اولیه بسته','before'=>null,'after'=>isset($x->details_data['duration_days'])?rtrim(rtrim(number_format((float)$x->details_data['duration_days'],2,'.',''),'0'),'.').' روز':'ثبت نشده'];
        $x->report_changes[]=['label'=>'تعداد نشست مجاز','before'=>null,'after'=>isset($x->details_data['sessions'])?(string)$x->details_data['sessions']:'ثبت نشده'];
    }
    if ($x->action_type==='delete_user') {
        $x->report_changes=[['label'=>'وضعیت کاربر','before'=>null,'after'=>'حذف شد']];
        continue;
    }
    $recordChanges=$x->details_data['changes'] ?? [];
    if ($x->action_type==='change_status') {
        foreach (['status','date_end','clearing'] as $field)
            if (isset($x->details_data[$field]) && is_array($x->details_data[$field]))
                $recordChanges[$field]=$x->details_data[$field];
    }
    foreach ($recordChanges as $key=>$c) {
        if (!is_array($c)) continue;
        $label=$c['label'] ?? (['date_end'=>'تاریخ پایان','status'=>'وضعیت','clearing'=>'تسویه'][$key] ?? $key);
        if (preg_match('/password|passwd|secret|رمز|پسورد/iu',(string)$key.' '.$label)) {
            $x->report_changes[]=['label'=>'رمز عبور','before'=>null,'after'=>'تغییر کرد'];continue;
        }
        $old=$fmt($c['before'] ?? null);$new=$fmt($c['after'] ?? null);
        if ($key==='limit') {$old=$gb($c['before'] ?? 0);$new=$gb($c['after'] ?? 0);}
        if ($key==='date_end') {
            $before=$c['before'] ?? null;$after=$c['after'] ?? null;
            if (is_numeric($before) && is_numeric($after) && (int)$before>0 && (int)$after>0) {
                $days=((int)$after-(int)$before)/86400;
                $x->report_changes[]=['label'=>'تغییر مدت بسته','before'=>null,'after'=>
                    ($days>0?'افزایش ':'کاهش ').rtrim(rtrim(number_format(abs($days),2,'.',''),'0'),'.').' روز'];
                if ($days==0) $x->report_changes[count($x->report_changes)-1]['after']='بدون تغییر مدت';
            }
        }
        if ($key==='date_end' || $key==='date_start') {
            $old=!empty($c['before'])?jDateTime::date('Y/m/d',(int)$c['before']):'ثبت نشده';
            $new=!empty($c['after'])?jDateTime::date('Y/m/d',(int)$c['after']):'ثبت نشده';
        }
        if ($key==='base_limit') continue;
        $x->report_changes[]=['label'=>$label,'before'=>$old,'after'=>$new];
    }
    if ($x->action_type==='reset_traffic') {
        $r=$x->details_data['reset'] ?? [];
        if (isset($r['usage_before_reset_gb'])) $x->report_changes[]=['label'=>'مصرف پیش از ریست','before'=>null,'after'=>rtrim(rtrim(number_format((float)$r['usage_before_reset_gb'],2,'.',''),'0'),'.').' گیگابایت'];
        $x->report_changes[]=['label'=>'حجم قابل استفاده پس از ریست','before'=>null,'after'=>!empty($r['unlimited'])?'نامحدود':(isset($r['available_after_reset_gb'])?$gb($r['available_after_reset_gb']):'ثبت نشده')];
    }
    if ($x->action_type==='create_swap') $x->report_changes[]=['label'=>'پروفایل پشتیبان','before'=>null,'after'=>'ایجاد شد'];

}
$title='گزارش تغییرات نمایندگان';$msg='گزارش تغییرات نمایندگان';
$smarty->assign('title',$title);$smarty->assign('msg',$msg);
$smarty->assign('agents',$agents);$smarty->assign('logs',$logs);
$smarty->assign('filter_agent',$agentId);
$smarty->assign('filter_from',date('Y-m-d',$from));$smarty->assign('filter_to',date('Y-m-d',$to));
$smarty->display('agent-reports.tpl');
