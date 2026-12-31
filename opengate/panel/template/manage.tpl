{include file="global/header.tpl"}

<div class="container-fluid py-4 px-3 px-md-4">
    <h1><i class="bi bi-person-lines-fill"></i>
        {$msg}</h1>
    <div class="row pt-3">
        <div class="col-12">
            <form method="get" action="manage" id="customerSearchForm">
                <input type="search" name="q" value="{$searchTerm|escape:'html'}" autocomplete="off" class="form-control" placeholder="جستجوی نام، پروفایل یا موبایل" id="SearchCustomerMainbox">
            </form>
        </div>
    </div>
    <div class="row pt-3">
        <div class="col-12">
            {if $allCust}
            
            <table class="table table-hover" id="list-customer">
                <thead class="table-dark">
                  <tr>
                    <th scope="col" data-type="number" style="cursor: pointer;">#</th>
                    <th scope="col" data-type="string" name="profile_name" id="profile_name" style="cursor: pointer;">نام پروفایل</th>
                    <th scope="col" data-type="string" name="customer_name" id="customer_name" style="cursor: pointer;">نام</th>
                    <th scope="col" name="mobile" id="mobile" style="cursor: pointer;">موبایل</th>
                    <th scope="col"  name="date_start" id="date_start" style="cursor: pointer;">تاریخ شروع</th>
                    <th scope="col" name="date_end" id="date_end" style="cursor: pointer;">تاریخ پایان</th>
                    <th scope="col" data-type="string" name="comment" id="comment" style="cursor: pointer;">توضیحات</th>
                    <th scope="col" name="edit"><i class="bi bi-pencil-square"></i></th>
                    <th scope="col" name="stop"><i class="bi bi-x-circle"></i></th>
                    <th scope="col" name="trash"><i class="bi bi-trash"></i></th>
                  </tr>
                </thead>
                <tbody id="list-customer-tbody">
                     <!-- Customer Expired -->
                     {$i = 1}
                     {if $custExp}
                     {foreach from=$custExp item=custExpired}
                     <tr id="{$custExpired->id}" data="table-danger" {if $custExpired->blocked == 'yes'} class="table-dark" {else} class="table-danger" {/if}>
                        <td scope="row" class="customer_id align-middle">{$custExpired->id}</td>
                        <td class="profile_name align-middle">
                            <img src="asset/randavatar/{random min=1 max=10}.png"
                            class="shadow-1-strong rounded-circle" alt="avatar 1"
                            style="width: 55px; height: auto;">
                            <span class="profile_name_span ms-3 d-inline-block">{$custExpired->profile_name}</span>
                        </td>
                         <td class="customer_name align-middle">{$custExpired->customer_name}</td>
                         <td class="mobile align-middle">{$custExpired->mobile}</td>
                         <td class="date_start align-middle">{$custExpired->date_start}</td>
                         <td class="date_end align-middle">{$custExpired->date_end}</td>
                         <!-- -->
                         <td class="comment align-middle" data-bs-toggle="tooltip" data-bs-placement="top" title="{$custExpired->comment}">{$custExpired->comment|truncate:40}<div class="package-state" aria-label="وضعیت بسته">{if !$custExpired->package_known}نامشخص{else}{if $custExpired->package_quota_ended}اتمام حجم{/if}{if $custExpired->package_quota_ended && $custExpired->package_time_ended}، {/if}{if $custExpired->package_time_ended}اتمام زمان{/if}{if !$custExpired->package_quota_ended && !$custExpired->package_time_ended}عادی{/if}{/if}</div></td>
                         <td class="edit align-middle"><a href="adduser?action=edit&cid={$custExpired->id}" target="_blank" class="bi bi-pencil-square"></a></td>
                         {if $custExpired->blocked == 'no'}
                         <td class="stop align-middle" data="{$custExpired->id}"><a href="" data="{$custExpired->id}" class="bi bi-x-circle"></a></td>
                         {else}
                         <td class="resume align-middle" data="{$custExpired->id}"><a href="" data="{$custExpired->id}" class="bi bi-play-circle"></a></td>
                         {/if}
                         <td class="trash align-middle"><a href="" data="{$custExpired->id}" class="bi bi-trash delete"></a></td>
                         
                     </tr>
                     {$i = $i + 1}
                     {/foreach}
                     {/if}
                     <!-- *****END Customer Expired ***** -->
                    <!-- Customer Expersian time -->
                    {if $custExpTime}
                    {foreach from=$custExpTime item=custex}
                    <tr id="{$custex->id}" data="table-warning" {if $custex->blocked == 'yes'} class="table-dark" {else} class="table-warning" {/if}>
                        <td scope="row" class="customer_id align-middle">{$custex->id}</td>
                        <td class="profile_name align-middle">
                            <img src="asset/randavatar/{random min=1 max=10}.png"
                            class="shadow-1-strong rounded-circle" alt="avatar 1"
                            style="width: 55px; height: auto;">
                            <span class="ms-3 d-inline-block profile_name_span">{$custex->profile_name}</span>
                        </td>
                        <td class="customer_name align-middle">{$custex->customer_name}</td>
                        <td class="mobile align-middle">{$custex->mobile}</td>
                        <td class="date_start align-middle">{$custex->date_start}</td>
                        <td class="date_end align-middle">{$custex->date_end}</td>
                        <!-- -->
                        <td class="comment align-middle" data-bs-toggle="tooltip" data-bs-placement="top" title="{$custex->comment}">{$custex->comment|truncate:40}<div class="package-state" aria-label="وضعیت بسته">{if !$custex->package_known}نامشخص{else}{if $custex->package_quota_ended}اتمام حجم{/if}{if $custex->package_quota_ended && $custex->package_time_ended}، {/if}{if $custex->package_time_ended}اتمام زمان{/if}{if !$custex->package_quota_ended && !$custex->package_time_ended}عادی{/if}{/if}</div></td>
                        <td class="edit align-middle"><a href="adduser?action=edit&cid={$custex->id}" target="_blank" class="bi bi-pencil-square"></a></td>
                        {if $custex->blocked == 'no'}
                        <td class="stop align-middle" data="{$custex->id}"><a href="" data="{$custex->id}" class="bi bi-x-circle"></a></td>
                        {else}
                        <td class="resume align-middle" data="{$custex->id}"><a href="" data="{$custex->id}" class="bi bi-play-circle"></a></td>
                        {/if}
                        <td class="trash align-middle"><a href="" data="{$custex->id}" class="bi bi-trash delete"></a></td>    
                    </tr>
                    {$i = $i + 1}
                    {/foreach}
                    {/if}
                    <!-- *****END Customer Expersian time***** -->
                    <!-- All Customer List -->
                    {foreach from=$allCust item=cust}
                    <tr id="{$cust->id}" data="with-customer" {if $cust->blocked == 'yes'} class="table-dark" {else} class="with-customer" {/if}>
                        <td scope="row" class="customer_id align-middle">{$cust->id}</td>
                        <td class="profile_name align-middle">
                            <img src="asset/randavatar/{random min=1 max=10}.png"
                            class="shadow-1-strong rounded-circle" alt="avatar 1"
                            style="width: 55px; height: auto;">
                            <span class="ms-3 d-inline-block profile_name_span">{$cust->profile_name}</span>
                        </td>
                        <td class="customer_name align-middle">{$cust->customer_name}</td>
                        <td class="mobile align-middle">{$cust->mobile}</td>
                        <td class="date_start align-middle">{$cust->date_start}</td>
                        <td class="date_end align-middle">{$cust->date_end}</td>
                        <td class="comment align-middle" data-bs-toggle="tooltip" data-bs-placement="top" title="{$cust->comment}">{$cust->comment|truncate:40}<div class="package-state" aria-label="وضعیت بسته">{if !$cust->package_known}نامشخص{else}{if $cust->package_quota_ended}اتمام حجم{/if}{if $cust->package_quota_ended && $cust->package_time_ended}، {/if}{if $cust->package_time_ended}اتمام زمان{/if}{if !$cust->package_quota_ended && !$cust->package_time_ended}عادی{/if}{/if}</div></td>
                        <td class="edit align-middle"><a href="adduser?action=edit&cid={$cust->id}" target="_blank" class="bi bi-pencil-square"></a></td>
                        {if $cust->blocked == 'no'}
                        <td class="stop align-middle" data="{$cust->id}"><a href="" data="{$cust->id}" class="bi bi-x-circle"></a></td>
                        {else}
                        <td class="resume align-middle" data="{$cust->id}"><a href="" data="{$cust->id}" class="bi bi-play-circle"></a></td>
                        {/if}
                        <td class="trash align-middle"><a href="" data="{$cust->id}" class="bi bi-trash delete"></a></td>
                        
                    </tr>
                    {$i = $i + 1}
                    {/foreach}
                </tbody>
            </table>
            {else}               
            <h2>هیچ مشترکی یافت نشد</h2>
            {/if}
        </div>
    </div>
</div>
{literal}
<style>
#list-customer .package-state{color:#d8eaff;font-size:.8rem;margin-top:8px;white-space:normal}
@media(max-width:767px){body.opengate-app #list-customer td.comment{flex-wrap:wrap}body.opengate-app #list-customer td.comment .package-state{flex-basis:100%;margin-top:8px}body.opengate-app #list-customer td.comment .package-state:before{content:'وضعیت بسته  ';color:#a7bfd6}}
</style>
<script>
    (function(){
        const input=document.getElementById('SearchCustomerMainbox');
        let timer;
        input.addEventListener('input',function(){
            clearTimeout(timer);
            timer=setTimeout(()=>document.getElementById('customerSearchForm').submit(),500);
        });
    })();
</script>
{/literal}
{include file="layout/status.manage.tpl"}
<script src="asset/js/manage.js"></script>
{include file="global/footer.tpl"}



