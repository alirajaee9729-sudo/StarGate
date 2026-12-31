<?php
require_once dirname(dirname(__FILE__)) . '/lib/config.inc.php';
$users->justUser();

function ovl_form_timestamp($value) {
    if (!is_scalar($value) || !ctype_digit((string)$value)) return null;
    $n=(int)$value;
    if ($n>=100000000000) $n=(int)floor($n/1000);
    return $n>=946684800 && $n<=4102444800 ? $n : null;
}
if(Input::exists()) {
    if (in_array(Input::get('rule'), ['add-customer','add-online-customer','add-radius-customer','add-recovery-customer','edit-customer'], true)) {
        $start=ovl_form_timestamp(Input::get('date_start1'));
        $end=ovl_form_timestamp(Input::get('date_end1'));
        if ($start===null || $end===null || $end<$start) {
            echo json_encode(['success'=>false,'error'=>true,'msg'=>'تاریخ شروع و پایان بسته را درست وارد کنید']);
            exit;
        }
    }

    $customer = new customer;
    // Representatives may only operate on customers they own.
    if ($users->isAgent()) {
        $rule = Input::get('rule');
        $targetRules = ['edit-customer','change_status','delete-customer','recovery-delete-customer','add-recovery-customer','delete-from-trash-customer','insert_offline_swap_profile','insert_online_swap_profile','delete-swap','change_swap_to_main','Rebuild_files','stop-customer','resume-customer','reset_traffice'];
        if (in_array($rule, $targetRules, true)) {
            $targetId = Input::get('id') ?: Input::get('cust_id') ?: Input::get('cid');
            if (!$targetId || !$users->ownsCustomer((int)$targetId)) {
                http_response_code(403);
                echo json_encode(['success'=>false,'error'=>true,'msg'=>'شما به این مشترک دسترسی ندارید']);
                die();
            }
        }
    }

    // Insert Customer ****************************************
    if(Input::get('rule') === 'add-customer') {
    
        $time = time();
        $data = [
            'profile_name'  => Input::get('profile_name1'),
            'customer_name' => Input::get('customer_name1'),
            'mobile'        => Input::get('mobile1'),
            'connect_way'   => Input::get('connect_way1'),
            'date_start'    => ovl_form_timestamp(Input::get('date_start1')),
            'date_end'      => ovl_form_timestamp(Input::get('date_end1')),
            'status'        => Input::get('status1'),
            'clearing'      => Input::get('clearing1'),
            'price'         => Input::get('price1'),
            'server'        => Input::get('server1'),
            'limit'         => Input::get('limit'),
            'onsession'     => Input::get('onsession'),
            'comment'       => Input::get('comment1'),
        ];

        $pw = $_POST['vpn_password'] ?? null;
        if (!is_string($pw) || $pw === '') {
            echo json_encode(['success'=>false,'error'=>true,'msg'=>'پسورد را وارد کنید']);
            exit;
        }
        $data['auth_password'] = $pw;
        if($data['limit'] == '0' || $data['limit'] == '' || $data['limit'] < 0)
            $data['limit'] = 0;
        if($data['onsession'] == '0' || $data['onsession'] == '' || $data['onsession'] < 0)
            $data['onsession'] = 1;
        
        // white  ReAgent **********************
        if(Input::get('reagent_id1') != '' && $customer->checkCustomerID((int)Input::get('reagent_id1'))) {
            
            $get_data_agent = $customer->getCustomerData();
            $data['reagent'] = $get_data_agent->id;
            if(!$customer->add_offline_customer($data)) {
                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => $customer->errors()->first('add_offline_customer'),
                ];
                echo json_encode($response);
                die();
            }
            $getID = $customer->getLastID();

             // **** بررسی شرط نبودن ای دی تکراری در فیلد اجنت
             if(!empty($get_data_agent->agent)) {
                $agent_field = explode(',', $get_data_agent->agent);
                $key = array_search($getID, $agent_field);
            }
            //***Update Agent field */
            if(!empty($get_data_agent->agent) && @$agent_field[$key] != $getID) {
                $data_agent['agent'] = $get_data_agent->agent . "," . $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ثبت شد که چندین نفر را معرفی کرده است',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت چندین معرف',
                ];
                echo json_encode($response);
                die();

            } else {
                $data_agent['agent'] = $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ثبت شد که نفر اول ایشان می باشد',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت تک معرف',
                ];
                echo json_encode($response);
                die();

            }
             

        //** Normal *** Without Reagent********** */
        } else {

            if($customer->add_offline_customer($data)) {
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ثبت شد',
                    'id' => $customer->getLastID(),
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }
        }

        

        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('add_offline_customer'),
        ];
        echo json_encode($response);
        die();
    
    //************** ADD Online Customer  ************************************************/
    } elseif (Input::get('rule') === 'add-online-customer') {
    
        $time = time();
        $data = [
            'profile_name'  => Input::get('profile_name1'),
            'customer_name' => Input::get('customer_name1'),
            'mobile'        => Input::get('mobile1'),
            'connect_way'   => Input::get('connect_way1'),
            'date_start'    => ovl_form_timestamp(Input::get('date_start1')),
            'date_end'      => ovl_form_timestamp(Input::get('date_end1')),
            'status'        => Input::get('status1'),
            'clearing'      => Input::get('clearing1'),
            'price'         => Input::get('price1'),
            'server'        => Input::get('server1'),
            'limit'         => Input::get('limit'),
            'onsession'     => Input::get('onsession'),
            'comment'       => Input::get('comment1'),
        ];

        $pw = $_POST['vpn_password'] ?? null;
        if (!is_string($pw) || $pw === '') {
            echo json_encode(['success'=>false,'error'=>true,'msg'=>'پسورد را وارد کنید']);
            exit;
        }
        $data['auth_password'] = $pw;
        if($data['limit'] == '0' || $data['limit'] == '' || $data['limit'] < 0)
            $data['limit'] = 0;
        if($data['onsession'] == '0' || $data['onsession'] == '' || $data['onsession'] < 0)
            $data['onsession'] = 1;

        // white  ReAgent **********************
        if(Input::get('reagent_id1') != '' && $customer->checkCustomerID((int)Input::get('reagent_id1'))) {
            
            $get_data_agent = $customer->getCustomerData();
            $data['reagent'] = $get_data_agent->id;
            //Add Online Customer
            if(!$customer->add_online_customer($data)) {
                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => $customer->errors()->first('add_online_customer'),
                ];
                echo json_encode($response);
                die();
            }
            $getID = $customer->getLastID();

            // **** بررسی شرط نبودن ای دی تکراری در فیلد اجنت
            if(!empty($get_data_agent->agent)) {
                $agent_field = explode(',', $get_data_agent->agent);
                $key = array_search($getID, $agent_field);
            }
            //***Update Agent field */
            if(!empty($get_data_agent->agent) && @$agent_field[$key] != $getID) {
                $data_agent['agent'] = $get_data_agent->agent . "," . $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'پروفایل آنلاین ایجاد شد.اطلاعات با موفقیت به همراه معرف ثبت شد که چندین نفر را معرفی کرده است',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت چندین معرف',
                ];
                echo json_encode($response);
                die();

            } else {
                $data_agent['agent'] = $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'پروفایل آنلاین ایجاد شد. اطلاعات با موفقیت به همراه معرف ثبت شد که نفر اول ایشان می باشد',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت تک معرف',
                ];
                echo json_encode($response);
                die();

            }
             

        //** Normal *** Without Reagent********** */
        } else {

            //Add Online Customer
            if(!$customer->add_online_customer($data)) {
                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => $customer->errors()->first('add_online_customer'),
                ];
                echo json_encode($response);
                die();
            }
            $getID = $customer->getLastID();

            
            $response = [
                'success' => true,
                'error' => false,
                'msg' => 'پروفایل آنلاین ایجاد و اطلاعات با موفقیت ثبت شد',
                'id' => $getID,
                'clearing' => $GLOBALS['translate'][$data['clearing']],
                'status' => $GLOBALS['translate'][$data['status']],
            ];
            echo json_encode($response);
            die();
            
        }

    
    //******Add Radius Customer User-pass Auth**************************************** */
    } elseif(Input::get('rule') === 'add-radius-customer') {

        $time = time();
        $data = [
            'profile_name'  => Input::get('profile_name1'),
            'customer_name' => Input::get('customer_name1'),
            'mobile'        => Input::get('mobile1'),
            'connect_way'   => Input::get('connect_way1'),
            'date_start'    => ovl_form_timestamp(Input::get('date_start1')),
            'date_end'      => ovl_form_timestamp(Input::get('date_end1')),
            'status'        => Input::get('status1'),
            'clearing'      => Input::get('clearing1'),
            'price'         => Input::get('price1'),
            'server'        => Input::get('server1'),
            'limit'         => Input::get('limit'),
            'onsession'     => Input::get('onsession'),
            'comment'       => Input::get('comment1'),
        ];

        $pw = $_POST['vpn_password'] ?? null;
        if (!is_string($pw) || $pw === '') {
            echo json_encode(['success'=>false,'error'=>true,'msg'=>'پسورد را وارد کنید']);
            exit;
        }
        $data['auth_password'] = $pw;
        if($data['limit'] == '0' || $data['limit'] == '' || $data['limit'] < 0)
            $data['limit'] = 0;
        if($data['onsession'] == '0' || $data['onsession'] == '' || $data['onsession'] < 0)
            $data['onsession'] = 1;

        // white  ReAgent **********************
        if(Input::get('reagent_id1') != '' && $customer->checkCustomerID((int)Input::get('reagent_id1'))) {
            
            $get_data_agent = $customer->getCustomerData();
            $data['reagent'] = $get_data_agent->id;
            if(!$customer->add_radius_customer($data)) {
                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => $customer->errors()->first('add_radius_customer'),
                ];
                echo json_encode($response);
                die();
            }
            $getID = $customer->getLastID();

             // **** بررسی شرط نبودن ای دی تکراری در فیلد اجنت
             if(!empty($get_data_agent->agent)) {
                $agent_field = explode(',', $get_data_agent->agent);
                $key = array_search($getID, $agent_field);
            }
            //***Update Agent field */
            if(!empty($get_data_agent->agent) && @$agent_field[$key] != $getID) {
                $data_agent['agent'] = $get_data_agent->agent . "," . $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ثبت شد که چندین نفر را معرفی کرده است',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت چندین معرف',
                ];
                echo json_encode($response);
                die();

            } else {
                $data_agent['agent'] = $getID;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ثبت شد که نفر اول ایشان می باشد',
                        'id' => $getID,
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت تک معرف',
                ];
                echo json_encode($response);
                die();

            }
             

        //** Normal *** Without Reagent********** */
        } else {

            if($customer->add_radius_customer($data)) {
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ثبت شد',
                    'id' => $customer->getLastID(),
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }
        }

        

        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('add_radius_customer'),
        ];
        echo json_encode($response);
        die();




    //************** Edit Customer  ************************************************/
    } elseif(Input::get('rule') === 'edit-customer') {
    
        $time = time();
        $id = Input::get('id');

        if(!$customer->checkCustomerID($id)){
            $response = [
                'success' => false,
                'error' => true,
                'msg' => 'چنین مشترکی برای ویرایش اطلاعات یافت نشد',
            ];
            echo json_encode($response);
            die();
        }
        $getOldDataCust = $customer->getCustomerData();
        $data = [
            //'profile_name'  => Input::get('profile_name1'),
            'customer_name' => Input::get('customer_name1'),
            'mobile'        => Input::get('mobile1'),
            'connect_way'   => Input::get('connect_way1'),
            'date_start'    => ovl_form_timestamp(Input::get('date_start1')),
            'date_end'      => ovl_form_timestamp(Input::get('date_end1')),
            'status'        => Input::get('status1'),
            'clearing'      => Input::get('clearing1'),
            'price'         => Input::get('price1'),
            //'server'        => Input::get('server1'),
            'limit'         => Input::get('limit'),
            'onsession'     => Input::get('onsession'),
            'comment'       => Input::get('comment1'),
            
        ];

        if (isset($_POST['vpn_password']) && is_string($_POST['vpn_password']) && $_POST['vpn_password'] !== '')
            $data['auth_password'] = $_POST['vpn_password'];
        //check Limit AND Session On
        if($data['onsession'] == '0' || $data['onsession'] == '' || $data['onsession'] < 0)
            $data['onsession'] = 1;
        if($data['limit'] == '' || $data['limit'] < 0) {
            $data['limit'] = 0;
        } elseif($getOldDataCust->base_limit == 0 && $data['limit'] != 0) {
            //Get data usage total
            $data['base_limit'] = $customer->getTotalUsageCustomer($getOldDataCust->id);
        }
        if($data['limit'] == 0 && $getOldDataCust->limit != 0) {
            $data['base_limit'] = 0;
        }  


        // white  ReAgent **********************
        if(Input::get('reagent_id1') != '' && $getOldDataCust->reagent != Input::get('reagent_id1') && $customer->checkCustomerID((int)Input::get('reagent_id1'))) {
            $get_data_agent = $customer->getCustomerData();
            
            // اگر مشترک از قبل معرف داشت و می خواهیم ویرایش کنیم، ای دی ایشان باید از فیلد ای جنت معرفی کننده نیز حذف شود
            if($getOldDataCust->reagent) {
                $customer->removeAgentID($getOldDataCust->reagent, $getOldDataCust->id);
            }
            $data['reagent'] = $get_data_agent->id;
            $customer->edit_customer($data, $id);
            // **** بررسی شرط نبودن ای دی تکراری در فیلد اجنت
            if(!empty($get_data_agent->agent)) {
                $agent_field = explode(',', $get_data_agent->agent);
                $key = array_search($id, $agent_field);
            }
            //***Update Agent field */
            if(!empty($get_data_agent->agent) && $agent_field[$key] != $id) {
                $data_agent['agent'] = $get_data_agent->agent . "," . $id;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ویرایش شد که چندین نفر را معرفی کرده است',
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت چندین معرف',
                ];
                echo json_encode($response);
                die();

            } else {
                $data_agent['agent'] = $id;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ویرایش شد که نفر اول ایشان می باشد',
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ویرایش اطلاعات با معرف اشکالی پیش آمد! قسمت تک معرف',
                ];
                echo json_encode($response);
                die();

            }
             

        //** Normal EDIT *** Without Reagent********** */
        } elseif(Input::get('reagent_id1') == '' && $getOldDataCust->reagent) {

            $customer->removeAgentID($getOldDataCust->reagent, $getOldDataCust->id);
            
            $data['reagent'] = null;
            if($customer->edit_customer($data, $id)){
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ویرایش شد',
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }  
        } else {
            if($customer->edit_customer($data, $id)){
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ویرایش شد',
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }  
        }

        $response = [
            'success' => false,
            'error' => true,
            'msg' => 'خطایی در بروزرسانی اطلاعات بوجود آمد',
        ];
        echo json_encode($response);
        die();

    //************** CHange Status  ************************************************/
    } elseif(Input::get('rule') === 'change_status') {
        $id             = Input::get('id');
        $status         = Input::get('status');
        $month          = Input::get('month');
        $clearing       = Input::get('clearing');
        $old_status     = Input::get('current_status');

        if($month != '') {
            $month = (int)$month;
        }
        if(($status == 'extension' && $month == '') && $old_status != 'extension') {
            $response = [
                'success' => false,
                'error' => true,
                'msg' => 'برای تمدید مقدار ماه را تعیین کنید',
            ];
            print_r(json_encode($response));
            die();
        }
        
        if($customer->update_status($id, $status,$month, $clearing)) {
            $custData = $customer->checkCustomerID($id);
            $custData = $customer->getCustomerData();
            $response = [
                'success' => true,
                'error' => false,
                'msg' => 'اطلاعات با موفقیت ثبت شد',
                'clearing' => $GLOBALS['translate'][$clearing],
                'status' => $GLOBALS['translate'][$status],
                'dateEnd' => jDateTime::date('Y/m/d', $custData->date_end),
            ];
            print_r(json_encode($response));
            die();
        }
        
        $response = [
            'success' => false,
            'error' => true,
            'msg' => 'در ارتباط با پایکاه داده مشکلی پیش آمد!!!',
            'msg3' => $id,
            'msg4' => $status,
            'msg5' => $month,
        ];

        print_r(json_encode($response));
        die();

    //************** Delete Customer Move to trash  ************************************************/
    } elseif(Input::get('rule') === 'delete-customer') {
        $id     = Input::get('id');
        if($customer->revokeMainClientFromServer($id)) {
            $response = [
                'success' => true,
                'error' => false,
                'msg' => 'مشترک با موفقیت از تمامی سرورها حذف شد',
            ];
            print_r(json_encode($response));
            die();
        }
        
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('revoke_customer'),
        ];

        print_r(json_encode($response));
        die();

    //************** Recovery delete customer  ************************************************/
    } elseif(Input::get('rule') === 'recovery-delete-customer') {
        $id     = Input::get('id');
        $data = ['trash' => 'no'];
        if($customer->edit_customer($data, $id)) {
            $response = [
                'success' => true,
                'error' => false,
                'msg' => 'مشترک با موفقیت بازیابی شد',
            ];
            print_r(json_encode($response));
            die();
        }
        
        $response = [
            'success' => false,
            'error' => true,
            'msg' => 'در ارتباط با پایکاه داده مشکلی پیش آمد!!!',
        ];

        print_r(json_encode($response));
        die();

    //*****************Add Recover Customer************ */    
    } elseif(Input::get('rule') === 'add-recovery-customer') {
    
        $time = time();
        $id = Input::get('cust_id');
        if(!$customer->checkCustomerID($id)){
            $response = [
                'success' => false,
                'error' => true,
                'msg' => 'چنین مشترکی برای ویرایش اطلاعات یافت نشد',
            ];
            echo json_encode($response);
            die();
        }
        $getOldDataCust = $customer->getCustomerData();
        $data = [
            'profile_name'  => Input::get('profile_name1'),
            'customer_name' => Input::get('customer_name1'),
            'mobile'        => Input::get('mobile1'),
            'connect_way'   => Input::get('connect_way1'),
            'date_start'    => ovl_form_timestamp(Input::get('date_start1')),
            'date_end'      => ovl_form_timestamp(Input::get('date_end1')),
            'status'        => Input::get('status1'),
            'clearing'      => Input::get('clearing1'),
            'price'         => Input::get('price1'),
            'server'        => Input::get('server1'),
            'limit'         => Input::get('limit'),
            'onsession'     => Input::get('onsession'),
            'comment'       => Input::get('comment1'),
            'date_create'   => $time,
        ];

        $pw = $_POST['vpn_password'] ?? null;
        if (!is_string($pw) || $pw === '') {
            echo json_encode(['success'=>false,'error'=>true,'msg'=>'پسورد را وارد کنید']);
            exit;
        }
        $data['auth_password'] = $pw;
        if($data['limit'] == '0' || $data['limit'] == '' || $data['limit'] < 0)
            $data['limit'] = 0;
        if($data['onsession'] == '0' || $data['onsession'] == '' || $data['onsession'] < 0)
            $data['onsession'] = 1;

        // white  ReAgent **********************
        if(Input::get('reagent_id1') != '' && $getOldDataCust->reagent != Input::get('reagent_id1') && $customer->checkCustomerID((int)Input::get('reagent_id1'))) {
            $get_data_agent = $customer->getCustomerData();
            
            // اگر مشترک از قبل معرف داشت و می خواهیم ویرایش کنیم، ای دی ایشان باید از فیلد ای جنت معرفی کننده نیز حذف شود
            if($getOldDataCust->reagent) {
                $customer->removeAgentID($getOldDataCust->reagent, $getOldDataCust->id);
            }
            $data['reagent'] = $get_data_agent->id;
            
            if(!$customer->RecoveryOnlineCustomer($data, $id)) {
                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => $customer->errors()->first('RecoveryOnlineCustomer'),
                ];
                echo json_encode($response);
                die();
            }

            // **** بررسی شرط نبودن ای دی تکراری در فیلد اجنت
            if(!empty($get_data_agent->agent)) {
                $agent_field = explode(',', $get_data_agent->agent);
                $key = array_search($id, $agent_field);
            }
            
            //***Update Agent field ******************************************************/
            if(!empty($get_data_agent->agent) && $agent_field[$key] != $id) {
                $data_agent['agent'] = $get_data_agent->agent . "," . $id;

                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ویرایش شد که چندین نفر را معرفی کرده است',
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ثبت اطلاعات با معرف اشکالی پیش آمد! قسمت چندین معرف',
                ];
                echo json_encode($response);
                die();

            } else {
                $data_agent['agent'] = $id;
                if($customer->edit_customer($data_agent, $get_data_agent->id)) {
                    $response = [
                        'success' => true,
                        'error' => false,
                        'msg' => 'اطلاعات با موفقیت به همراه معرف ویرایش شد که نفر اول ایشان می باشد',
                        'clearing' => $GLOBALS['translate'][$data['clearing']],
                        'status' => $GLOBALS['translate'][$data['status']],
                    ];
                    echo json_encode($response);
                    die();
                }

                $response = [
                    'success' => false,
                    'error' => true,
                    'msg' => 'در ویرایش اطلاعات با معرف اشکالی پیش آمد! قسمت تک معرف',
                ];
                echo json_encode($response);
                die();

            }
             

        //** Normal EDIT *** Without Reagent********** */
        } elseif(Input::get('reagent_id1') == '' && $getOldDataCust->reagent) {

            $customer->removeAgentID($getOldDataCust->reagent, $getOldDataCust->id);
            
            $data['reagent'] = null;
            if($customer->RecoveryOnlineCustomer($data, $id)){   //*****  added */
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ویرایش شد',
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }
            $response = [
                'success' => false,
                'error' => true,
                'msg' => $customer->errors()->first('RecoveryOnlineCustomer'),
            ];
            echo json_encode($response);
            die();


        } else {
            if($customer->RecoveryOnlineCustomer($data, $id)){        //********Added  */
                $response = [
                    'success' => true,
                    'error' => false,
                    'msg' => 'اطلاعات با موفقیت ویرایش شد',
                    'clearing' => $GLOBALS['translate'][$data['clearing']],
                    'status' => $GLOBALS['translate'][$data['status']],
                ];
                echo json_encode($response);
                die();
            }
            $response = [
                'success' => false,
                'error' => true,
                'msg' => $customer->errors()->first('RecoveryOnlineCustomer'),
            ];
            echo json_encode($response);
            die();

        }

     //************** Delete Customer For Database  ************************************************/
    } elseif(Input::get('rule') === 'delete-from-trash-customer') {
        $id     = Input::get('id');
        if($customer->delete_customer($id)) {
            $response = [
                'success' => true,
                'error' => false,
                'msg' => 'مشترک بصورت کلی حذف شد و قابل بازیابی نیست',
            ];
            print_r(json_encode($response));
            die();
        }
        
        $response = [
            'success' => false,
            'error' => true,
            'msg' => 'در ارتباط با پایکاه داده مشکلی پیش آمد!!!',
        ];

        print_r(json_encode($response));
        die();


    } elseif(Input::get('rule') === 'insert_offline_swap_profile') {
        $data['profile_name']  = Input::get('profile_name_offline');
        $data['server']        = Input::get('server');
        $data['customer_id']  = Input::get('cust_id');

        if($customer->insertOfflineSwapProfile($data)) {
            $response = [
                'success' => true,
                'error' => false,
                'id' => $customer->getLastID(),
                'msg' => 'پروفایل پشتیبان به صورت آفلاین با موفقیت ثبت شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('insertOfflineSwapProfile'),
        ];

        print_r(json_encode($response));
        die();
    
    } elseif(Input::get('rule') === 'insert_online_swap_profile') {
        $data['server']        = Input::get('server');
        $data['customer_id']  = Input::get('cust_id');
        $customer->checkCustomerID($data['customer_id']);
        $cust_data = $customer->getCustomerData();
        $data['date_create'] = time();
        $data['profile_name'] = $cust_data->profile_name . "-swap-" . substr($data['date_create'],6,4);
        $data['user_id'] = $GLOBALS['userData']->id;
        
        if($customer->insertOnlineSwapProfile($data)) {
            $response = [
                'success'       => true,
                'error'         => false,
                'swap_id'       => $customer->getLastID(),
                'profile_name'  => $data['profile_name'],
                'file_list'     => $customer->getFilesList(),
                'msg'           => 'فایل پشتیبان به صورت آنلاین با موفقیت ثبت شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('insertOnlineSwapProfile'),
        ];

        print_r(json_encode($response));
        die();

        
    //*************Delete Swap Account ************************************************** */
    } elseif(Input::get('rule') === 'delete-swap') {
        $data['swap_id'] = Input::get('sid');
        $data['cust_id'] = Input::get('cust_id');

        if($customer->RemoveSwapByID($data['cust_id'], $data['swap_id'])) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'فایل پشتیبان موفقیت حذف شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('RemoveSwapByID'),
        ];

        print_r(json_encode($response));
        die();

    } elseif(Input::get('rule') === 'change_swap_to_main') {
        $data['swap_id'] = Input::get('sid');
        $data['cust_id'] = Input::get('cid');

        if($customer->changeSwapToMain($data['cust_id'], $data['swap_id'])) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'فایل پشتیبان با موفقیت جایگزین فایل اصلی شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('changeSwapToMain'),
        ];

        print_r(json_encode($response));
        die();


    } elseif(Input::get('rule') === 'Rebuild_files') {
        $cid = Input::get('cid');
        if($customer->RebuildOvpnWhiteTunFile($cid)) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'فایل ها با موفقیت مجدد ساخته شده و بروزرسانی شدند',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('RebuildOvpnWhiteTunFile'),
        ];

        print_r(json_encode($response));
        die();

    //********************Stop Customer******************************************** */
    } elseif(Input::get('rule') === 'stop-customer') {
        $cid = Input::get('id');
        if($customer->stopCustomer($cid)) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'تمام سرورهای مشترک با موفقیت مسدود شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('stopCustomer'),
        ];

        print_r(json_encode($response));
        die();

    //**************************Resume block Customer************************ */
    } elseif(Input::get('rule') === 'resume-customer') {
        $cid = Input::get('id');
        if($customer->ResumeCustomer($cid)) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'تمام سرورهای مشترک با موفقیت آزاد شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('ResumeCustomer'),
        ];

        print_r(json_encode($response));
        die();

    //*********************************END************************ */
    
    //**************************Reset trafic************************ */
    } elseif(Input::get('rule') === 'reset_traffice') {
        $cid = Input::get('cid');
        if($customer->ResetTraffic($cid)) {
            $response = [
                'success'       => true,
                'error'         => false,
                'msg'           => 'ترافیک مشترک با موفقیت ریست شد',
            ];
            print_r(json_encode($response));
            die();
        }
        $response = [
            'success' => false,
            'error' => true,
            'msg' => $customer->errors()->first('ResetTraffic'),
        ];

        print_r(json_encode($response));
        die();

    }else {
        $response = [
            'success' => false,
            'error' => true,
            'msg' => 'این رول موجود نمی باشد',
        ];
        print_r(json_encode($response));
        die();
    }



}

$response = [
    'success' => false,
    'error' => true,
    'msg' => 'هیچ اطلاعاتی از طریق پست دریافت نشد',
];
print_r(json_encode($response));
die();


?>