{include file="global/header.tpl"}
    {if $form == 'form-edit-customer'}
      {$cid = $customerData->id}
      {$profile_name = $customerData->profile_name}
      {$customer_name = $customerData->customer_name}
      {$mobile = $customerData->mobile}
      {$connect_way = $customerData->connect_way}
      {$date_start = $customerData->date_start}
      {$date_end = $customerData->date_end}
      {$date_edit = $customerData->date_edit}
      {$status = $customerData->status}
      {$clearing = $customerData->clearing}
      {$price = $customerData->price}
      {$server = $customerData->server}
      {$comment = $customerData->comment}
      {$block = $customerData->blocked}
      {$onsession = $customerData->onsession}
      {$limit = $customerData->limit}
      {$btn = "ویرایش"}
      {$disabled = "disabled"}
      {if $AgentData}
        {$reAgentID = $AgentData->id}
      {else}
        {$reAgentID = ""}
      {/if}
    {elseif $form== 'form-recovery-customer'}
      {$cid = $customerData->id}
      {$profile_name = $customerData->profile_name}
      {$customer_name = $customerData->customer_name}
      {$mobile = $customerData->mobile}
      {$connect_way = $customerData->connect_way}
      {$date_start = $customerData->date_start}
      {$date_end = $customerData->date_end}
      {$date_edit = $customerData->date_edit}
      {$status = $customerData->status}
      {$clearing = $customerData->clearing}
      {$price = $customerData->price}
      {$server = $customerData->server}
      {$comment = $customerData->comment}
      {$onsession = $customerData->onsession}
      {$limit = $customerData->limit}
      {$block = ""}
      {$btn = "بازیابی آنلاین"}
      {$disabled = ""}
      {if $AgentData}
        {$reAgentID = $AgentData->id}
      {else}
        {$reAgentID = ""}
      {/if}
    {else}
      {$profile_name = ""}
      {$customer_name = ""}
      {$mobile = ""}
      {$connect_way = ""}
      {$date_start = ""}
      {$date_end = ""}
      {$date_edit = ""}
      {$status = ""}
      {$clearing = ""}
      {$price = ""}
      {$server = ""}
      {$reAgentID = ""}
      {$comment = ""}
      {$block = ""}
      {$onsession = ""}
      {$limit = ""}
      {$btn = "افزودن"}
      {$disabled = ""}
    {/if}
    <style>
      {literal}
      .ovl-wg-select-card { background:linear-gradient(135deg,rgba(13,31,58,.94),rgba(25,55,88,.78));border:1px solid rgba(173,205,238,.28);border-radius:16px;padding:14px 16px;color:#f2f7ff;box-shadow:inset 0 1px 0 rgba(255,255,255,.10),0 8px 24px rgba(4,17,36,.22);backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px); }
      .ovl-wg-select-card .form-check-label { color:#eef5ff!important;font-weight:650; }
      .ovl-wg-select-card .form-check-input { background-color:rgba(255,255,255,.12);border-color:#9bb7d7; }
      .ovl-wg-select-card .form-check-input:checked { background-color:#4b91df;border-color:#7bb6ff; }
      .ovl-wg-select-card .form-check-input:disabled { opacity:.65; }
      {/literal}
      .sf-session-history { border-radius: 22px; padding: 18px 14px; }
      .sf-session-history-wrap { width:100%; overflow-x:auto; border-radius:14px; }
      .sf-session-history-wrap table { min-width:820px; margin:0; }
      .sf-session-history-wrap th, .sf-session-history-wrap td { vertical-align:middle; white-space:nowrap; }
      .sf-session-history-wrap thead th { position:sticky; top:0; z-index:1; }
      .sf-session-history .ovl-protocol { display:inline-block; padding:4px 9px; border-radius:999px; background:#eaf1ff; color:#244b91; font-weight:700; }
      @media(max-width:767.98px) {
        .sf-session-history { padding:14px 8px; margin-left:0; margin-right:0; }
        .sf-session-history h5 { font-size:1rem; }
        .sf-session-history-wrap table { min-width:760px; font-size:.82rem; }
        .sf-session-history-wrap th, .sf-session-history-wrap td { padding:.55rem .5rem; }
      }
      .ui-autocomplete {
        max-height: 100px;
        overflow-y: auto;
        /* prevent horizontal scrollbar */
        overflow-x: hidden;
      }
    </style>
    
    <div class="container-fluid p-5" style="background-color:#f2f6fc;">
        {if $block == 'yes'}
        <div class="alert alert-danger d-flex align-items-center" role="alert" id="resume_cust_alert">
          <svg class="bi flex-shrink-0 me-2" width="24" height="24" role="img" aria-label="Danger:"><use xlink:href="#exclamation-triangle-fill"/></svg>
          <div>
            مشترک مسدود می باشد.&nbsp;  &nbsp;&nbsp;&nbsp;&nbsp;
            <button type="button" class="btn btn-outline-success" data="{$cid}" id="resume_cust_btn">آزادسازی مشترک</button>
          </div>
        </div>
        {/if}
        <h1 class="pb-4">{$msg}</h1>
        {if $date_edit}
          <p>تاریخ آخرین ویرایش :  {$date_edit}</p>
        {/if}
        <div class="row shadow-lg pt-3 rounded bg-white sf-customer-main" style="border-radius:2.25rem !important;">
            <div class="col-6">
                <form action="" method="post" role="form" class="{$form}">
                  <div class="row g-3">
                    <div class="col-12 col-md-6">
                      <input type="text" name="profile_name" id="profile_name" class="form-control" placeholder="یوزرنیم | فقط انگلیسی و بدون فضای خالی و فاصله" tabindex="1" value="{$profile_name|escape:'html'}" {$disabled}>
                    </div>
                    <div class="col-12 col-md-6">
                      <input type="text" name="vpn_password" id="vpn_password" class="form-control" autocomplete="new-password" placeholder="پسورد | اعداد انگلیسی فقط | ترجیحا ۴ کاراکتر" value="{if $form == 'form-edit-customer' || $form == 'form-recovery-customer'}{$customerData->auth_password|escape:'html'}{/if}" tabindex="2" {$disabled}>
                    </div>
                  </div>
                  <div class="row pt-4">
                    <div class="col">
                      <input type="text" name="mobile" id="mobile" maxlength="11" minlength="11" class="form-control" placeholder="موبایل" tabindex="2" value="{$mobile}" {$disabled}>
                    </div>
                    <div class="col">
                      <input type="text" name="customer_name" id="customer_name" class="form-control" placeholder="نام مشترک" tabindex="3" value="{$customer_name}" {$disabled}>
                    </div>
                    {if $form == 'form-add-customer'}
                    <input type="hidden" name="connect_way" id="connect_way" value="">
                    {else}
                    <div class="col">
                      <input type="text" name="connect_way" id="connect_way" class="form-control" placeholder="راه ارتباطی و معرف" tabindex="4" value="{$connect_way}" {$disabled}>
                    </div>
                    {/if}
                  </div>
                  <div class="row pt-4">
                    <div class="col">
                      <input type="text" name="date_start" id="date_start" class="form-control" placeholder="تاریخ شروع" autocomplete="off" tabindex="5" {$disabled}>
                      <input type="hidden" class="unix-date-start" value="{$date_start}">
                    </div>
                    <div class="col">
                      <input type="text" name="date_end" id="date_end" class="form-control" placeholder="تاریخ اتمام" autocomplete="off" tabindex="6" {$disabled}>
                      <input type="hidden" class="unix-date-end" value="{$date_end}">
                    </div>
                  </div>
                  
                  <div class="row pt-4">
                    {if $form == 'form-add-customer'}
                    <input type="hidden" name="status" id="status" value="start">
                    {else}
                    <div class="col">
                      <select name="status" id="status" class="form-select" tabindex="7" {$disabled}>
                        {foreach from=$status_filed key=index item=value}
                        <option value="{$index}"{if $index == $status} selected {/if}>{$value}</option>
                        {/foreach}
                      </select>
                    </div>
                    {/if}
                    {if $form == 'form-add-customer'}
                    <input type="hidden" name="clearing" id="clearing" value="pay">
                    {else}
                    <div class="col">
                      <select name="clearing" id="clearing" class="form-select" tabindex="8" {$disabled}>
                        <option value="" {if $form == 'form-add-customer'} selected {/if}>وضعیت بدهی</option>
                        {foreach from=$clearing_filed key=index item=value}
                        <option value="{$index}" {if $index == $clearing} selected {/if}>{$value}</option>
                        {/foreach}
                      </select>
                    </div>
                    {/if}
                    {if $form == 'form-add-customer'}
                    <input type="hidden" name="price" id="price" value="">
                    {else}
                    <div class="col">
                      <input type="text" name="price" id="price" class="form-control" placeholder="قیمت" tabindex="9" value="{$price}" {$disabled}>
                    </div>
                    {/if}
                    {if $form == 'form-add-customer'}
                    <input type="hidden" name="server" id="server" value="ger1">
                    {else}
                    <div class="col">
                      <select name="server" id="server" class="form-select" tabindex="10" {$disabled}>
                        {foreach from=$server_list item=value}
                        <option value="{$value->name}" {if $value->name == $server} selected {/if}>{$value->name}</option>
                        {/foreach}
                      </select>
                    </div>
                    {/if}
                    <div class="col">
                      <input type="number" name="onsession" id="onsession" min="1" max="200" class="form-control" placeholder="کاربر" tabindex="11" value="{$onsession}" data-bs-toggle="tooltip" data-bs-placement="top" title="تعداد کاربران همزمان" {$disabled}>
                    </div>
                    <div class="col">
                      <input type="number" name="limit" id="limit" min="0" max="1000" class="form-control" placeholder="GB حجم" tabindex="12" value="{$limit}" data-bs-toggle="tooltip" data-bs-placement="top" title="محدودیت ترافیک: اگر صفر باشد نامحدود می باشد" {$disabled}>
                    </div>
                  </div>
                  {if $form == 'form-add-customer' || $form == 'form-edit-customer'}
                  <div class="row pt-3" id="ovl-wg-server-selection"><div class="col-12"><div class="ovl-wg-select-card">
                    <div class="fw-bold mb-2">سرورهای WireGuard</div>
                    {if $wg_server_list}<div class="d-flex flex-wrap gap-3">{foreach from=$wg_server_list item=wgserver}<label class="form-check form-check-inline mb-0"><input class="form-check-input" type="checkbox" name="wg_servers[]" value="{$wgserver->server_name}" {if in_array($wgserver->server_name,$wg_selected_servers)}checked{/if} {$disabled}><span class="form-check-label">{$wgserver->server_name|upper}</span></label>{/foreach}</div>
                    {else}<div class="small text-warning">WireGuard فعالی متصل نیست.</div>{/if}
                  </div></div></div>
                  {/if}
                  {if $form == 'form-add-customer'}
                  <input type="hidden" name="reagent" id="reagent" value="">
                  <input type="hidden" id="reagent_id" value="">
                  {else}
                  <div class="row pt-4">
                    <div class="col">
                      <input name="reagent" id="reagent" tabindex="13" class="form-control" placeholder="معرف" value="{$label}" {$disabled}>
                      <input type="hidden" id="reagent_id" value="{$reAgentID}">
                    </div>
                  </div>
                  {/if}
                  <div class="row pt-4">
                    <div class="col">
                      <input type="text" name="comment" id="comment" class="form-control" placeholder="توضیحات" tabindex="14" value="{$comment}" {$disabled}>
                    </div>
                  </div>
                  {if $form == 'form-edit-customer'}
                  <div class="row pt-4">
                    <div class="col-12">

                      <section class="sf-usage-card" aria-label="گزارش مصرف حجم مشترک">
                        <div class="sf-usage-heading">
                          <div><span class="sf-usage-kicker">مصرف اینترنت</span><strong>وضعیت حجم اشتراک</strong></div>
                          {if $customerData->limit}
                            <span class="sf-usage-percent">{$percent|default:0}%</span>
                          {else}
                            <span class="sf-usage-unlimited">نامحدود</span>
                          {/if}
                        </div>
                        {if $customerData->limit}
                          <div class="progress sf-usage-progress" role="progressbar" aria-valuenow="{$percent|default:0}" aria-valuemin="0" aria-valuemax="100" aria-label="درصد مصرف حجم">
                            <div id="progress_usage" class="progress-bar {if $percent < 60}bg-success{elseif $percent < 90}bg-warning{else}bg-danger{/if}" style="width:{if $percent > 100}100{elseif $percent < 0}0{else}{$percent}{/if}%"></div>
                          </div>
                          <div class="sf-usage-stats">
                            <div><span>مصرف‌شده</span><strong>{$usage_current|default:0} GB</strong></div>
                            <div><span>حجم کل</span><strong>{$customerData->limit} GB</strong></div>
                            <div><span>باقی‌مانده</span><strong>{if $usage_remaining > 0}{$usage_remaining} GB{else}0 GB{/if}</strong></div>
                          </div>
                          {if $percent > 100}<p class="sf-usage-warning">حجم مصرفی از سهمیه تعیین‌شده بیشتر شده است.</p>{/if}
                        {else}
                          <p class="sf-usage-unlimited-note">برای این مشترک محدودیت حجمی تعریف نشده است.</p>
                          <div class="sf-usage-stats"><div><span>مصرف ثبت‌شده</span><strong>{$usage_current|default:0} GB</strong></div><div><span>سقف مصرف</span><strong>نامحدود</strong></div></div>
                        {/if}
                      </section>
                    </div>
                  </div>
                  {/if}
                  <div class="row pt-4 sf-customer-primary-actions">
                    {if $form == 'form-edit-customer'}
                    <div class="sf-primary-button-cell">
                      <button id="start_edit" type="button" class="btn btn-secondary action-btn">ویرایش کاربر</button>
                    </div>
                    <div class="sf-primary-button-cell">
                      <button class="btn btn-success btn-sub-form" type="submit" id="edituser" tabindex="15" {$disabled}>ثبت ویرایش</button>
                    </div>
                    {elseif $form == 'form-add-customer' || $form == 'form-recovery-customer'}
                    <div class="sf-primary-button-cell">
                      <button class="btn btn-success btn-sub-form" type="submit" {if $form == 'form-add-customer'}id="adduser"{else}id="recoveryuser"{/if} tabindex="15" {$disabled}>{$btn}</button>
                    </div>
                    {/if}
                    {if $form == 'form-edit-customer' || $form == 'form-recovery-customer'}
                    <input type="hidden" id="cid" value="{$cid}">
                    {/if}

                  </div>
              </form>
              <div class="row pt-4 sf-customer-actions">
                {if $form == 'form-edit-customer'}
                <div class="col-3">
                  <a href="customerfile?action=downfile&cid={$cid * 6560}" target="_blank" class="btn btn-primary"><i class="bi bi-cloud-download-fill"></i>&nbsp;&nbsp;پروفایل کاربر</a>
                </div>
                <div class="col-3">
                  <button type="button" class="btn btn-warning w-100 action-btn" id="resetTraffic">ریست ترافیک</button>
                </div>
                {if $block == 'no'}
                <div class="col-3">
                  <a href="" class="btn btn-danger" id="stopCustomerBTN"><i class="bi bi-stop-circle-fill"></i>&nbsp;&nbsp;مسدود</a>
                </div>
                {elseif $block == 'yes'}
                <div class="col-3">
                  <a href="" class="btn btn-success" id="ResumeCustomerBTNdown"><i class="bi bi-play-circle"></i>&nbsp;&nbsp;آزادسازی</a>
                </div>
                {/if}
                <div class="col-3 sf-other-actions-cell">
                  <div class="btn-group w-100" role="group">
                    <button id="btnGroupDrop1" type="button" class="btn btn-primary dropdown-toggle" data-bs-toggle="dropdown" aria-expanded="false">سایر عملیات</button>
                    <ul class="dropdown-menu" aria-labelledby="btnGroupDrop1">
                      <li><a class="dropdown-item" href="#" id="sendSmsLinkBTN">پیامک لینک</a></li>
                      <li><a class="dropdown-item" href="#" id="sendWpLinkBTN">واتساپ لینک</a></li>
                      <li><a class="dropdown-item" href="#" id="rebuildBtn">ساخت مجدد فایل</a></li>
                    </ul>
                  </div>
                </div>
                {/if}
              </div>
            </div>
            <div class="col-6">
              {if $MsgAgent}
              <div class="alert alert-primary" role="alert"><a href="?action=edit&cid={$AgentData->id}" class="" style="text-decoration:none;"><i class="bi bi-person-check"></i>&nbsp;&nbsp;{$MsgAgent}&nbsp;&nbsp;<i class="bi bi-box-arrow-up-right" style="font-size: 1.5rem;"></i></a></div>
              {/if}
              
              {if $AllReAgentData}
                <h5>ایشان مشترکین زیر را معرفی کرده است</h5>
                {foreach from=$AllReAgentData item=agdata}
                  <div class="alert alert-success" role="alert"><a href="?action=edit&cid={$agdata->id}" class="link link-dark" style="text-decoration:none;"><i class="bi bi-person-check"></i>&nbsp;&nbsp;{$agdata->customer_name} | {$agdata->mobile}&nbsp;&nbsp;<i class="bi bi-box-arrow-up-right" style="font-size: 1.5rem;"></i></a></div>
                {/foreach}
              {/if}
              {if $form == 'form-add-customer'}
              <table class="table table-hover" id="list-customer" style="display:none">
                <thead class="table-dark">
                  <tr>
                    <th scope="col">#</th>
                    <th scope="col" name="row" id="row">نام</th>
                    <th scope="col" name="row" id="row">تماس</th>
                    <th scope="col" name="row" id="row">تاریخ اتمام</th>
                    <th scope="col" name="row" id="row">سرور</th>
                    <th scope="col" name="row" id="row">وضعیت</th>
                    <th scope="col" name="row" id="row">حساب</th>
                    <th scope="col" name="row" id="row">پروفایل کاربر</th>
                  </tr>
                </thead>
                <tbody></tbody>
              </table> 
              {/if}

            </div>
        </div>

        <!-- This is profile status -->
        {if $form ==  'form-edit-customer'}
        <div class="row shadow-lg pt-3 rounded bg-white sf-customer-profiles">
          <div class="col-12">
            <div class="sf-profile-table-wrap">
            <table class="table table-hover" id="show_profile_table">
              <thead class="table-dark">
                <tr>
                  <th scope="col">#</th>
                  <th scope="col" name="row" id="row">آخرین اتصال</th>
                  <th scope="col" name="row" id="row">نوع سرویس</th>
                  <th scope="col" name="row" id="row">میزان مصرف (MB)</th>
                  <th scope="col" name="row" id="row">سرور</th>
                </tr>
              </thead>
              <tbody id="tbodyStatusTable">
                
              </tbody>
            </table>
            </div>
          </div>
      </div>
<style>
/* OVL session history: readable contrast on desktop and compact stacked cards on phones */
.sf-session-history { background:#f4f7fc !important; color:#18263b !important; border:1px solid #d6e0ee; border-radius:18px; padding:16px 14px; }
.sf-session-history h5, .sf-session-history small { color:#18263b !important; }
.sf-session-history .badge.bg-light { background:#e2eaf5 !important; color:#203653 !important; }
.sf-session-history-wrap { overflow:visible !important; width:100%; }
.sf-session-history-wrap table { width:100%; min-width:0 !important; color:#23344d !important; border-collapse:separate; border-spacing:0; }
.sf-session-history-wrap thead th { background:#203653 !important; color:#fff !important; border-color:#385273 !important; font-weight:700; white-space:nowrap; }
.sf-session-history-wrap tbody td { background:#fff !important; color:#24364e !important; border-color:#e0e7f0 !important; }
.sf-session-history-wrap tbody tr:nth-child(even) td { background:#f0f4fa !important; }
.sf-session-history .ovl-protocol { background:#dceaff !important; color:#17457e !important; }
.sf-session-history .badge.bg-success { background:#d5f3e3 !important; color:#12613a !important; }
.sf-session-history .badge.bg-secondary { background:#e3e8ef !important; color:#3e4c60 !important; }
@media(max-width:767.98px) {
  .sf-session-history { padding:13px 10px !important; }
  .sf-session-history-wrap { overflow:visible !important; }
  .sf-session-history-wrap table, .sf-session-history-wrap tbody { display:block; width:100%; }
  .sf-session-history-wrap thead { display:none; }
  .sf-session-history-wrap tbody tr { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:0 10px; margin:0 0 12px; padding:9px 10px; background:#fff; border:1px solid #d9e3ef; border-radius:13px; box-shadow:0 2px 8px rgba(27,49,78,.06); }
  .sf-session-history-wrap tbody td { display:flex; flex-direction:column; justify-content:flex-start; min-width:0; padding:8px 4px !important; border:0 !important; border-bottom:1px solid #edf1f6 !important; background:transparent !important; color:#20334c !important; white-space:normal !important; overflow-wrap:anywhere; font-size:.82rem; text-align:right; }
  .sf-session-history-wrap tbody td:before { content:attr(data-label); display:block; margin-bottom:4px; color:#63758d; font-size:.72rem; font-weight:700; }
  .sf-session-history-wrap tbody td:nth-child(1) { display:none; }
  .sf-session-history-wrap tbody td:nth-child(2), .sf-session-history-wrap tbody td:nth-child(3) { grid-column:span 2; }
  .sf-session-history-wrap tbody td:nth-child(6) { color:#0d6845 !important; font-weight:800; font-size:.9rem; }
  .sf-session-history-wrap tbody td:last-child { border-bottom:0 !important; }
  .sf-session-history-wrap tbody td[colspan] { display:block; grid-column:span 2; text-align:center; }
  .sf-session-history-wrap tbody td[colspan]:before { content:none; }
}
</style>

<style>
{literal}
/* StarFast session history — unified visual system */
.sf-session-history,.sf-public-history{
  background:#f3f6fb!important;color:#172b45!important;
  border:1px solid #d8e2ef!important;border-radius:20px!important;
  box-shadow:0 10px 28px rgba(13,35,63,.10)!important;
}
.sf-session-history h5,.sf-public-history h5{color:#172b45!important;font-weight:800}
.sf-session-history small,.sf-public-history small{color:#52657e!important}
.sf-session-history-wrap table,.sf-public-history table{width:100%;min-width:0!important;border-collapse:separate!important;border-spacing:0!important}
.sf-session-history-wrap thead th,.sf-public-history thead th{
  background:#183653!important;color:#fff!important;border:0!important;
  padding:13px 10px!important;font-weight:800!important;text-align:center
}
.sf-session-history-wrap thead th:first-child,.sf-public-history thead th:first-child{border-radius:0 10px 0 0}
.sf-session-history-wrap thead th:last-child,.sf-public-history thead th:last-child{border-radius:10px 0 0 0}
.sf-session-history-wrap tbody td,.sf-public-history tbody td{
  color:#203650!important;background:#fff!important;border-color:#e4ebf3!important;
  padding:12px 10px!important;text-align:center;vertical-align:middle;
  font-weight:600;box-shadow:none!important
}
.sf-session-history-wrap tbody tr:nth-child(even) td,.sf-public-history tbody tr:nth-child(even) td{background:#f7f9fc!important}
.sf-session-history .ovl-protocol,.sf-public-history .ovl-protocol{
  display:inline-block;padding:6px 13px;border-radius:999px;
  background:#e1edff!important;color:#174b85!important;font-weight:800
}
.sf-session-history .badge.bg-success,.sf-public-history .badge.bg-success{background:#d9f4e5!important;color:#12613c!important;padding:6px 10px}
.sf-session-history .badge.bg-secondary,.sf-public-history .badge.bg-secondary{background:#e8edf4!important;color:#40536b!important;padding:6px 10px}
@media(max-width:767.98px){
 .sf-session-history,.sf-public-history{padding:14px 10px!important}
 .sf-session-history-wrap,.sf-public-history .sf-session-history-wrap{overflow:visible!important}
 .sf-session-history-wrap table,.sf-session-history-wrap tbody,
 .sf-public-history table,.sf-public-history tbody{display:block;width:100%}
 .sf-session-history-wrap thead,.sf-public-history thead{display:none}
 .sf-session-history-wrap tbody tr,.sf-public-history tbody tr{
   display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 12px;
   margin:0 0 13px;padding:10px 12px;background:#fff!important;
   border:1px solid #dce5f0;border-radius:16px;
   box-shadow:0 4px 13px rgba(22,48,78,.07);overflow:hidden
 }
 .sf-session-history-wrap tbody td,.sf-public-history tbody td{
   display:flex;flex-direction:column;justify-content:center;align-items:flex-start;
   min-width:0;padding:10px 7px!important;margin:0;
   border:0!important;border-bottom:1px solid #edf1f6!important;
   background:transparent!important;box-shadow:none!important;
   color:#172f4b!important;white-space:normal!important;overflow-wrap:anywhere;
   text-align:right!important;font-size:.88rem;line-height:1.55;font-weight:700
 }
 .sf-session-history-wrap tbody td:before,.sf-public-history tbody td:before{
   content:attr(data-label);display:block;margin:0 0 5px;
   color:#657991!important;font-size:.73rem;font-weight:800;line-height:1.4
 }
 .sf-session-history-wrap tbody td:nth-child(1),.sf-public-history tbody td:nth-child(1){display:none}
 .sf-session-history-wrap tbody td:nth-child(2),.sf-session-history-wrap tbody td:nth-child(3),
 .sf-public-history tbody td:nth-child(2),.sf-public-history tbody td:nth-child(3){grid-column:1/-1}
 .sf-session-history-wrap tbody td:nth-child(6),.sf-public-history tbody td:nth-child(6){
   color:#08734d!important;font-size:.96rem;font-weight:900
 }
 .sf-session-history-wrap tbody td:last-child,.sf-public-history tbody td:last-child{border-bottom:0!important}
 .sf-session-history-wrap tbody td[colspan],.sf-public-history tbody td[colspan]{
   display:block;grid-column:1/-1;text-align:center!important;align-items:center
 }
 .sf-session-history-wrap tbody td[colspan]:before,.sf-public-history tbody td[colspan]:before{content:none}
}
/* Final contrast override for the session-history table */
.sf-session-history,.sf-public-history{background:#f3f6fb!important;color:#172b45!important}
.sf-session-history h5,.sf-public-history h5{color:#172b45!important}
.sf-session-history small,.sf-public-history small{color:#52657e!important}
.sf-session-history-wrap table,.sf-public-history table{background:transparent!important}
.sf-session-history-wrap thead th,.sf-public-history thead th{background-color:#183653!important;color:#fff!important;border-color:#294967!important}
.sf-session-history-wrap tbody tr td,.sf-public-history tbody tr td{background-color:#fff!important;color:#203650!important;border-color:#e2eaf3!important;box-shadow:none!important}
.sf-session-history-wrap tbody tr:nth-child(even) td,.sf-public-history tbody tr:nth-child(even) td{background-color:#f1f5fa!important;color:#203650!important}
.sf-session-history-wrap tbody td:before,.sf-public-history tbody td:before{color:#657991!important}
.sf-session-history .ovl-protocol,.sf-public-history .ovl-protocol{background:#e1edff!important;color:#174b85!important}
.sf-session-history .badge.bg-success,.sf-public-history .badge.bg-success{background:#d9f4e5!important;color:#12613c!important}
.sf-session-history .badge.bg-secondary,.sf-public-history .badge.bg-secondary{background:#e8edf4!important;color:#40536b!important}
.sf-session-history .badge.bg-light,.sf-public-history .badge.bg-light{background:#e8edf4!important;color:#40536b!important}
@media(max-width:767.98px){.sf-session-history-wrap tbody tr,.sf-public-history tbody tr{background:#fff!important}.sf-session-history-wrap tbody tr td,.sf-public-history tbody tr td{background:transparent!important;color:#203650!important}.sf-session-history-wrap tbody tr td:nth-child(6),.sf-public-history tbody tr td:nth-child(6){color:#08734d!important}}

/* Bootstrap table state variables: prevent hover/striped rows washing text out */
.sf-session-history-wrap table,.sf-public-history table{
  --bs-table-color:#203650!important;
  --bs-table-color-type:#203650!important;
  --bs-table-color-state:#203650!important;
  --bs-table-hover-color:#203650!important;
  --bs-table-hover-bg:#eaf0f7!important;
  --bs-table-striped-color:#203650!important;
  --bs-table-striped-bg:#f1f5fa!important;
}
.sf-session-history-wrap table tbody tr,
.sf-public-history table tbody tr{
  --bs-table-color-state:#203650!important;
  --bs-table-bg:#fff!important;
  color:#203650!important;
}
.sf-session-history-wrap table tbody tr:hover,
.sf-public-history table tbody tr:hover{
  --bs-table-color-state:#203650!important;
  --bs-table-bg:#eaf0f7!important;
  color:#203650!important;
}
.sf-session-history-wrap table tbody tr>td,
.sf-public-history table tbody tr>td,
.sf-session-history-wrap table tbody tr>td *,
.sf-public-history table tbody tr>td *{
  color:#203650!important;
  -webkit-text-fill-color:#203650!important;
  opacity:1!important;
}
.sf-session-history-wrap table tbody tr>td:nth-child(6),
.sf-public-history table tbody tr>td:nth-child(6),
.sf-session-history-wrap table tbody tr>td:nth-child(6) *,
.sf-public-history table tbody tr>td:nth-child(6) *{
  color:#08734d!important;-webkit-text-fill-color:#08734d!important;font-weight:900!important;
}
.sf-session-history-wrap table tbody tr>td:before,
.sf-public-history table tbody tr>td:before{
  color:#52657e!important;-webkit-text-fill-color:#52657e!important;opacity:1!important;
}
.sf-session-history-wrap .ovl-protocol,.sf-public-history .ovl-protocol{
  color:#174b85!important;-webkit-text-fill-color:#174b85!important;opacity:1!important;
}
.sf-session-history-wrap .badge,.sf-public-history .badge{opacity:1!important}
.sf-session-history-wrap .badge.bg-success,.sf-public-history .badge.bg-success{color:#12613c!important;-webkit-text-fill-color:#12613c!important}
.sf-session-history-wrap .badge.bg-secondary,.sf-public-history .badge.bg-secondary{color:#40536b!important;-webkit-text-fill-color:#40536b!important}

/* Dark glass tables matching the StarFast navy profile theme */
.sf-customer-profiles,.sf-session-history{
 background:linear-gradient(145deg,rgba(20,48,78,.97),rgba(8,25,47,.97))!important;
 color:#edf5ff!important;border:1px solid rgba(151,190,230,.24)!important;
 border-radius:20px!important;box-shadow:inset 0 1px 0 rgba(255,255,255,.07),0 12px 30px rgba(0,0,0,.2)!important;
 backdrop-filter:blur(15px);-webkit-backdrop-filter:blur(15px)
}
#show_profile_table,.sf-session-history-wrap table{width:100%;min-width:0!important;border-collapse:separate!important;border-spacing:0!important;background:transparent!important}
/* Compact responsive subscriber usage table: never require horizontal scrolling */
.sf-customer-profiles .sf-profile-table-wrap{width:100%;max-width:100%;overflow-x:hidden!important}
.sf-customer-profiles #show_profile_table{width:100%!important;max-width:100%!important;min-width:0!important;table-layout:fixed!important}
.sf-customer-profiles #show_profile_table thead th,
.sf-customer-profiles #show_profile_table tbody td{padding:10px 6px!important;white-space:normal!important;overflow-wrap:anywhere;word-break:normal;font-size:.88rem}
.sf-customer-profiles #show_profile_table thead th:nth-child(1),
.sf-customer-profiles #show_profile_table tbody td:nth-child(1){display:none!important}
.sf-customer-profiles #show_profile_table thead th:nth-child(2),
.sf-customer-profiles #show_profile_table tbody td:nth-child(2){width:34%;}
.sf-customer-profiles #show_profile_table thead th:nth-child(3),
.sf-customer-profiles #show_profile_table tbody td:nth-child(3){width:20%;}
.sf-customer-profiles #show_profile_table thead th:nth-child(4),
.sf-customer-profiles #show_profile_table tbody td:nth-child(4){width:25%;}
.sf-customer-profiles #show_profile_table thead th:nth-child(5),
.sf-customer-profiles #show_profile_table tbody td:nth-child(5){width:21%;}
.ovl-usage-pager{direction:rtl;gap:6px;max-width:100%;}
.ovl-usage-pager .ovl-usage-page{min-width:34px;height:34px;padding:5px 9px;display:inline-flex;align-items:center;justify-content:center;}
.ovl-usage-pager .ovl-usage-page.is-arrow{font-size:1.35rem;line-height:1;min-width:38px;}
.ovl-usage-pager .ovl-usage-page:disabled{opacity:.35;cursor:not-allowed}
.ovl-usage-pager .ovl-usage-ellipsis{color:#c1d5eb;padding:0 3px}
#show_profile_table thead th,.sf-session-history-wrap thead th{
 background:rgba(48,83,119,.92)!important;color:#f5f9ff!important;border-color:rgba(180,210,240,.2)!important;
 padding:12px 10px!important;text-align:center;font-weight:800!important
}
#show_profile_table tbody td,.sf-session-history-wrap tbody td{
 background:rgba(31,61,91,.68)!important;color:#e8f2ff!important;
 border-color:rgba(173,204,235,.14)!important;padding:11px 9px!important;text-align:center;vertical-align:middle;font-weight:650
}
#show_profile_table tbody tr:nth-child(even) td,.sf-session-history-wrap tbody tr:nth-child(even) td{background:rgba(42,75,108,.68)!important}
#show_profile_table tbody tr:hover td,.sf-session-history-wrap tbody tr:hover td{background:rgba(65,105,145,.7)!important;color:#fff!important}
.sf-session-history h5{color:#f3f8ff!important;font-weight:850}
.sf-session-history small{color:#c1d5eb!important}
.sf-session-history .badge.bg-light{background:#dce9f8!important;color:#173653!important}
.sf-session-history .ovl-protocol{background:rgba(111,164,220,.22)!important;color:#e1f0ff!important}
.sf-session-history .badge.bg-success{background:#176c50!important;color:#e0fff0!important}
.sf-session-history .badge.bg-secondary{background:#425a75!important;color:#f0f6ff!important}
.ovl-usage-pager,.ovl-history-pager{display:flex;flex-wrap:wrap;justify-content:center;align-items:center;gap:7px;margin:12px auto;padding:10px;border:1px solid rgba(151,190,230,.2);border-radius:14px;background:rgba(8,25,47,.55)}
.ovl-usage-page,.ovl-page-btn{min-width:36px;padding:7px 11px;border:1px solid rgba(166,201,235,.25);border-radius:10px;background:rgba(48,83,119,.7);color:#eaf4ff!important;font-weight:750}
.ovl-usage-page.active,.ovl-page-btn.is-current{background:#8fc2f4!important;color:#102b49!important}
.ovl-usage-page-info,.ovl-page-info{width:100%;text-align:center;color:#c1d5eb!important;font-size:.82rem}
@media(max-width:767.98px){
 .sf-customer-profiles,.sf-session-history{padding:12px 8px!important}
 #show_profile_table thead,.sf-session-history-wrap thead{display:none}
 #show_profile_table,#show_profile_table tbody,.sf-session-history-wrap table,.sf-session-history-wrap tbody{display:block;width:100%}
 #show_profile_table tbody tr,.sf-session-history-wrap tbody tr{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 8px;margin:0 0 10px;padding:8px 10px;width:100%;max-width:100%;box-sizing:border-box;border:1px solid rgba(165,200,235,.2);border-radius:13px;background:rgba(28,57,87,.78)!important}
 #show_profile_table tbody td,.sf-session-history-wrap tbody td{display:flex;flex-direction:column;align-items:flex-start;min-width:0;padding:8px 5px!important;background:transparent!important;color:#eaf3ff!important;border:0!important;border-bottom:1px solid rgba(185,210,238,.12)!important;white-space:normal!important;overflow-wrap:anywhere;text-align:right!important;font-size:.83rem}
 #show_profile_table tbody td:before{display:block;color:#a9c5e3!important;font-size:.72rem;font-weight:800;margin-bottom:4px}
 #show_profile_table tbody td:nth-child(2):before{content:'آخرین اتصال'}
 #show_profile_table tbody td:nth-child(3):before{content:'نوع سرویس'}
 #show_profile_table tbody td:nth-child(4):before{content:'میزان مصرف (MB)'}
 #show_profile_table tbody td:nth-child(5):before{content:'سرور'}
 #show_profile_table tbody td:nth-child(1){display:none}
 #show_profile_table tbody td:nth-child(2){grid-column:1/-1}
 #show_profile_table tbody td:nth-child(4){color:#8ff0c0!important;font-weight:900}
 .sf-session-history-wrap tbody td:nth-child(1){display:none}
 .sf-session-history-wrap tbody td:nth-child(2),.sf-session-history-wrap tbody td:nth-child(3){grid-column:1/-1}
 .sf-session-history-wrap tbody td:nth-child(6){color:#8ff0c0!important;font-weight:900}
}


/* Subscriber edit page: same navy-glass palette and high contrast as public profile history */
.sf-customer-profiles,
.sf-session-history{
 background:linear-gradient(145deg,rgba(13,34,57,.98),rgba(8,24,43,.98))!important;
 color:#f2f7ff!important;border:1px solid rgba(151,190,230,.25)!important;
 border-radius:22px!important;box-shadow:inset 0 1px 0 rgba(255,255,255,.08),0 14px 34px rgba(0,0,0,.24)!important;
 backdrop-filter:blur(16px);-webkit-backdrop-filter:blur(16px)
}
.sf-customer-profiles #show_profile_table,
.sf-session-history .sf-session-history-wrap table{background:transparent!important;border-collapse:separate!important;border-spacing:0!important;width:100%;min-width:0!important}
.sf-customer-profiles #show_profile_table thead th,
.sf-session-history .sf-session-history-wrap thead th{
 background:rgba(48,83,119,.95)!important;color:#f7fbff!important;
 -webkit-text-fill-color:#f7fbff!important;border-color:rgba(180,210,240,.2)!important;
 padding:13px 10px!important;font-weight:850!important;text-align:center
}
.sf-customer-profiles #show_profile_table tbody tr>td,
.sf-session-history .sf-session-history-wrap table tbody tr>td,
.sf-session-history .sf-session-history-wrap table tbody tr>td *{
 background:rgba(35,67,98,.94)!important;color:#f2f7ff!important;
 -webkit-text-fill-color:#f2f7ff!important;border-color:rgba(174,207,239,.16)!important;
 opacity:1!important;font-weight:750!important
}
.sf-customer-profiles #show_profile_table tbody tr:nth-child(even)>td,
.sf-session-history .sf-session-history-wrap table tbody tr:nth-child(even)>td{background:rgba(27,57,86,.96)!important}
.sf-customer-profiles #show_profile_table tbody tr:hover>td,
.sf-session-history .sf-session-history-wrap table tbody tr:hover>td{background:rgba(57,94,130,.98)!important;color:#fff!important;-webkit-text-fill-color:#fff!important}
.sf-session-history h5{color:#f5f9ff!important;font-weight:850!important}
.sf-session-history small{color:#c4d8ee!important}
.sf-session-history .sf-session-history-wrap td:before{color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;font-weight:850!important}
.sf-session-history .ovl-protocol{background:rgba(111,164,220,.25)!important;color:#f0f7ff!important;-webkit-text-fill-color:#f0f7ff!important;border:1px solid rgba(164,205,245,.25)!important}
.sf-session-history .badge.bg-success{background:#176c50!important;color:#e3fff1!important;-webkit-text-fill-color:#e3fff1!important}
.sf-session-history .badge.bg-secondary{background:#425a75!important;color:#f1f7ff!important;-webkit-text-fill-color:#f1f7ff!important}
.sf-session-history .badge.bg-light{background:#dce9f8!important;color:#173653!important;-webkit-text-fill-color:#173653!important}
#ovl-usage-pager,.sf-session-history .ovl-history-pager{
 display:flex!important;flex-wrap:wrap;justify-content:center;align-items:center;gap:10px;
 margin:14px auto 2px;padding:12px;border:1px solid rgba(151,190,230,.24);
 border-radius:15px;background:rgba(8,25,47,.72)!important
}
#ovl-usage-pager .ovl-usage-page,.sf-session-history .ovl-history-pager .ovl-page-btn{
 min-width:38px;padding:9px 13px;border:1px solid rgba(166,201,235,.35)!important;
 border-radius:11px;background:linear-gradient(135deg,#315879,#1d3d5c)!important;
 color:#f4f8ff!important;-webkit-text-fill-color:#f4f8ff!important;font-weight:850
}
#ovl-usage-pager .ovl-usage-page.active,
.sf-session-history .ovl-history-pager .ovl-page-btn.is-current{background:#8fc2f4!important;color:#102b49!important;-webkit-text-fill-color:#102b49!important}
#ovl-usage-pager .ovl-usage-page-info,
.sf-session-history .ovl-history-pager .ovl-page-info{width:100%;text-align:center;color:#c5d9ee!important;-webkit-text-fill-color:#c5d9ee!important}
@media(max-width:767.98px){
 /* Override desktop column widths completely on phones. */
 .sf-customer-profiles .sf-profile-table-wrap{display:block!important;width:100%!important;max-width:100%!important;overflow:visible!important}
 .sf-customer-profiles #show_profile_table{display:block!important;width:100%!important;max-width:100%!important;table-layout:auto!important;overflow:visible!important}
 .sf-customer-profiles #show_profile_table tbody{display:block!important;width:100%!important;max-width:100%!important}
 .sf-customer-profiles #show_profile_table tbody tr{
   display:grid!important;grid-template-columns:minmax(0,1fr) minmax(0,1fr)!important;
   width:100%!important;max-width:100%!important;min-width:0!important;box-sizing:border-box!important;
   gap:0 10px!important;margin:0 0 12px!important;padding:10px!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td{
   display:flex!important;flex-direction:column!important;align-items:flex-start!important;justify-content:center!important;
   width:auto!important;min-width:0!important;max-width:100%!important;box-sizing:border-box!important;
   grid-column:auto!important;white-space:normal!important;overflow:visible!important;overflow-wrap:anywhere!important;
   word-break:normal!important;text-align:right!important;padding:10px 8px!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2){grid-column:1/-1!important;width:auto!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3){grid-column:1!important;width:auto!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4){grid-column:2!important;width:auto!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5){grid-column:1/-1!important;width:auto!important}
 .sf-customer-profiles #show_profile_table thead th{width:auto!important}
 .sf-customer-profiles #show_profile_table tbody td:before{max-width:100%;white-space:normal!important}
 .sf-customer-profiles #show_profile_table tbody td:nth-child(2),
 .sf-customer-profiles #show_profile_table tbody td:nth-child(3),
 .sf-customer-profiles #show_profile_table tbody td:nth-child(4),
 .sf-customer-profiles #show_profile_table tbody td:nth-child(5){float:none!important;position:static!important;left:auto!important;right:auto!important;transform:none!important}
 .sf-customer-profiles #show_profile_table thead,.sf-session-history .sf-session-history-wrap thead{display:none!important}
 .sf-customer-profiles #show_profile_table,.sf-customer-profiles #show_profile_table tbody,
 .sf-session-history .sf-session-history-wrap table,.sf-session-history .sf-session-history-wrap tbody{display:block;width:100%}
 .sf-customer-profiles #show_profile_table tbody tr,
 .sf-session-history .sf-session-history-wrap tbody tr{
  display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 9px;margin:0 0 12px;padding:9px 10px;
  background:rgba(26,55,83,.98)!important;border:1px solid rgba(165,200,235,.22)!important;border-radius:15px
 }
 .sf-customer-profiles #show_profile_table tbody tr>td,
 .sf-session-history .sf-session-history-wrap tbody tr>td{
  display:flex;flex-direction:column;align-items:flex-start;justify-content:center;min-width:0;
  padding:9px 6px!important;background:rgba(35,67,98,.92)!important;color:#f2f7ff!important;
  -webkit-text-fill-color:#f2f7ff!important;border:0!important;border-bottom:1px solid rgba(185,210,238,.15)!important;
  white-space:normal!important;overflow-wrap:anywhere;text-align:right!important;font-size:.84rem
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:before{display:block;color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;font-size:.73rem;font-weight:850;margin-bottom:4px}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2):before{content:'آخرین اتصال'}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3):before{content:'نوع سرویس'}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4):before{content:'میزان مصرف (MB)'}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5):before{content:'سرور'}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(1),
 .sf-session-history .sf-session-history-wrap tbody tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2),
 .sf-session-history .sf-session-history-wrap tbody tr>td:nth-child(2),
 .sf-session-history .sf-session-history-wrap tbody tr>td:nth-child(3){grid-column:1/-1}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4),
 .sf-session-history .sf-session-history-wrap tbody tr>td:nth-child(6){color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important}

 /* FINAL mobile layout: four fields in a strict 2-column x 2-row grid */
 .sf-customer-profiles.row{display:block!important;width:100%!important;max-width:100%!important;margin-left:0!important;margin-right:0!important;overflow:hidden!important;box-sizing:border-box!important}
 .sf-customer-profiles>.col-12{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;padding-left:0!important;padding-right:0!important;box-sizing:border-box!important}
 .sf-customer-profiles .sf-profile-table-wrap{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;margin:0!important;padding:0!important;overflow:hidden!important;box-sizing:border-box!important}
 .sf-customer-profiles #show_profile_table{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;margin:0!important;padding:0!important;table-layout:fixed!important;box-sizing:border-box!important;overflow:hidden!important}
 .sf-customer-profiles #show_profile_table tbody{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;box-sizing:border-box!important}
 .sf-customer-profiles #show_profile_table tbody tr{
   display:grid!important;grid-template-columns:repeat(2,minmax(0,1fr))!important;
   grid-auto-flow:row!important;align-items:stretch!important;
   width:100%!important;max-width:100%!important;min-width:0!important;
   margin:0 0 12px!important;padding:9px!important;gap:8px!important;
   box-sizing:border-box!important;overflow:hidden!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td{
   display:flex!important;flex:initial!important;float:none!important;position:static!important;
   grid-column:auto!important;grid-row:auto!important;
   width:100%!important;min-width:0!important;max-width:100%!important;
   height:auto!important;min-height:74px!important;margin:0!important;padding:9px 8px!important;
   box-sizing:border-box!important;overflow:hidden!important;
   white-space:normal!important;overflow-wrap:anywhere!important;word-break:break-word!important;
   text-align:right!important;align-items:flex-start!important;justify-content:center!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2),
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3),
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4),
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5){grid-column:auto!important;grid-row:auto!important;width:100%!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:before{
   display:block!important;max-width:100%!important;margin:0 0 5px!important;
   white-space:normal!important;overflow-wrap:anywhere!important;font-size:.72rem!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2){grid-column:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3){grid-column:2!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4){grid-column:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5){grid-column:2!important}
}



/* Last-mile mobile fix: constrain both grid columns and every nested value */
@media screen and (max-width:767.98px){
 .sf-customer-profiles,.sf-customer-profiles *{box-sizing:border-box!important}
 .sf-customer-profiles.row,.sf-customer-profiles.row>.col-12,.sf-customer-profiles .sf-profile-table-wrap,
 .sf-customer-profiles #show_profile_table,.sf-customer-profiles #show_profile_table tbody,
 .sf-customer-profiles #show_profile_table tbody tr{
  width:100%!important;max-width:100%!important;min-width:0!important;
  margin-inline:0!important;overflow-x:hidden!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr{
  display:grid!important;direction:ltr!important;
  grid-template-columns:minmax(0,50%) minmax(0,50%)!important;
  grid-template-rows:auto auto!important;gap:0!important;padding:0!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td{
  display:flex!important;direction:rtl!important;flex-direction:column!important;
  width:100%!important;min-width:0!important;max-width:100%!important;
  grid-column:auto!important;float:none!important;position:static!important;
  padding:8px 7px!important;margin:0!important;overflow:hidden!important;
  white-space:normal!important;overflow-wrap:anywhere!important;word-break:break-word!important;
  text-align:right!important;align-items:flex-start!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2){grid-column:2!important;grid-row:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3){grid-column:1!important;grid-row:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4){grid-column:2!important;grid-row:2!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5){grid-column:1!important;grid-row:2!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr>td *{
  display:block!important;width:auto!important;min-width:0!important;max-width:100%!important;
  white-space:normal!important;overflow-wrap:anywhere!important;word-break:break-word!important;
  text-overflow:clip!important;overflow:hidden!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:before{
  width:100%!important;max-width:100%!important;white-space:normal!important;overflow-wrap:anywhere!important;
 }
}

/* Tight edge-to-edge 2x2 profile usage cells on mobile: no horizontal scroll */
@media screen and (max-width:767.98px){
 html,body{overflow-x:hidden!important}
 .sf-customer-profiles.row{
  display:block!important;width:100%!important;max-width:100%!important;
  margin:0!important;padding:12px 8px!important;box-sizing:border-box!important;
  overflow:hidden!important;
 }
 .sf-customer-profiles.row>.col-12{
  display:block!important;width:100%!important;max-width:100%!important;
  margin:0!important;padding:0!important;box-sizing:border-box!important;overflow:hidden!important;
 }
 .sf-customer-profiles .sf-profile-table-wrap{
  display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;
  margin:0!important;padding:0!important;overflow:hidden!important;box-sizing:border-box!important;
 }
 .sf-customer-profiles #show_profile_table,
 .sf-customer-profiles #show_profile_table tbody{
  display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;
  margin:0!important;padding:0!important;table-layout:fixed!important;box-sizing:border-box!important;
  overflow:hidden!important;
 }
 .sf-customer-profiles #show_profile_table thead{display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr{
  display:grid!important;grid-template-columns:repeat(2,minmax(0,1fr))!important;
  grid-template-rows:auto auto!important;grid-auto-flow:row!important;
  gap:0!important;width:100%!important;max-width:100%!important;min-width:0!important;
  margin:0 0 10px!important;padding:0!important;box-sizing:border-box!important;
  overflow:hidden!important;border:1px solid rgba(165,200,235,.28)!important;border-radius:14px!important;
  background:rgba(26,55,83,.98)!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td{
  display:flex!important;flex-direction:column!important;align-items:flex-start!important;justify-content:center!important;
  float:none!important;position:static!important;transform:none!important;
  grid-column:auto!important;grid-row:auto!important;
  width:100%!important;min-width:0!important;max-width:100%!important;height:auto!important;min-height:66px!important;
  margin:0!important;padding:9px 10px!important;box-sizing:border-box!important;
  border:0!important;border-radius:0!important;border-bottom:1px solid rgba(185,210,238,.18)!important;
  background:rgba(35,67,98,.94)!important;color:#f2f7ff!important;-webkit-text-fill-color:#f2f7ff!important;
  white-space:normal!important;overflow:hidden!important;overflow-wrap:anywhere!important;word-break:break-word!important;
  text-align:right!important;font-size:.82rem!important;line-height:1.45!important;
 }
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(2){grid-column:1!important;grid-row:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(3){grid-column:2!important;grid-row:1!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(4){grid-column:1!important;grid-row:2!important;color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:nth-child(5){grid-column:2!important;grid-row:2!important}
 .sf-customer-profiles #show_profile_table tbody tr>td:before{
  display:block!important;max-width:100%!important;margin:0 0 4px!important;
  color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;
  font-size:.70rem!important;font-weight:850!important;white-space:normal!important;overflow-wrap:anywhere!important;
 }
}


/* Final phone containment: profile table must fit the viewport, no horizontal pan */
@media screen and (max-width:767.98px){
 html,body{max-width:100%!important;overflow-x:hidden!important}
 .sf-customer-profiles,.sf-customer-profiles *{box-sizing:border-box!important}
 .sf-customer-profiles{width:100%!important;max-width:100%!important;min-width:0!important;overflow:hidden!important}
 .sf-customer-profiles>.col-12,.sf-customer-profiles .sf-profile-table-wrap{width:100%!important;max-width:100%!important;min-width:0!important;overflow:hidden!important;padding-left:0!important;padding-right:0!important}
 .sf-customer-profiles .sf-profile-table-wrap{display:block!important}
 .sf-customer-profiles #show_profile_table{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;table-layout:fixed!important;overflow:hidden!important;margin:0!important}
 .sf-customer-profiles #tbodyStatusTable{display:block!important;width:100%!important;max-width:100%!important;min-width:0!important;overflow:hidden!important}
 .sf-customer-profiles #tbodyStatusTable>tr{display:grid!important;direction:rtl!important;grid-template-columns:minmax(0,1fr) minmax(0,1fr)!important;width:100%!important;max-width:100%!important;min-width:0!important;overflow:hidden!important;margin:0 0 10px!important;padding:0!important;gap:0!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td{display:flex!important;float:none!important;width:auto!important;min-width:0!important;max-width:100%!important;overflow:hidden!important;white-space:normal!important;overflow-wrap:anywhere!important;word-break:break-word!important;padding:9px 8px!important;margin:0!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(1){display:none!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2){grid-column:1!important;grid-row:1!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3){grid-column:2!important;grid-row:1!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4){grid-column:1!important;grid-row:2!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5){grid-column:2!important;grid-row:2!important}
 #ovl-usage-pager{max-width:100%!important;overflow:hidden!important;flex-wrap:wrap!important}
}

{/literal}
</style>
<style>
{literal}
/* OVL authoritative profile usage layout: 10 rows/page + touching 2x2 cells */
.sf-customer-profiles,
.sf-customer-profiles .col-12,
.sf-customer-profiles .sf-profile-table-wrap,
.sf-customer-profiles #show_profile_table,
.sf-customer-profiles #tbodyStatusTable{width:100%!important;max-width:100%!important;min-width:0!important;box-sizing:border-box!important}
.sf-customer-profiles{overflow:hidden!important}
.sf-customer-profiles .sf-profile-table-wrap{overflow:hidden!important;margin:0!important;padding:0!important}
.sf-customer-profiles #show_profile_table{display:block!important;table-layout:fixed!important;border-spacing:0!important;overflow:hidden!important}
.sf-customer-profiles #show_profile_table thead{display:none!important}
.sf-customer-profiles #tbodyStatusTable{display:block!important;overflow:hidden!important}
.sf-customer-profiles #tbodyStatusTable>tr{
 display:grid!important;direction:ltr!important;
 grid-template-columns:minmax(0,1fr) minmax(0,1fr)!important;
 grid-template-rows:minmax(66px,auto) minmax(66px,auto)!important;
 gap:0!important;width:100%!important;max-width:100%!important;min-width:0!important;
 margin:0 0 10px!important;padding:0!important;overflow:hidden!important;
 border:1px solid rgba(165,200,235,.25)!important;border-radius:13px!important;
 background:rgba(26,55,83,.98)!important;box-sizing:border-box!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td{
 display:flex!important;flex-direction:column!important;justify-content:center!important;align-items:flex-start!important;
 float:none!important;position:static!important;transform:none!important;
 width:100%!important;min-width:0!important;max-width:100%!important;height:auto!important;
 grid-column:auto!important;grid-row:auto!important;margin:0!important;padding:9px 10px!important;
 box-sizing:border-box!important;overflow:hidden!important;white-space:normal!important;
 overflow-wrap:anywhere!important;word-break:break-word!important;text-overflow:clip!important;
 text-align:right!important;direction:rtl!important;line-height:1.45!important;
 background:rgba(35,67,98,.94)!important;color:#f2f7ff!important;
 -webkit-text-fill-color:#f2f7ff!important;border:0!important;border-radius:0!important;
 border-bottom:1px solid rgba(185,210,238,.18)!important;font-size:.86rem!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(1){display:none!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2){grid-column:2!important;grid-row:1!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3){grid-column:1!important;grid-row:1!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4){grid-column:2!important;grid-row:2!important;color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5){grid-column:1!important;grid-row:2!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:before{
 display:block!important;width:100%!important;max-width:100%!important;margin:0 0 5px!important;
 color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;font-size:.72rem!important;font-weight:850!important;
 white-space:normal!important;overflow-wrap:anywhere!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2):before{content:'آخرین اتصال'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3):before{content:'نوع سرویس'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4):before{content:'میزان مصرف (MB)'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5):before{content:'سرور'}
.sf-customer-profiles #tbodyStatusTable>tr>td *{max-width:100%!important;min-width:0!important;white-space:normal!important;overflow-wrap:anywhere!important}
#ovl-usage-pager{display:flex!important;max-width:100%!important;overflow:hidden!important;flex-wrap:wrap!important;justify-content:center!important}
@media(max-width:767.98px){
 .sf-customer-profiles{padding:10px 6px!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td{padding:8px 7px!important;font-size:.8rem!important}
}
{/literal}
</style>
<style>
{literal}
/* Compact four-column usage rows: all fields visible, no horizontal overflow */
.sf-customer-profiles,
.sf-customer-profiles>.col-12,
.sf-customer-profiles .sf-profile-table-wrap,
.sf-customer-profiles #show_profile_table,
.sf-customer-profiles #tbodyStatusTable,
.sf-customer-profiles #ovl-usage-pager{
 width:100%!important;max-width:100%!important;min-width:0!important;
 box-sizing:border-box!important;overflow-x:hidden!important
}
.sf-customer-profiles{overflow:hidden!important}
.sf-customer-profiles .sf-profile-table-wrap{padding:0!important;margin:0!important}
.sf-customer-profiles #show_profile_table{display:block!important;table-layout:fixed!important;border-spacing:0!important}
.sf-customer-profiles #show_profile_table thead{display:none!important}
.sf-customer-profiles #tbodyStatusTable{display:block!important}
.sf-customer-profiles #tbodyStatusTable>tr{
 display:grid!important;direction:rtl!important;
 grid-template-columns:repeat(4,minmax(0,1fr))!important;
 gap:0!important;width:100%!important;max-width:100%!important;min-width:0!important;
 margin:0 0 8px!important;padding:0!important;overflow:hidden!important;
 border:1px solid rgba(165,200,235,.25)!important;border-radius:12px!important;
 background:rgba(26,55,83,.98)!important;box-sizing:border-box!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td{
 display:flex!important;flex-direction:column!important;justify-content:center!important;align-items:center!important;
 grid-column:auto!important;grid-row:1!important;float:none!important;position:static!important;
 width:100%!important;min-width:0!important;max-width:100%!important;height:auto!important;
 margin:0!important;padding:9px 4px!important;box-sizing:border-box!important;overflow:hidden!important;
 white-space:normal!important;overflow-wrap:anywhere!important;word-break:break-word!important;
 text-align:center!important;direction:rtl!important;line-height:1.35!important;font-size:.78rem!important;
 background:rgba(35,67,98,.94)!important;color:#f2f7ff!important;
 -webkit-text-fill-color:#f2f7ff!important;border:0!important;
 border-left:1px solid rgba(185,210,238,.15)!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(1){display:none!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2){grid-column:1!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3){grid-column:2!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4){grid-column:3!important;color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5){grid-column:4!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:before{
 display:block!important;width:100%!important;max-width:100%!important;margin:0 0 5px!important;
 color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;font-size:.66rem!important;
 font-weight:850!important;white-space:normal!important;overflow-wrap:anywhere!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2):before{content:'آخرین اتصال'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3):before{content:'نوع سرویس'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4):before{content:'مصرف MB'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5):before{content:'سرور'}
.sf-customer-profiles #tbodyStatusTable>tr>td *{max-width:100%!important;min-width:0!important;white-space:normal!important;overflow-wrap:anywhere!important}
#ovl-usage-pager{
 display:flex!important;direction:rtl!important;flex-wrap:nowrap!important;
 align-items:center!important;justify-content:center!important;gap:8px!important;
 width:100%!important;max-width:100%!important;min-width:0!important;
 overflow:hidden!important;margin:12px auto!important;padding:8px!important;
 box-sizing:border-box!important
}
#ovl-usage-pager .ovl-usage-page{
 display:inline-flex!important;flex:0 1 auto!important;align-items:center!important;justify-content:center!important;
 min-width:0!important;max-width:45%!important;height:38px!important;padding:6px 12px!important;
 white-space:nowrap!important;font-size:.82rem!important;box-sizing:border-box!important
}
#ovl-usage-pager .ovl-usage-page.active{flex:0 0 auto!important;max-width:34%!important}
@media(max-width:767.98px){
 .sf-customer-profiles{padding:9px 5px!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td{padding:8px 2px!important;font-size:.69rem!important}
 .sf-customer-profiles #tbodyStatusTable>tr>td:before{font-size:.59rem!important}
 #ovl-usage-pager .ovl-usage-page{height:34px!important;padding:5px 8px!important;font-size:.74rem!important}
}
{/literal}
</style>

      <div class="row shadow-lg pt-3 rounded bg-white mt-4 sf-session-history">
        <div class="col-12">
          <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 px-2 pb-3">
            <div><h5 class="mb-1">تاریخچه اتصال و مصرف</h5><small class="text-muted">هر ردیف یک نشست ثبت‌شده است؛ واحد مصرف MB (مگابایت) است.</small></div>
            <span class="badge bg-light text-dark">آخرین ۵۰۰ رکورد</span>
          </div>
          <input type="hidden" id="ovl-session-history-cid" value="{$history_cid}">
          <div class="table-responsive sf-session-history-wrap">
            <table class="table table-hover align-middle mb-0">
              <thead class="table-dark"><tr><th>#</th><th>زمان شروع</th><th>زمان پایان / آخرین ثبت</th><th>پروتکل</th><th>سرور</th><th>مصرف کل</th><th>وضعیت</th></tr></thead>
              <tbody id="ovlSessionHistoryBody"><tr><td colspan="7" class="text-center text-muted py-4">در حال دریافت تاریخچه…</td></tr></tbody>
            </table>
          </div>
        </div>
      </div>
      <div class="row shadow-lg pt-3 rounded bg-white d-none" id="CustomerDataUsageChartDiv" style="border-radius:2.25rem !important;">
        
    </div>
      {/if}
    </div>
    
    {literal}
      <script type="text/javascript">
    {/literal}
        {$date_echo_jquery}
    {literal}
            var pd_start = $("#date_start").persianDatepicker();
            pd_start.options = {
              format: 'YYYY/MM/DD',
            };
            //console.log(pd_start.options);
            pd_start.setDate(date_start_from_php);

            var pd_end = $("#date_end").persianDatepicker();
            pd_end.options = {
              format: 'YYYY/MM/DD',
            };
            //console.log(pd_end.options);
            pd_end.setDate(date_end_from_php);
    {/literal}
    {literal}
      </script>
    {/literal}
    {literal}
      <script type="text/javascript">
        $(document).ready(function() {
          $("#date_start").pDatepicker({
            observer: true,
            initialValue: false,
            initialValueType: 'persian',
            autoClose: true,
            format: 'YYYY/MM/DD',
            altField: ".unix-date-start"
          });
          $("#date_end").pDatepicker({
            observer: true,
            initialValue: false,
            initialValueType: 'persian',
            autoClose: true,
            format: 'YYYY/MM/DD',
            altField: ".unix-date-end"
          });
       
      var listcusfromphp = 
      {/literal}

      {$AllCUstomer}

      {literal}
          ;
          
        $( "#reagent" ).autocomplete({
          source: listcusfromphp,
          select: function(event, ui) {
            $("#reagent_id").val(ui.item.id);
          }
        }); //.val('baseri').data('autocomplete')._trigger('select')


        
        $('#reagent').on('keyup', function() {
          var get_label = $("#reagent").val();
          if(listcusfromphp.hasOwnProperty(get_label)){

              //console.log(get_label);
            } else{
              //console.log('Key is not exist in Object!');
              $("#reagent_id").val('');
            }

        });
        



       
        });

      </script>

    {/literal}
    {if $form == 'form-edit-customer'}
    <script src="asset/js/userstatus.js?v=20261227-online-failclosed1"></script>
    <script src="asset/js/sessionhistory.js?v=20261226-strictproto1"></script>
    {/if}
    <script src="asset/js/adduser.js?v=20261225-wgselect3"></script>
    {include file="layout/modal.adduser.tpl"}
    {include file="global/footer.tpl"}
    
    
    


<style>
{literal}
/* FINAL: subscriber usage table only — compact 2x2 cards, no horizontal scroll */
.sf-customer-profiles,
.sf-customer-profiles>.col-12,
.sf-customer-profiles .sf-profile-table-wrap,
.sf-customer-profiles #show_profile_table,
.sf-customer-profiles #tbodyStatusTable,
#ovl-usage-pager {
  box-sizing:border-box!important; width:100%!important; max-width:100%!important;
  min-width:0!important; overflow-x:hidden!important;
}
.sf-customer-profiles {overflow:hidden!important}
.sf-customer-profiles>.col-12 {padding-left:0!important;padding-right:0!important}
.sf-customer-profiles .sf-profile-table-wrap {display:block!important;margin:0!important;padding:0!important}
.sf-customer-profiles #show_profile_table {
  display:block!important; table-layout:fixed!important; margin:0!important;
  padding:0!important; border:0!important; border-spacing:0!important;
}
.sf-customer-profiles #show_profile_table thead {display:none!important}
.sf-customer-profiles #tbodyStatusTable {display:block!important}
.sf-customer-profiles #tbodyStatusTable>tr {
  display:grid!important; direction:rtl!important;
  grid-template-columns:repeat(2,minmax(0,1fr))!important;
  grid-auto-rows:minmax(66px,auto)!important; gap:0!important;
  width:100%!important; max-width:100%!important; min-width:0!important;
  margin:0 0 9px!important; padding:0!important; overflow:hidden!important;
  box-sizing:border-box!important; border:1px solid rgba(165,200,235,.24)!important;
  border-radius:12px!important; background:rgba(25,54,83,.96)!important;
}
.sf-customer-profiles #tbodyStatusTable>tr>td {
  display:flex!important; flex-direction:column!important;
  justify-content:center!important; align-items:center!important;
  float:none!important; position:static!important;
  width:100%!important; min-width:0!important; max-width:100%!important;
  height:auto!important; margin:0!important; padding:9px 5px!important;
  box-sizing:border-box!important; overflow:hidden!important;
  white-space:normal!important; overflow-wrap:anywhere!important; word-break:break-word!important;
  text-align:center!important; direction:rtl!important; line-height:1.35!important;
  font-size:.82rem!important; color:#f2f7ff!important;
  -webkit-text-fill-color:#f2f7ff!important;
  background:rgba(35,67,98,.94)!important;
  border:0!important; border-left:1px solid rgba(185,210,238,.15)!important;
  border-bottom:1px solid rgba(185,210,238,.15)!important;
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(1){display:none!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2){grid-column:1!important;grid-row:1!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3){grid-column:2!important;grid-row:1!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4){
  grid-column:1!important;grid-row:2!important;
  color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5){grid-column:2!important;grid-row:2!important}
.sf-customer-profiles #tbodyStatusTable>tr>td:before {
  display:block!important; width:100%!important; margin:0 0 5px!important;
  color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;
  font-size:.69rem!important;font-weight:850!important;white-space:normal!important;
}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(2):before{content:'آخرین اتصال'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(3):before{content:'نوع سرویس'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(4):before{content:'میزان مصرف (MB)'}
.sf-customer-profiles #tbodyStatusTable>tr>td:nth-child(5):before{content:'سرور'}
.sf-customer-profiles #tbodyStatusTable>tr>td * {
  max-width:100%!important;min-width:0!important;white-space:normal!important;overflow-wrap:anywhere!important
}
/* Numbered pagination with arrows, constrained to one line */
#ovl-usage-pager {
  display:flex!important; direction:rtl!important; flex-flow:row nowrap!important;
  align-items:center!important; justify-content:center!important; gap:5px!important;
  margin:12px auto!important; padding:7px 4px!important;
  border:1px solid rgba(151,190,230,.22)!important; border-radius:13px!important;
  background:rgba(8,25,47,.62)!important; overflow:hidden!important;
}
#ovl-usage-pager .ovl-usage-page {
  display:inline-flex!important; flex:0 1 34px!important;
  align-items:center!important; justify-content:center!important;
  min-width:0!important; width:34px!important; max-width:34px!important;
  height:35px!important; padding:4px 2px!important; margin:0!important;
  border:1px solid rgba(166,201,235,.25)!important; border-radius:9px!important;
  background:rgba(48,83,119,.75)!important; color:#eaf4ff!important;
  -webkit-text-fill-color:#eaf4ff!important; font-size:.78rem!important;
  line-height:1!important; white-space:nowrap!important; box-sizing:border-box!important;
}
#ovl-usage-pager .ovl-usage-page.active {
  background:#8fc2f4!important;color:#102b49!important;-webkit-text-fill-color:#102b49!important;
}
#ovl-usage-pager .ovl-usage-page.is-arrow {font-size:1.2rem!important;font-weight:900!important}
#ovl-usage-pager .ovl-usage-page:disabled {opacity:.35!important}
#ovl-usage-pager .ovl-usage-ellipsis {flex:0 0 auto!important;color:#c1d5eb!important;padding:0 1px!important}
@media(max-width:767.98px) {
  .sf-customer-profiles {padding:10px 7px!important}
  .sf-customer-profiles #tbodyStatusTable>tr {grid-template-columns:repeat(2,minmax(0,1fr))!important}
  .sf-customer-profiles #tbodyStatusTable>tr>td {padding:8px 3px!important;font-size:.73rem!important}
  .sf-customer-profiles #tbodyStatusTable>tr>td:before {font-size:.63rem!important}
  #ovl-usage-pager {gap:3px!important;padding:6px 2px!important}
  #ovl-usage-pager .ovl-usage-page {width:30px!important;max-width:30px!important;flex-basis:30px!important;height:32px!important;font-size:.72rem!important}
}
{/literal}
</style>


<style>{literal}
/* Pagination controls: fixed single-line, clickable and centered */
#ovl-usage-pager{
 display:flex!important;direction:rtl!important;flex-wrap:nowrap!important;
 align-items:center!important;justify-content:center!important;gap:6px!important;
 width:100%!important;max-width:100%!important;min-width:0!important;
 height:auto!important;overflow:hidden!important;white-space:nowrap!important;
 padding:8px 4px!important;margin:14px auto 4px!important;box-sizing:border-box!important;
 position:relative!important;z-index:5!important;pointer-events:auto!important;
}
#ovl-usage-pager .ovl-usage-page{
 display:inline-flex!important;flex:0 0 36px!important;width:36px!important;min-width:36px!important;
 max-width:36px!important;height:38px!important;align-items:center!important;justify-content:center!important;
 padding:0!important;margin:0!important;cursor:pointer!important;pointer-events:auto!important;
 border:1px solid rgba(166,201,235,.35)!important;border-radius:10px!important;
 background:#244766!important;color:#f4f8ff!important;-webkit-text-fill-color:#f4f8ff!important;
 font-weight:850!important;line-height:1!important;box-sizing:border-box!important;
}
#ovl-usage-pager .ovl-usage-page.active{background:#8fc2f4!important;color:#102b49!important;-webkit-text-fill-color:#102b49!important}
#ovl-usage-pager .ovl-usage-page:disabled{opacity:.38!important;cursor:default!important}
#ovl-usage-pager .ovl-usage-ellipsis{flex:0 0 auto!important;color:#c5d9ee!important}
@media(max-width:767.98px){
 #ovl-usage-pager{gap:4px!important;padding:7px 2px!important}
 #ovl-usage-pager .ovl-usage-page{flex-basis:32px!important;width:32px!important;min-width:32px!important;max-width:32px!important;height:34px!important}
}
{/literal}</style>

<style>
{literal}
/* FINAL COLUMN-ONLY OVERRIDE: all four fields in ONE horizontal row */
.sf-customer-profiles #show_profile_table,
.sf-customer-profiles #tbodyStatusTable {
  display:block!important;
  width:100%!important;
  max-width:100%!important;
  min-width:0!important;
}
.sf-customer-profiles #tbodyStatusTable > tr {
  display:grid!important;
  grid-template-columns:repeat(4,minmax(0,1fr))!important;
  grid-template-rows:minmax(66px,auto)!important;
  grid-template-areas:"date service usage server"!important;
  align-items:stretch!important;
  justify-items:stretch!important;
  width:100%!important;
  max-width:100%!important;
  min-width:0!important;
  gap:0!important;
  padding:0!important;
  margin:0 0 10px!important;
  box-sizing:border-box!important;
  overflow:hidden!important;
}
.sf-customer-profiles #tbodyStatusTable > tr > td {
  display:flex!important;
  flex-direction:column!important;
  align-items:center!important;
  justify-content:center!important;
  width:100%!important;
  min-width:0!important;
  max-width:100%!important;
  height:auto!important;
  margin:0!important;
  padding:7px 2px!important;
  box-sizing:border-box!important;
  float:none!important;
  position:static!important;
  transform:none!important;
  white-space:normal!important;
  overflow:hidden!important;
  overflow-wrap:anywhere!important;
  word-break:break-word!important;
  text-align:center!important;
  font-size:.72rem!important;
  line-height:1.25!important;
}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(1) {display:none!important}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(2) {grid-area:date!important}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(3) {grid-area:service!important}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(4) {
  grid-area:usage!important;
  color:#9af0c8!important;
  -webkit-text-fill-color:#9af0c8!important;
  font-weight:900!important;
}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(5) {grid-area:server!important}
.sf-customer-profiles #tbodyStatusTable > tr > td:before {
  display:block!important;
  width:100%!important;
  margin:0 0 5px!important;
  color:#b9d1e9!important;
  -webkit-text-fill-color:#b9d1e9!important;
  font-size:.62rem!important;
  font-weight:850!important;
  line-height:1.2!important;
  white-space:normal!important;
}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(2):before {content:'آخرین اتصال'}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(3):before {content:'نوع سرویس'}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(4):before {content:'مصرف (MB)'}
.sf-customer-profiles #tbodyStatusTable > tr > td:nth-child(5):before {content:'سرور'}
@media(max-width:767.98px) {
  .sf-customer-profiles #tbodyStatusTable > tr {
    grid-template-columns:repeat(4,minmax(0,1fr))!important;
    grid-template-rows:minmax(62px,auto)!important;
    grid-template-areas:"date service usage server"!important;
  }
  .sf-customer-profiles #tbodyStatusTable > tr > td {
    padding:6px 1px!important;
    font-size:.61rem!important;
    line-height:1.2!important;
  }
  .sf-customer-profiles #tbodyStatusTable > tr > td:before {
    font-size:.55rem!important;
    margin-bottom:4px!important;
  }
}
{/literal}
</style>

<style>
{literal}
/* LAST-WORD OVERRIDE: one horizontal flex row, four equal cells */
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr {
  display:flex!important;
  flex-flow:row nowrap!important;
  direction:rtl!important;
  align-items:stretch!important;
  justify-content:stretch!important;
  width:100%!important;
  max-width:100%!important;
  min-width:0!important;
  height:auto!important;
  gap:0!important;
  margin:0 0 9px!important;
  padding:0!important;
  overflow:hidden!important;
  box-sizing:border-box!important;
}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td {
  display:flex!important;
  flex:1 1 25%!important;
  flex-grow:1!important;
  flex-shrink:1!important;
  flex-basis:25%!important;
  width:25%!important;
  min-width:0!important;
  max-width:25%!important;
  float:none!important;
  position:static!important;
  inset:auto!important;
  transform:none!important;
  grid-area:auto!important;
  grid-column:auto!important;
  grid-row:auto!important;
  order:initial!important;
  align-items:center!important;
  justify-content:center!important;
  flex-direction:column!important;
  padding:7px 2px!important;
  margin:0!important;
  box-sizing:border-box!important;
  white-space:normal!important;
  overflow:hidden!important;
  overflow-wrap:anywhere!important;
  word-break:break-word!important;
  text-align:center!important;
  font-size:.72rem!important;
  line-height:1.25!important;
}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(1) {
  display:none!important;
}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(2) {order:1!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(3) {order:2!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(4) {
  order:3!important;color:#9af0c8!important;-webkit-text-fill-color:#9af0c8!important;font-weight:900!important;
}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(5) {order:4!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:before {
  display:block!important;width:100%!important;max-width:100%!important;
  margin:0 0 4px!important;color:#b9d1e9!important;-webkit-text-fill-color:#b9d1e9!important;
  font-size:.62rem!important;font-weight:850!important;line-height:1.2!important;
  white-space:normal!important;overflow-wrap:anywhere!important;text-align:center!important;
}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(2):before {content:'آخرین اتصال'!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(3):before {content:'نوع سرویس'!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(4):before {content:'مصرف MB'!important}
html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:nth-child(5):before {content:'سرور'!important}
@media(max-width:767.98px) {
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td {
    flex:1 1 25%!important;flex-basis:25%!important;width:25%!important;max-width:25%!important;
    padding:6px 1px!important;font-size:.60rem!important;line-height:1.2!important;
  }
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:before {
    font-size:.53rem!important;margin-bottom:3px!important;
  }
}
{/literal}
</style>

<style>
{literal}
/* Mobile only: remove inter-column gaps and lock the four cells to viewport width */
@media(max-width:767.98px) {
  html, body {
    overflow-x:hidden!important;
    max-width:100%!important;
  }
  html body .sf-customer-profiles,
  html body .sf-customer-profiles #show_profile_table,
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable {
    width:100%!important;
    max-width:100%!important;
    min-width:0!important;
    overflow-x:hidden!important;
    box-sizing:border-box!important;
  }
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr {
    display:flex!important;
    flex-flow:row nowrap!important;
    direction:rtl!important;
    width:100%!important;
    max-width:100%!important;
    min-width:0!important;
    gap:0!important;
    column-gap:0!important;
    padding:0!important;
    margin-left:0!important;
    margin-right:0!important;
    box-sizing:border-box!important;
    overflow:hidden!important;
  }
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td {
    flex:0 0 25%!important;
    width:25%!important;
    min-width:0!important;
    max-width:25%!important;
    padding-left:0!important;
    padding-right:0!important;
    margin-left:0!important;
    margin-right:0!important;
    border-left-width:0!important;
    border-right-width:0!important;
    box-sizing:border-box!important;
    overflow:hidden!important;
    white-space:normal!important;
    overflow-wrap:anywhere!important;
    word-break:break-word!important;
    font-size:clamp(9px,2.55vw,12px)!important;
  }
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:before {
    font-size:clamp(8px,2.2vw,10px)!important;
    margin-left:0!important;
    margin-right:0!important;
  }
}
{/literal}
</style>

<style>
{literal}
/* Desktop only: slightly larger, more readable usage-table typography */
@media(min-width:768px) {
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td {
    font-size: .86rem!important;
    line-height: 1.4!important;
  }
  html body .sf-customer-profiles #show_profile_table tbody#tbodyStatusTable > tr > td:before {
    font-size: .74rem!important;
    line-height: 1.35!important;
  }
}
{/literal}
</style>
