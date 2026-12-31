(function(){
    $("#profile_name").focus();

    $("#profile_name").on('keyup', function(event) {
        var arregex = /^[a-zA-Z0-9_\-]*$/;
        if (!arregex.test(event.key)) {
            $('#profile_name').val("");
        }
    });

    function isNumber(value) {
        return !isNaN(parseFloat(value)) && isFinite(value);
    }

    /* $("#profile_name").on('keyup', function(event) {
        var arregex = /^[a-zA-Z0-9_ ]*$/;
        var key = e.which || e.keyCode; // keyCode detection
        var ctrl = e.ctrlKey ? e.ctrlKey : ((key === 17) ? true : false); // ctrl detection

        if (!arregex.test(event.key)) {
            if(key != 86 && !ctrl || key != 67 && !ctrl) {
                $('#profile_name').val("");
            }
            
        }
    });
 */



    $("#start_edit").on('click', function(){
        $("#customer_name").prop('disabled', false);
        $("#mobile").prop('disabled', false);
        $("#vpn_password").prop('disabled', false);
        $("#connect_way").prop('disabled', false);
        $("#date_start").prop('disabled', false);
        $("#date_end").prop('disabled', false);
        $("#status").prop('disabled', false);
        $("#clearing").prop('disabled', false);
        $("#price").prop('disabled', false);
        //$("#server").prop('disabled', false);
        $("#limit").prop('disabled', false);
        $("#onsession").prop('disabled', false);
        $("#comment").prop('disabled', false);
        $("#reagent").prop('disabled', false);
        $('#ovl-wg-server-selection input[name="wg_servers[]"]').prop('disabled', false);
        $("#edituser").prop('disabled', false);

        $("#profile_name").focus();
        return false;
    });
    

    // Automatically provision the selected WireGuard profiles when an existing customer edit page opens.
    var wgSelectionRoot = document.getElementById('ovl-wg-server-selection');
    if (wgSelectionRoot) {
        var wgCidField = document.getElementById('cid');
        var wgSelectedOnLoad = $('#ovl-wg-server-selection input[name="wg_servers[]"]:checked').map(function(){ return this.value; }).get();
        if (wgCidField && Number(wgCidField.value) > 0) {
            fetch('ajax/wireguard.ajax.php', {method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','X-Requested-With':'XMLHttpRequest'},body:JSON.stringify({action:'list',cid:Number(wgCidField.value)})})
              .then(function(r){return r.json();})
              .then(function(wg){if(!wg.ok) console.warn('WireGuard auto-provision did not complete:', wg.error || 'unknown');})
              .catch(function(err){console.warn('WireGuard auto-provision request failed:', err);});
        }
    }

    $('#mobile').keyup(function() {
		if($(this).val().length >= 11) {
			$('#connect_way').focus();
		}

	});


    $(document).on('click', '.sf-copy-profile-url', function() {
        var url = new URL($(this).attr('data-profile-url'), window.location.href).href;
        var button = $(this);
        function copied() {
            button.attr('title', 'آدرس کپی شد');
            $.notify('آدرس پروفایل کاربر کپی شد', 'success');
        }
        function fallbackCopy() {
            var field = $('<textarea>').val(url).css({position:'fixed',opacity:0,left:'-9999px'}).appendTo('body');
            field[0].focus(); field[0].select();
            var ok = document.execCommand('copy');
            field.remove();
            if (ok) copied(); else $.notify('کپی آدرس انجام نشد', 'error');
        }
        if (navigator.clipboard && window.isSecureContext) {
            navigator.clipboard.writeText(url).then(copied).catch(fallbackCopy);
        } else {
            fallbackCopy();
        }
    });

    $('form.form-add-customer').on('submit', function(event){
        event.preventDefault(); 
        var profile_name    = $("#profile_name").val(),
            customer_name   = $("#customer_name").val(),
            mobile          = $("#mobile").val(),
            connect_way     = $("#connect_way").val(),
            date_start      = $(".unix-date-start").val(),
            date_end        = $(".unix-date-end").val(),
            status          = $("#status").val(),
            clearing        = $("#clearing").val(),
            price           = $("#price").val(),
            server          = $("#server").val(),
            limit_v         = $("#limit").val(),
            onsession_v     = $("#onsession").val(),
            reagent_id      = $("#reagent_id").val(),
            comment         = $("#comment").val(),
            btn_sub_text    = $(".btn-sub-form").text();
        let check_mobile = ['091', '099', '090', '093' ,'092'];

        if(($("#date_start").val() != '' && date_start == '') || ($("#date_end").val() != '' && date_end == '')) {
            $.notify('حتما تاریخ شروع یا پایان را در تقویم انتخاب و روی آن کلیک کنید', 'warn');
            return false;
        }
        
        if(mobile == '' || profile_name == '' || date_start == '' || date_end == '' || clearing == '' || server == '') {
            $.notify('فیلدهای ضروری باید پر شوند', 'warn');
            return false;
        }

        if(mobile.length != 11) {
            $.notify('شماره تماس باید 11 رقم باشد', 'warn');
            return false;
        }

        if($.inArray(mobile.slice(0, 3), check_mobile) < 0) {
            $.notify('شماره موبایل صحیح نمی باشد', 'warn');
            return false;
        }

        if($("#reagent").val() != '' && reagent_id == '') {
            $.notify('معرفی که وارد کرده اید، اشتباه می باشد', 'error');
            return false;
        }

        if($("#reagent").val() == '' && reagent_id != '') {
            $("#reagent_id").val('');
        }
        if(limit_v == '') {
            limit_v = 0;
        }
        if(onsession_v == '') {
            onsession_v = 1;
        }
        if(!isNumber(limit_v) || !isNumber(onsession_v) || limit_v < 0 || onsession_v < 0) {
            $.notify('میزان حجم یا تعداد کاربران باید به صورت عددی باشد!', 'error');
            return false;
        }

        
        var selectedWGServers = $('#ovl-wg-server-selection input[name="wg_servers[]"]:checked').map(function(){ return this.value; }).get();
        var rule_type = 'add-radius-customer';

        $(".btn-sub-form").text('صبر  ');
        $(".btn-sub-form").append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(".btn-sub-form").attr('disabled', 'disabled');


        $.ajax({
            url: 'ajax/main.ajax.php',
            type: 'post',
            dataType: 'json',
            data: {profile_name1: profile_name, vpn_password: $("#vpn_password").val(), customer_name1: customer_name, mobile1: mobile, connect_way1: connect_way, date_start1: date_start, date_end1: date_end, status1: status, clearing1: clearing, price1: price, server1: server, limit: limit_v, onsession: onsession_v, comment1: comment, reagent_id1: reagent_id, rule: rule_type},
            success: function(data) {
                //console.log(data);
                if(data.success) {
                    if (Array.isArray(selectedWGServers)) {
                        fetch('ajax/wireguard.ajax.php', {method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','X-Requested-With':'XMLHttpRequest'},body:JSON.stringify({action:'auto_create',cid:Number(data.id),servers:selectedWGServers})})
                          .then(function(r){return r.json();}).then(function(wg){if(!wg.ok)$.notify('کاربر ثبت شد، اما ساخت خودکار WireGuard کامل نشد. در صفحه کاربر دوباره بررسی می‌شود.','warn');})
                          .catch(function(){ $.notify('کاربر ثبت شد؛ ساخت پروفایل WireGuard در بازکردن صفحه کاربر تکمیل می‌شود.','warn'); });
                    }
                    $(".btn-sub-form").prop('disabled', false);
                    $(".btn-sub-form").text(btn_sub_text);
                    $(".spinner-grow spinner-grow-sm").remove();
                    
                    var profile_url = 'customerfile?action=downonefile&cid=' + data.id * 6560 + '&type=main';
                    var btn_down = '<td><div class="sf-new-profile-actions"><a href="' + profile_url + '" class="btn btn-primary" target="_blank" rel="noopener">مشاهده پروفایل کاربر</a><button type="button" class="btn btn-outline-info sf-copy-profile-url" data-profile-url="' + profile_url + '" title="کپی آدرس پروفایل" aria-label="کپی آدرس پروفایل"><i class="bi bi-clipboard"></i></button></div></td>';
                    
                    var lastTr = $("#list-customer tbody"),
                        newTr = '<tr><th scope="row">' + data.id + '</th><td><a class="link-success" href="adduser?action=edit&cid=' + data.id + '" target="_blank">' + customer_name + '</a></td><td>' + mobile + '</td><td>' + $("#date_end").val() + '</td><td>' + server + '</td><td>' + data.status + '</td><td>'  + data.clearing + '</td>' + btn_down + '</tr>';

                    lastTr.append(newTr);
                    $("#list-customer").show();

                    $.notify(data.msg, 'success'); 
                    $('.form-add-customer').trigger("reset");
                    $("#reagent_id").val('');
                    $(".unix-date-start").val(''),
                    $(".unix-date-end").val(''),
                    $('#profile_name').focus();
                } else {
                    $.notify(data.msg, 'error');
                    $(".btn-sub-form").prop('disabled', false);
                    $(".btn-sub-form").text(btn_sub_text);
                    $(".spinner-grow spinner-grow-sm").remove();
                }
                
            },
			error: function(xhr, status, error) {
                    var detail = 'خطای ارتباط با سرور (HTTP ' + xhr.status + ')';
                    if (xhr.responseJSON && xhr.responseJSON.msg) detail += ': ' + xhr.responseJSON.msg;
                    else if (xhr.responseText) detail += '؛ پاسخ نامعتبر از سرور دریافت شد';
                    $.notify(detail, 'error');
                    console.error('Customer create AJAX failure:', status, error, xhr.responseText);
                    $(".btn-sub-form").prop('disabled', false);
                    $(".btn-sub-form").text(btn_sub_text);
                    $(".spinner-grow spinner-grow-sm").remove();
			}
        });

        return false;

    }); // End oF Add CUstomer***************************************


    $('form.form-recovery-customer').on('submit', function(event){
        event.preventDefault(); 
        var profile_name    = $("#profile_name").val(),
            customer_name   = $("#customer_name").val(),
            mobile          = $("#mobile").val(),
            connect_way     = $("#connect_way").val(),
            date_start      = $(".unix-date-start").val(),
            date_end        = $(".unix-date-end").val(),
            status          = $("#status").val(),
            clearing        = $("#clearing").val(),
            price           = $("#price").val(),
            server          = $("#server").val(),
            limit_v         = $("#limit").val(),
            onsession_v     = $("#onsession").val(),
            reagent_id      = $("#reagent_id").val(),
            comment         = $("#comment").val(),
            cid             = $("#cid").val(),
            btn_sub_text    = $(".btn-sub-form").text();
        let check_mobile = ['091', '099', '090', '093' ,'092'];

        if(($("#date_start").val() != '' && date_start == '') || ($("#date_end").val() != '' && date_end == '')) {
            $.notify('حتما تاریخ شروع یا پایان را در تقویم انتخاب و روی آن کلیک کنید', 'warn');
            return false;
        }
        
        if(mobile == '' || profile_name == '' || date_start == '' || date_end == '' || clearing == '' || server == '') {
            $.notify('فیلدهای ضروری باید پر شوند', 'warn');
            return false;
        }

        if(mobile.length != 11) {
            $.notify('شماره تماس باید 11 رقم باشد', 'warn');
            return false;
        }

        if($.inArray(mobile.slice(0, 3), check_mobile) < 0) {
            $.notify('شماره موبایل صحیح نمی باشد', 'warn');
            return false;
        }

        if($("#reagent").val() != '' && reagent_id == '') {
            $.notify('معرفی که وارد کرده اید، اشتباه می باشد', 'error');
            return false;
        }

        if($("#reagent").val() == '' && reagent_id != '') {
            $("#reagent_id").val('');
        }
        if(limit_v == '') {
            limit_v = 0;
        }
        if(onsession_v == '') {
            onsession_v = 1;
        }
        if(!isNumber(limit_v) || !isNumber(onsession_v) || limit_v < 0 || onsession_v < 0) {
            $.notify('میزان حجم یا تعداد کاربران باید به صورت عددی باشد!', 'error');
            return false;
        }
        
        $(".btn-sub-form").text('صبر  ');
        $(".btn-sub-form").append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(".btn-sub-form").attr('disabled', 'disabled');


        $.ajax({
            url: 'ajax/main.ajax.php',
            type: 'post',
            dataType: 'json',
            data: {cust_id: cid, profile_name1: profile_name, vpn_password: $("#vpn_password").val(), customer_name1: customer_name, mobile1: mobile, connect_way1: connect_way, date_start1: date_start, date_end1: date_end, status1: status, clearing1: clearing, price1: price, server1: server, limit: limit_v, onsession: onsession_v, comment1: comment, reagent_id1: reagent_id, rule: "add-recovery-customer"},
            success: function(data) {
                //console.log(data);
                if(data.success) {
                    $(".btn-sub-form").prop('disabled', false);
                    $(".btn-sub-form").text(btn_sub_text);
                    $(".spinner-grow spinner-grow-sm").remove();
                    
                    var btn_down = '<td><a href="customerfile?action=downonefile&cid=' + cid * 6560 + '&type=main" class="btn btn-primary" target="_blank">دانلود</a></td>';
                    
                    var lastTr = $("#list-customer tbody"),
                        newTr = '<tr><th scope="row">' + cid + '</th><td><a class="link-success" href="adduser?action=edit&cid=' + cid + '" target="_blank">' + customer_name + '</a></td><td>' + mobile + '</td><td>' + $("#date_end").val() + '</td><td>' + server + '</td><td>' + data.status + '</td><td>'  + data.clearing + '</td>' + btn_down + '</tr>';

                    lastTr.append(newTr);

                    $.notify(data.msg, 'success'); 
                    $('#profile_name').focus();
                } else {
                    $.notify(data.msg, 'error');
                    $(".btn-sub-form").prop('disabled', false);
                    $(".btn-sub-form").text(btn_sub_text);
                    $(".spinner-grow spinner-grow-sm").remove();
                }
                
            },
			error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد');
                $(".btn-sub-form").prop('disabled', false);
                $(".btn-sub-form").text(btn_sub_text);
                $(".spinner-grow spinner-grow-sm").remove();
				
			}
        });

        return false;

    });





    //*******************EDIT CUstomer************************************* */
    //****************************************************************************** */
    $('form.form-edit-customer').on('submit', function(event){
        event.preventDefault();
        var cid             = $("#cid").val(),
            //profile_name    = $("#profile_name").val(),
            customer_name   = $("#customer_name").val(),
            mobile          = $("#mobile").val(),
            connect_way     = $("#connect_way").val(),
            date_start      = $(".unix-date-start").val(),
            date_end        = $(".unix-date-end").val(),
            status          = $("#status").val(),
            clearing        = $("#clearing").val(),
            price           = $("#price").val(),
            server          = $("#server").val(),
            limit_v         = $("#limit").val(),
            onsession_v     = $("#onsession").val(),
            reagent_id      = $("#reagent_id").val(),
            comment         = $("#comment").val();
        let check_mobile = ['091', '099', '090', '093' ,'092'];
        
        if(mobile == '' || date_start == '' || date_end == '' || clearing == '') {
            $.notify('فیلدهای ضروری باید پر شوند', 'warn');
            return false;
        }

        if(mobile.length != 11) {
            $.notify('شماره تماس باید 11 رقم باشد', 'warn');
            return false;
        }

        if($.inArray(mobile.slice(0, 3), check_mobile) < 0) {
            $.notify('شماره موبایل صحیح نمی باشد', 'warn');
            return false;
        }
        if(reagent_id == cid){
            $.notify('شخص نمی تواند معرف خودش باشد!', 'error');
            return false;
        }
        if(limit_v == '') {
            limit_v = 0;
        }
        if(onsession_v == '') {
            onsession_v = 1;
        }
        if(!isNumber(limit_v) || !isNumber(onsession_v) || limit_v < 0 || onsession_v < 0) {
            $.notify('میزان حجم یا تعداد کاربران باید به صورت عددی باشد!', 'error');
            return false;
        }
        var selectedWGServers = $('#ovl-wg-server-selection input[name="wg_servers[]"]:checked').map(function(){ return this.value; }).get();
        $(".btn-sub-form").prop('disabled', true);
        $.ajax({
            url: 'ajax/main.ajax.php',
            type: 'post',
            dataType: 'json',
            data: {id: cid, vpn_password: $("#vpn_password").val(), customer_name1: customer_name, mobile1: mobile, connect_way1: connect_way, date_start1: date_start, date_end1: date_end, status1: status, clearing1: clearing, price1: price, limit: limit_v, onsession: onsession_v, comment1: comment, reagent_id1: reagent_id, rule: 'edit-customer'},
            success: function(data) {
                //console.log(data);
                if(data.success) {
                    fetch('ajax/wireguard.ajax.php', {method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','X-Requested-With':'XMLHttpRequest'},body:JSON.stringify({action:'auto_create',cid:Number(cid),servers:selectedWGServers})})
                      .then(function(r){return r.json();})
                      .then(function(wg){if(!wg.ok)$.notify('ویرایش اطلاعات ثبت شد؛ ذخیره انتخاب سرورهای WireGuard ناموفق بود. دوباره تلاش کنید.','warn');else $.notify('انتخاب سرورهای WireGuard نیز ذخیره شد.','success');})
                      .catch(function(){$.notify('ویرایش ثبت شد؛ ذخیره انتخاب سرورهای WireGuard انجام نشد.','warn');})
                      .finally(function(){$(".btn-sub-form").prop('disabled', false);});
                    //var lastTr = $("#list-customer tbody"),
                    //    newTr = '<tr><th scope="row">' + cid + '</th><td>' + customer_name + '</td><td>' + mobile + '</td><td>' + $("#date_end").val() + '</td><td>' + server + '</td><td>' + data.status + '</td><td>'  + data.clearing + '</td></tr>';

                    //lastTr.append(newTr);

                    $.notify(data.msg, 'success');
                    $('#customer_name').focus();
                } else {
                    $.notify(data.msg, 'error');
                    $(".btn-sub-form").prop('disabled', false);
                }
                
            },
			error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد');
				
			}
        });

        return false;

    });
    


    $('#change_swap_create_type').change(function() {
        if($(this).is(':checked')) {
          $(".offline-swap-form").css('display', '');
          $(".online-swap-form").css('display', 'none');
          //console.log('check');
          
        } else {
          $(".offline-swap-form").css('display', 'none');
          $(".online-swap-form").css('display', '');
        }
    });


    $('#offline_btn').on('click', function(event) {
        var profile_name_swap_offline = $("#profile_name_swap_offline").val(),
            server_swap_offline = $("#server_swap_offline").val(),
            cid = $("#cid").val(),
            btn_text = $(this).text();

        if(profile_name_swap_offline == '' || server_swap_offline == '') {
            $.notify('فیلدها رو کامل کنید', 'error');
            return false;
        }

        $(this).text('صبر  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "insert_offline_swap_profile", cust_id: cid ,profile_name_offline: profile_name_swap_offline, server: server_swap_offline},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');

                    $("#offline_btn").prop('disabled', false);
                    $("#offline_btn").text(btn_text);
                    $("#offline_btn .spinner-grow").remove();

                    var cid_for_view_file = cid * 6560;
                    var lastTr = $("#list-swap-server-customer tbody"),
                        newTr = '<tr><th scope="row">' + response.id + '</th><td>' + profile_name_swap_offline + '</td><td><a class="btn btn-outline-secondary" onclick="alert(\' برای تبدیل صفحه را مجددا بارگذاری و رفرش کنید \')">تبدیل</a></td><td>' + server_swap_offline + '</td><td><a class="btn btn-info" href="customerfile?action=downonefile&cid=' + cid_for_view_file + '&type=swap&swapid=' + response.id + '" target="_blank">دانلود</a></td><th class="trash"><a href="" data="' + response.id + '" class="bi bi bi-trash delete-swap"></a></th></tr>';
                    lastTr.append(newTr);
                    $('.form_swap_profile').trigger("reset");
                    $("#profile_name_swap_offline").focus();
                } else {
                    $.notify(response.msg, 'error');
                    $("#offline_btn").prop('disabled', false);
                    $("#offline_btn").text(btn_text);
                    $("#offline_btn .spinner-grow").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد');
                $("#offline_btn").prop('disabled', false);
                $("#offline_btn").text(btn_text);
                $("#offline_btn .spinner-grow").remove();
				
			}
        });

        event.preventDefault();
        return false;
    });


    $('#online_btn').on('click', function(event) {
        var server_swap_online = $("#server_swap_online").val(),
            cid = $("#cid").val(),
            btn_text = $(this).text();
        if(server_swap_online == '' || cid == '') {
            $.notify('فیلدها رو کامل کنید', 'error');
            return false;
        }
        $(this).text('صبر...  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "insert_online_swap_profile", cust_id: cid , server: server_swap_online},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $("#online_btn").prop('disabled', false);
                    $("#online_btn").text(btn_text);
                    $("#online_btn .spinner-grow").remove();
                    var cid_for_view_file = cid * 6560;
                    //console.log(response.file_list);
                    var lastTr = $("#list-swap-server-customer tbody"),
                        newTr = '<tr><th scope="row">' + response.swap_id + '</th><td>' + response.profile_name  + '</td><td><a class="btn btn-outline-secondary" onclick="alert(\' برای تبدیل صفحه را مجددا بارگذاری و رفرش کنید \')">تبدیل</a></td><td>' + server_swap_online + '</td><td><a class="btn btn-info" href="customerfile?action=downonefile&cid=' + cid_for_view_file + '&type=swap&swapid=' + response.swap_id + '" target="_blank">دانلود</a></td><th class="trash"><a href="" data="' + response.swap_id + '" class="bi bi bi-trash delete-swap"></a></th></tr>';
                    lastTr.append(newTr);
                    $('.form_swap_profile').trigger("reset");
                    $("#server_swap_online").focus(); 
                } else {
                    $.notify(response.msg, 'error');
                    $("#online_btn").prop('disabled', false);
                    $("#online_btn").text(btn_text);
                    $("#online_btn .spinner-grow").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد');
                $("#online_btn").prop('disabled', false);
                $("#online_btn").text(btn_text);
                $("#online_btn .spinner-grow").remove();
				
			}
        });

        event.preventDefault();
        return false;
    });
   

    $('.delete-swap').on('click', function() {
        let swap_id = $(this).attr('data'),
            cid     = $("#cid").val();
        $('#swap_id').val(swap_id);
        $("#DeleteSwapModel").modal('show');
        return false;
    });


    



    $('#deleteSwapBtn').on('click', function() {
        let cid = $('#cid').val(),
            swap_id = $('#swap_id').val();

        //console.log('get1');
        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "delete-swap", sid: swap_id, cust_id: cid},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $('#swap_id').val('');
                    $("#DeleteSwapModel").modal('hide');
                    $("#swap_" + swap_id).fadeOut(1500, function(){
                        $(this).remove();
                    });

                } else {
                    $.notify(response.msg, 'error')
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });

        return false;
    }); 


    // Send SMS LINK All File
    $('#sendSmsLinkBTN').on('click', function() {
        var cust_id = $("#cid").val();
        
        $.ajax({
            type: "post",
            url: "ajax/sms.ajax.php",
            data: {rule:"send_sms_link_allFile", cid: cust_id},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    return false;
                }
                $.notify(response.msg, 'error');
                return false;
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });
        return false;
    });


    // Send WhatsApp LINK All File
    $('#sendWpLinkBTN').on('click', function() {
        var cust_id = $("#cid").val();
        
        $.ajax({
            type: "post",
            url: "ajax/sms.ajax.php",
            data: {rule:"send_wp_link_allFile", cid: cust_id},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    return false;
                }
                $.notify(response.msg, 'error');
                return false;
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });
        return false;
    });


    //******Rebuild Files *************************** */
    $("#rebuildBtn").on('click', function() {
        var cust_id = $("#cid").val();
        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule:"Rebuild_files", cid: cust_id},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    return false;
                }
                $.notify(response.msg, 'error');
                return false;
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });
        return false;

    });


    
}(jQuery));

$(document).ready(function() {
    //********Delete Swap Account */
    $('#deleteSwapBtn').on('click', function() {
        let cid = $('#cid').val(),
            swap_id = $('#swap_id').val(),
            btn_text = $(this).text();
        
        $(this).text('صبر...  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');


        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "delete-swap", sid: swap_id, cust_id: cid},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');

                    $("#deleteSwapBtn").prop('disabled', false);
                    $("#deleteSwapBtn").text(btn_text);
                    $("#deleteSwapBtn .spinner-grow spinner-grow-sm").remove();

                    $('#swap_id').val('');
                    $("#DeleteSwapModel").modal('hide');
                    $("#swap_" + swap_id).fadeOut(1500, function(){
                        $(this).remove();
                    });

                } else {
                    $.notify(response.msg, 'error');
                    $("#deleteSwapBtn").prop('disabled', false);
                    $("#deleteSwapBtn").text(btn_text);
                    $("#deleteSwapBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#deleteSwapBtn").prop('disabled', false);
                $("#deleteSwapBtn").text(btn_text);
                $("#deleteSwapBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });

        return false;
    }); 

    //********change swap to main prfile ******///
    $("#changeswapmainbtn").on('click', function() {
        let swap_id = $(this).attr('sid'),
            cust_id = $(this).attr('cid');
        $('#swap_id_modal_changes').val(swap_id);
        $('#cust_id_modal_changes').val(cust_id);
        $("#changeswapmainmodal").modal('show');
        
    });


    $("#applyswaptomainbtn").on('click', function() {
        let swap_id = $('#swap_id_modal_changes').val(),
            cust_id = $('#cust_id_modal_changes').val();
        var btn_def_text = $(this).text();

        $(this).text('در حال انجام  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule:"change_swap_to_main", cid: cust_id, sid: swap_id},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $('#swap_id_modal_changes').val('');
                    $('#cust_id_modal_changes').val('');

                    $("#applyswaptomainbtn").prop('disabled', false);
                    $("#applyswaptomainbtn").text(btn_def_text);
                    $("#applyswaptomainbtn .spinner-grow spinner-grow-sm").remove();
                    $("#changeswapmainmodal").modal('hide');
                    setTimeout(function() {
                        location.reload(true);
                    }, 1000);
                } else {
                    $.notify(response.msg, 'error');
                    $("#applyswaptomainbtn").prop('disabled', false);
                    $("#applyswaptomainbtn").text(btn_def_text);
                    $("#applyswaptomainbtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
                $.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#applyswaptomainbtn").prop('disabled', false);
                $("#applyswaptomainbtn").text(btn_def_text);
                $("#applyswaptomainbtn .spinner-grow spinner-grow-sm").remove();

            }
        });
        
    });


    //******************Resume Customer block 2************************** */
    $(document).on('click', '#ResumeCustomerBTNdown', function(e){
        let cid = $('#cid').val();
        $('#cust_id').val(cid);
        $("#ResumeCustomerModel").modal('show');
        return false;
    });

    //******************Resume Customer block************************** */
    $(document).on('click', '#resume_cust_btn', function(e){
        let cid = $(this).attr('data');
        $('#cust_id').val(cid);
        $("#ResumeCustomerModel").modal('show');
        return false;
    });


    $('#ResumeModalBtn').on('click', function() {
        let cid = $('#cust_id').val();

        var btn_text = $(this).text();
        $(this).text('صبر...  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "resume-customer", id: cid},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $("#ResumeModalBtn").prop('disabled', false);
                    $("#ResumeModalBtn").text(btn_text);
                    $("#ResumeModalBtn .spinner-grow spinner-grow-sm").remove();

                    $("#resume_cust_alert").fadeOut(1500, function(){
                        $(this).remove();
                    });

                    $("#ResumeCustomerBTNdown").removeClass('btn btn-success').addClass('btn btn-danger');
                    $("#ResumeCustomerBTNdown").text('مسدود');
                    $("#ResumeCustomerBTNdown").removeClass('bi-play-circle').addClass('bi bi-stop-circle-fill'); 
                    $("#ResumeCustomerBTNdown").off('click');
                    $("#ResumeCustomerBTNdown").attr('id', 'stopCustomerBTN');

                    
                    $('#cust_id').val('');
                    $("#ResumeCustomerModel").modal('hide');
                    

                } else {
                    $.notify(response.msg, 'error');
                    $("#ResumeModalBtn").prop('disabled', false);
                    $("#ResumeModalBtn").text(btn_text);
                    $("#ResumeModalBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#ResumeModalBtn").prop('disabled', false);
                $("#ResumeModalBtn").text(btn_text);
                $("#ResumeModalBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });
        
        return false;
    });



    //****************************************Stop Customer */
    //******************Stop Customer************************** */
    $(document).on('click', '#stopCustomerBTN', function(e){
        let cust_id = $("#cid").val();
        $('#cust_id').val(cust_id);
        $("#StopCustomerModel").modal('show');
        return false;
    });


    $('#StopCustModalBtn').on('click', function() {
        let cid = $('#cust_id').val();

        var btn_text = $(this).text();
        $(this).text('صبر...  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "stop-customer", id: cid},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $("#StopCustModalBtn").prop('disabled', false);
                    $("#StopCustModalBtn").text(btn_text);
                    $("#StopCustModalBtn .spinner-grow spinner-grow-sm").remove();

                    $("#stopCustomerBTN").removeClass('btn btn-danger').addClass('btn btn-success');
                    $("#stopCustomerBTN").text('آزادسازی');
                    $("#stopCustomerBTN").removeClass('bi-stop-circle-fill').addClass('bi bi-play-circle'); 
                    $("#stopCustomerBTN").off('click');
                    $("#stopCustomerBTN").attr('id', 'ResumeCustomerBTNdown');
               
                    $('#cust_id').val('');
                    $("#StopCustomerModel").modal('hide');
                    

                } else {
                    $.notify(response.msg, 'error');
                    $("#StopCustModalBtn").prop('disabled', false);
                    $("#StopCustModalBtn").text(btn_text);
                    $("#StopCustModalBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#StopCustModalBtn").prop('disabled', false);
                $("#StopCustModalBtn").text(btn_text);
                $("#StopCustModalBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });
        
        return false;
    });



    //***Reset Traffice usage **********************************************************/
    $('#resetTraffic').on('click', function() {
        $("#ResetTrafficModel").modal('show');
        return false;
    });

    $("#ResettrafficModalBtn").on('click', function() {
        var cust_id = $("#cid").val();
        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule:"reset_traffice", cid: cust_id},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $('#progress_usage').css('width', '0%');
                    $('#progress_usage').attr('aria-valuenow', '0');
                    $('#progress_usage').attr('title', '0');
                    $("#ResetTrafficModel").modal('hide');
                    return false;
                }
                $.notify(response.msg, 'error');
                return false;
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });
        return false;

    });





});