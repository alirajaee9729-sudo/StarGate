<?php
require_once __DIR__.'/lib/config.inc.php';
if ($users->isLoggedIn()) {
    Redirect::to('dashboard');
    exit;
}
$title=$brand['name'].' | '.$brand['title'];
$msg='ورود به سامانه';
$smarty->assign('title',$title);
$smarty->assign('msg',$msg);
$smarty->display('login.tpl');
