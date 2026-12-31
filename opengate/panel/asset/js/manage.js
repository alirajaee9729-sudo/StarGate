(function(){
    
    $('#changeStatusCustomer').on('hidden.bs.modal', function(){
        $('#status_ch').val('');
        $('#month_count').val('');
        $('#clearing_ch').val('');
        $('#month_count').css('display','none');
    });

    $(document).on('click', '.change-status' ,function(e) {
        $('#id_value').val($(this).attr('data'));
        let id_value_in    = $('#id_value').val();
        let profile_name    = $('#' + id_value_in + ' .profile_name').text(),
            customer_name   = $('#' + id_value_in + ' .customer_name').text(),
            clearing_name   = $('#' + id_value_in + ' .clearing').attr('data'),
            status_name     = $('#' + id_value_in + ' .status').attr('data');
        var current_status_val = $(this).parent().attr('data');
        $("#clearing_ch").val(clearing_name);
        $("#status_ch").val(status_name);
        $("#current_status").val(current_status_val);
        if($('#status_ch').val() == 'extension') {
            $('#month_count').css('display','');
        }
        //$.notify(profile_name,{className: "success",autoHideDelay:10000});
    });

    $('#changeStatusCustomer').on('show.bs.modal', function(){
        
    });

    $('#status_ch').on('change', function(){
        if($(this).val() == 'extension') {
            $('#month_count').css('display','');
        } else {
            $('#month_count').css('display','none');
        }

    });

    // Edit Customer status or clearing**********************************************
    $('#send_status').on('click', function() {
        let id_value    = $('#id_value').val(),
            status_ch   = $('#status_ch').val(),
            clearing_ch = $('#clearing_ch').val(),
            month_count = $('#month_count').val(),
            old_status_ch = $("#current_status").val();

        if(status_ch == '') {
            $.notify('وضعیت را مشخص کنید','warn');
            return false;
        }
        
        
        if(old_status_ch != 'extension') {
            if(status_ch == 'extension' && month_count == '') {
                $.notify('برای تمدید میزان ماه را تعیین کنید', 'warn');
                return false;
            }    
        }
        
        if(clearing_ch == '') {
            $.notify('وضعیت پرداخت را مشخص کنید','warn');
            return false;
        }
        

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "change_status", id: id_value,status: status_ch,clearing: clearing_ch ,month: month_count, current_status: old_status_ch },
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    
                    let profile_name    = $('#' + id_value + ' .profile_name').text(),
                        customer_name   = $('#' + id_value + ' .customer_name').text();
                        
                    $.notify(response.msg + "برای " + customer_name + " با پروفایل " + profile_name, 'success');
                    
                    $('#status_ch').val('');
                    $('#month_count').val('');
                    $('#clearing_ch').val('');
                    $("#current_status").val('');
                    $('#month_count').css('display','none');

                    //change table row customer info
                    if(clearing_ch == 'pay') {
                        $('#' + id_value + ' .clearing span').removeClass('bg-danger').addClass('badge bg-success');
                        var calssClearing = 'bg-success';
                    } else if(clearing_ch == 'debtor') {
                        $('#' + id_value + ' .clearing span').removeClass('bg-success').addClass('badge bg-danger');
                        var calssClearing = 'bg-danger';
                    }
                    $('#' + id_value + ' .clearing span').text(response.clearing);
                    $('#' + id_value + ' .clearing').attr('data', clearing_ch);
                    $('#' + id_value + ' .status a').text(response.status);
                    $('#' + id_value + ' .status').attr('data', status_ch);
                    $('#' + id_value + ' .date_end').text(response.dateEnd);

                    if(status_ch == 'extension' && month_count != '') {
                        var old_calss = $("#" + id_value).attr('class');
                        $("#" + id_value).removeClass(old_calss);
                    }
                    

                    $('#changeStatusCustomer').modal('hide');
                    //console.log(response);
                    /* setTimeout(function() {
                        location.reload(true);
                    }, 2000); */
                    
                } else {
                    $.notify(response.msg, 'error');
                    //console.log(response.msg);
                }
            },
			error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
				
			}
        });

    });


    // delete Customer ************************************************
    $(".delete").on('click', function(e){
        let cid = $(this).attr('data');
            $('#cidDelete').val(cid);
        $("#deleteCustomerModel").modal('show');
        return false;
    });

    $('#deleteBtn').on('click', function() {
        let cid = $('#cidDelete').val();

        var btn_text = $(this).text();
        $(this).text('صبر...  ');
        $(this).append('<span class="spinner-grow spinner-grow-sm" role="status" aria-hidden="true"></span>');
        $(this).attr('disabled', 'disabled');

        $.ajax({
            type: "post",
            url: "ajax/main.ajax.php",
            data: {rule: "delete-customer", id: cid},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    $.notify(response.msg, 'success');
                    $("#deleteBtn").prop('disabled', false);
                    $("#deleteBtn").text(btn_text);
                    $("#deleteBtn .spinner-grow spinner-grow-sm").remove();

                    $('#cidDelete').val('');
                    $("#deleteCustomerModel").modal('hide');
                    $("#" + cid).fadeOut(1500, function(){
                        $(this).remove();
                    });

                } else {
                    $.notify(response.msg, 'error');
                    $("#deleteBtn").prop('disabled', false);
                    $("#deleteBtn").text(btn_text);
                    $("#deleteBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#deleteBtn").prop('disabled', false);
                $("#deleteBtn").text(btn_text);
                $("#deleteBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });
        
        return false;
    });


    // Stop Customer ************************************************
    $(document).on('click', '.stop', function(e){
        let cid = $(this).attr('data');
        $('#cidStop').val(cid);
        $("#StopCustomerModel").modal('show');
        return false;
    });


    $('#StopBtn').on('click', function() {
        let cid = $('#cidStop').val();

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
                    $("#StopBtn").prop('disabled', false);
                    $("#StopBtn").text(btn_text);
                    $("#StopBtn .spinner-grow spinner-grow-sm").remove();

                    $("#" + cid).addClass('table-dark');

                    $("#" + cid + " .bi-x-circle").removeClass('bi-x-circle').addClass('bi bi-play-circle'); 
                    $("#" + cid + " .stop").removeClass('stop align-middle').addClass('resume align-middle');
                    $("#" + cid + ".stop").off('click');

                    $('#cidStop').val('');
                    $("#StopCustomerModel").modal('hide');
                    

                } else {
                    $.notify(response.msg, 'error');
                    $("#StopBtn").prop('disabled', false);
                    $("#StopBtn").text(btn_text);
                    $("#StopBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#StopBtn").prop('disabled', false);
                $("#StopBtn").text(btn_text);
                $("#StopBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });
        
        return false;
    });




     // Resume Customer ************************************************
    $(document).on('click', '.resume', function(e){
        let cid = $(this).attr('data');
        $('#cidResume').val(cid);
        $("#ResumeCustomerModel").modal('show');
        return false;
    });
    

    $('#ResumeBtn').on('click', function() {
        let cid = $('#cidResume').val();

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
                    $("#ResumeBtn").prop('disabled', false);
                    $("#ResumeBtn").text(btn_text);
                    $("#ResumeBtn .spinner-grow spinner-grow-sm").remove();

                    let old_calss = $("#" + cid).attr('class');
                    $("#" + cid).removeClass(old_calss);
                    type_exp_class = $("#" + cid).attr('data');
                    $("#" + cid).addClass(type_exp_class);

                    $("#" + cid + " .bi-play-circle").removeClass('bi bi-play-circle').addClass('bi-x-circle'); 
                    $("#" + cid + " .resume").removeClass('resume align-middle').addClass('stop align-middle');
                    $("#" + cid + ".resume").off('click');
                    

                    $('#cidResume').val('');
                    $("#ResumeCustomerModel").modal('hide');
                    

                } else {
                    $.notify(response.msg, 'error');
                    $("#ResumeBtn").prop('disabled', false);
                    $("#ResumeBtn").text(btn_text);
                    $("#ResumeBtn .spinner-grow spinner-grow-sm").remove();
                }
            },
            error: function() {
				$.notify('در ارتباط با سرور خطایی رخ داد', 'error');
                $("#ResumeBtn").prop('disabled', false);
                $("#ResumeBtn").text(btn_text);
                $("#ResumeBtn .spinner-grow spinner-grow-sm").remove();
				
			}
        });
        
        return false;
    });





    //*******Sort Table */
    const ths = $("th");
    let sortOrder = 1;

    ths.on("click", function() {
        const rows = sortRows(this);
        rebuildTbody(rows);
        updateClassName(this);
        sortOrder *= -1; //反転
    })

    function sortRows(th) {
        const rows = $.makeArray($('tbody > tr'));
        const col = th.cellIndex;
        const type = th.dataset.type;
        rows.sort(function(a, b) {
        return compare(a, b, col, type) * sortOrder;      
        });
        return rows;
    }

    function compare(a, b, col, type) {
        let _a = a.children[col].textContent;
        let _b = b.children[col].textContent;
        if (type === "number") {
        _a *= 1;
        _b *= 1;
        } else if (type === "string") {
        //全て小文字に揃えている。toLowerCase()
        _a = _a.toLowerCase();
        _b = _b.toLowerCase();
        }

        if (_a < _b) {
        return -1;
        }
        if (_a > _b) {
        return 1;
        }
        return 0;
    }

    function rebuildTbody(rows) {
        const tbody = $("tbody");
        while (tbody.firstChild) {
        tbody.remove(tbody.firstChild);
        }

        let j;
        for (j=0; j<rows.length; j++) {
        tbody.append(rows[j]);
        }
    }

    function updateClassName(th) {
        let k;
        for (k=0; k<ths.length; k++) {
        ths[k].className = "";
        }
        th.className = sortOrder === 1 ? "asc" : "desc";   
    }



}(jQuery));

// Check Online Users *****
$(document).ready(function() {  

    function getDataChart() {
        $.ajax({url:"ajax/customer-online.php",dataType:"json",cache:false,timeout:10000})
        .done(function(response){
            const online=new Set(response.profiles || []);
            $('#list-customer-tbody .profile_name_span').each(function(){
                const name=$(this).text().trim();
                $(this).find('.spinner-grow').remove();
                if(online.has(name)) $(this).append('<i class="spinner-grow text-primary" style="width:1rem;height:1rem" role="status" aria-label="آنلاین"></i>');
            });
        }).fail(function(){
            $('#list-customer-tbody .profile_name_span .spinner-grow').remove();
        });
    }
    getDataChart();
    setInterval(getDataChart,30000);
    $(document).on('visibilitychange',function(){if(!document.hidden)getDataChart();});

    //getSoftOnline();
    
    function getSoftOnline() {

        $.ajax({
            type: "post",
            url: "ajax/chart.ajax.php",
            data: {rule: "onlineSoftCustomerList"},
            dataType: "json",
            success: function (response) {
                if(response.success) {
                    //console.log(response);
                    
                    var profileList = response.userList;

                    $('#list-customer-tbody tr td span').each (function () {
                        var hasMatch =false;

                        for (var index = 0; index < profileList.length; ++index) {
                        
                            var json = profileList[index];
                        
                            if(json.profile_name == $(this).text()){
                                hasMatch = true;
                                var spinner = '<i class="spinner-grow text-danger" style="width: 1rem;height: 1rem;" role="status"><span class="visually-hidden">Loading...</span></i>';
                                $(this).append(spinner);
                                //console.log(hasMatch);
                                break;
                            }
                            $(this).find(".spinner-grow").remove();
                            
                        } 
                       
                        
                    });
    
    
                } else {
                    $.notify('در دریافت اطلاعات سرورها اشکالی پیش آمد'), 'error';
                    
                }
            }
        });


    // end***    
    };
    
    
    
    /* setInterval(function () {
        getSoftOnline();
    },10000); */ 

    



});