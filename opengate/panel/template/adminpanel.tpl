{include file="global/header.tpl"}

<div class="settings-page container-fluid">
    <header class="settings-hero">
        <div class="settings-hero-copy">
            <div class="settings-breadcrumb"><i class="bi bi-house-door"></i><span>مدیریت سامانه</span><i class="bi bi-chevron-left"></i><strong>تنظیمات</strong></div>
            <div class="settings-heading-row"><span class="settings-heading-icon"><i class="bi bi-sliders2-vertical"></i></span><div><h1>تنظیمات سرور</h1><p>مرکز یکپارچه مدیریت زیرساخت، دسترسی‌ها و سلامت OpenGate</p></div></div>
        </div>
        <div class="settings-hero-meta"><span class="settings-live-dot"></span><span>پنل مدیریت</span><span class="settings-meta-divider"></span><span><i class="bi bi-shield-check"></i> دسترسی امن</span></div>
    </header>

<nav class="settings-topnav nav" id="settingsSidebar" aria-label="بخش‌های تنظیمات"><a class="settings-nav-link" href="dashboard"><i class="bi bi-speedometer2"></i><span>داشبورد</span></a>
<a class="nav-link settings-nav-link active" href="#serverlist" id="serverlist-tab" data-bs-toggle="tab" data-bs-target="#serverlist" role="tab" aria-controls="serverlist" aria-selected="true"><i class="bi bi-server"></i><span>تنظیمات سرور</span></a>
<a class="nav-link settings-nav-link" href="#ras" id="ras-tab" data-bs-toggle="tab" data-bs-target="#ras" role="tab" aria-controls="ras" aria-selected="false"><i class="bi bi-diagram-3"></i><span>تنظیمات RAS</span></a>
<a class="nav-link settings-nav-link" href="#protocols" id="protocols-tab" data-bs-toggle="tab" data-bs-target="#protocols" role="tab" aria-controls="protocols" aria-selected="false"><i class="bi bi-router"></i><span>پروتکل‌ها و شبکه</span></a>
<a class="nav-link settings-nav-link" href="#security" id="security-tab" data-bs-toggle="tab" data-bs-target="#security" role="tab" aria-controls="security" aria-selected="false"><i class="bi bi-shield-lock"></i><span>امنیت و نشست‌ها</span></a>
<a class="nav-link settings-nav-link" href="#audit" id="audit-tab" data-bs-toggle="tab" data-bs-target="#audit" role="tab" aria-controls="audit" aria-selected="false"><i class="bi bi-journal-text"></i><span>گزارش فعالیت</span></a>
<a class="nav-link settings-nav-link" href="#general" id="general-tab" data-bs-toggle="tab" data-bs-target="#general" role="tab" aria-controls="general" aria-selected="false"><i class="bi bi-sliders"></i><span>تنظیمات عمومی</span></a>
<a class="nav-link settings-nav-link" href="#database" id="database-tab" data-bs-toggle="tab" data-bs-target="#database" role="tab" aria-controls="database" aria-selected="false"><i class="bi bi-database"></i><span>دیتابیس و بکاپ</span></a>
<a class="nav-link settings-nav-link" href="#monitoring" id="monitoring-tab" data-bs-toggle="tab" data-bs-target="#monitoring" role="tab" aria-controls="monitoring" aria-selected="false"><i class="bi bi-activity"></i><span>مانیتورینگ</span></a>
<a class="nav-link settings-nav-link" href="#maintenance" id="maintenance-tab" data-bs-toggle="tab" data-bs-target="#maintenance" role="tab" aria-controls="maintenance" aria-selected="false"><i class="bi bi-tools"></i><span>نگهداری و آرشیو</span></a>
<a class="nav-link settings-nav-link" href="#notifications" id="notifications-tab" data-bs-toggle="tab" data-bs-target="#notifications" role="tab" aria-controls="notifications" aria-selected="false"><i class="bi bi-bell"></i><span>اعلان‌ها</span></a>
<a class="nav-link settings-nav-link" href="#brand" id="brand-tab" data-bs-toggle="tab" data-bs-target="#brand" role="tab"><i class="bi bi-palette"></i><span>هویت و لوگوی سایت</span></a></nav>
    <div class="settings-layout">
        <main class="settings-main">
            
            <div class="tab-content" id="tab-setting-main">
                <div class="tab-pane fade" id="tunnel" role="tabpanel" aria-labelledby="tunnel-tab" hidden>
                    <div class="row pt-4">
                        <div class="col">
                            <div class="row pb-3">
                                <div class="col-3">
                                    <input type="text" class="form-control" placeholder="ip" aria-label="ip" id="ip" tabindex="1">
                                </div>
                                <div class="col-3">
                                    <input type="text" class="form-control" placeholder="domain" aria-label="domain" id="domain" tabindex="2">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="name" aria-label="name" id="name" tabindex="3">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="port" aria-label="port" id="port" tabindex="4">
                                </div>
                                <div class="col-1">
                                    <select class="form-select" id="typetun" tabindex="5">
                                        <option value="" selected>type</option>
                                        {foreach from=$tunnel_type_list item=value key=k}
                                        <option value="{$k}">{$value}</option>
                                        {/foreach}
                                    </select>
                                </div>
                                <div class="col-2">
                                    <select class="form-select" id="server" tabindex="6">
                                      <option value="" selected> سرور</option>
                                      {foreach from=$server_list item=value}
                                      <option value="{$value->name}">{$value->name}</option>
                                      {/foreach}
                                    </select>
                                </div>
                                <div class="col-1">
                                    <button class="btn btn-primary" id="addTunnel" tabindex="7">افزودن</button>
                                </div>
                            </div>
        
                            <table class="table table-striped">
                                <thead>
                                    <tr>
                                      <th scope="col">#</th>
                                      <th scope="col">ip</th>
                                      <th scope="col">Domain</th>
                                      <th scope="col">Nik Name</th>
                                      <th scope="col">Port</th>
                                      <th scope="col">Tune Type</th>
                                      <th scope="col">Server</th>
                                      <th scope="col"><i class="bi bi-pencil-square"></i></th>
                                      <th scope="col"><i class="bi bi-trash"></i></th>
                                    </tr>
                                </thead>
                                <tbody class="tbody_tunnel">
                                {foreach $results as $res}
                                    <tr id="{$res->id}">
                                        <td class="tun_id" scope="row">{$res->id}</td>
                                        <td class="tun_ip">{$res->ip|escape}</td>
                                        <td class="tun_domain">{$res->domain|escape}</td>
                                        <td class="tun_name">{$res->name|escape}</td>
                                        <td class="tun_port">{$res->port}</td>
                                        <td class="tun_typetun">{$res->typetun}</td>
                                        <td class="tun_server">{$res->server}</td>
                                        <td><a href="" data="{$res->id}" class="bi bi-pencil-square edit_btn"></a></td>
                                        <td><a href="" data="{$res->id}" class="bi bi-trash delete_btn"></a></td>
                                    </tr>
                                {/foreach}
                                </tbody>
                            </table>
                        </div>
                    </div>
                </div>

                <div class="tab-pane fade show active" id="serverlist" role="tabpanel" aria-labelledby="serverlist-tab">
                    <div class="row pt-4">
                        <div class="col">
                            <div class="row pb-3">
                                <div class="col-2">
                                    <input type="text" class="form-control" placeholder="server ip" aria-label="server_ip" id="server_ip" tabindex="1">
                                </div>
                                <div class="col-2">
                                    <input type="text" class="form-control" placeholder="server domain" aria-label="server_domain" id="server_domain" tabindex="2">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="server name" aria-label="server_name" id="server_name" tabindex="3">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="SSH port" aria-label="ssh_port" id="ssh_port" tabindex="4">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="OVPN port" aria-label="ovpn_port" id="ovpn_port" tabindex="5">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="root user" aria-label="server_user" id="server_user" tabindex="6">
                                </div>
                                <div class="col-1">
                                    <input type="password" class="form-control" placeholder="password" aria-label="server_pass" id="server_pass" autocomplete="new-password" tabindex="7">
                                </div>
                                <div class="col-1">
                                    <input type="text" class="form-control" placeholder="location" aria-label="server_location" id="server_location" tabindex="8">
                                </div>
                                <div class="col-1">
                                    <select class="form-select" id="ovpn_type" tabindex="10">
                                        <option value="" selected>OVPN type</option>
                                        {foreach from=$server_type_list item=value key=k}
                                        <option value="{$k}">{$value}</option>
                                        {/foreach}
                                    </select>
                                </div>
                                
                                <div class="col-1">
                                    <button class="btn btn-primary" id="addServer" tabindex="11">افزودن</button>
                                </div>


                                <div class="server-table-toolbar"><div><h3>فهرست سرورها</h3><p>مشخصات و عملیات هر سرور</p></div><span class="server-count">{$server_list|@count} سرور</span></div>
                                <div class="table-responsive server-table-wrap">
                                <table class="table table-striped server-table">
                                    <thead>
                                        <tr>
                                          <th scope="col">#</th>
                                          <th scope="col">ip</th>
                                          <th scope="col">Domain</th>
                                          <th scope="col">Nik Name</th>
                                          <th scope="col">Ssh Port</th>
                                          <th scope="col">Ovpn Port</th>
                                          <th scope="col">User</th>
                                          <th scope="col">location</th>
                                          <th scope="col">OVPN type</th>
                                          <th scope="col">Rebuild</th>
                                          <th scope="col"><i class="bi bi-pencil-square"></i></th>
                                          <th scope="col"><i class="bi bi-trash"></i></th>
                                        </tr>
                                    </thead>
                                    <tbody class="tbody_server">
                                    {foreach $server_list as $res}
                                        <tr id="{$res->id}" data-server-uuid="{$res->server_uuid|escape}">
                                            <td class="server_id" data-label="#" scope="row">{$res->id}</td>
                                            <td class="server_ip" data-label="IP">{$res->ip|escape}</td>
                                            <td class="server_domain" data-label="دامنه">{$res->domain|escape}</td>
                                            <td class="server_name" data-label="نام سرور">{$res->name|escape}</td>
                                            <td class="server_port" data-label="SSH">{$res->port}</td>
                                            <td class="server_ovpnport" data-label="OpenVPN">{$res->ovpn_port}</td>
                                            <td class="server_user" data-label="کاربر">{$res->user|escape}</td>
                                            <!-- <td class="server_pass" style="-webkit-text-security: square"></td> -->
                                            <td class="server_loc" data-label="موقعیت">{$res->location|escape}</td>
                                            <td class="server_type" data-label="نوع">{$res->type|escape}</td>
                                            <td><a href="" data="{$res->name|escape}" class="bi bi-arrow-counterclockwise rebuild_btn_s"></a></td>
                                            <td><a href="" data="{$res->id}" class="bi bi-pencil-square edit_btn_s"></a></td>
                                            <td><a href="" data="{$res->id}" class="bi bi-trash delete_btn_s"></a></td>
                                        </tr>
                                    {/foreach}
                                    </tbody>
                                </table>
                                </div>


                            </div>
                        </div>
                    </div>
                </div>

                <div class="tab-pane fade" id="ras" role="tabpanel" aria-labelledby="ras-tab">
                    <div class="row pt-4">
                        <div class="col-12">
                            <div class="alert alert-info">تنظیمات ارتباط RAS برای هر سرور در این بخش مدیریت می‌شود. Secret هیچ‌وقت در جدول نمایش داده نمی‌شود؛ برای حفظ مقدار فعلی، فیلد Secret را خالی بگذارید.</div>
                            <div class="table-responsive">
                                <table class="table table-striped align-middle ras-table">
                                    <thead><tr><th>#</th><th>نام سرور</th><th>IP سرور</th><th>API IP</th><th>وضعیت Secret</th><th>تنظیمات</th></tr></thead>
                                    <tbody class="tbody_ras">
                                    {foreach $server_list as $res}
                                        <tr id="ras-{$res->id}" data-server-uuid="{$res->server_uuid|escape}">
                                            <td class="ras_id" data-label="#">{$res->id}</td>
                                            <td class="ras_name" data-label="نام سرور">{$res->name|escape}</td>
                                            <td data-label="IP سرور">{$res->ip|escape}</td>
                                            <td class="ras_api_ip" data-label="API IP">{$res->api_ip|default:'—'|escape}</td>
                                            <td data-label="وضعیت Secret">{if $res->radius_secret|default:'' ne ''}<span class="badge bg-success">ثبت شده</span>{else}<span class="badge bg-secondary">ثبت نشده</span>{/if}</td>
                                            <td data-label="تنظیمات"><button type="button" class="btn btn-sm btn-outline-primary ras-edit" data-id="{$res->id}" data-name="{$res->name|escape}"><i class="bi bi-pencil-square"></i> ویرایش RAS</button></td>
                                        </tr>
                                    {/foreach}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="tab-pane fade" id="admin" role="tabpanel" aria-labelledby="admin-tab">
                    <section class="settings-placeholder-card">
                        <span class="settings-placeholder-icon"><i class="bi bi-people"></i></span>
                        <div class="settings-placeholder-copy">
                            <span class="settings-eyebrow">مدیریت دسترسی</span>
                            <h3>مدیران و کاربران پنل</h3>
                            <p>مدیریت حساب مدیران، گروه‌های دسترسی و فعالیت کاربران در مرحله بعدی توسعه به این بخش اضافه می‌شود.</p>
                            <span class="settings-status-pill"><i class="bi bi-hourglass-split"></i> در حال طراحی</span>
                        </div>
                    </section>
                </div>

                <div class="tab-pane fade" id="general" role="tabpanel" aria-labelledby="general-tab">
                    <section class="ovlp" data-panel="general">در حال دریافت اطلاعات…</section>
                </div>
                <div class="tab-pane fade" id="protocols" role="tabpanel" aria-labelledby="protocols-tab">
                    <section class="ovlp" data-panel="protocols">در حال دریافت اطلاعات…</section>
                </div>
                <div class="tab-pane fade" id="security" role="tabpanel" aria-labelledby="security-tab">
                    <section class="ovlp" data-panel="security">در حال دریافت اطلاعات…</section>
                </div>
                <div class="tab-pane fade" id="database" role="tabpanel" aria-labelledby="database-tab">
                    <div class="db-center-grid">
                    <section class="ovlp" data-panel="database">در حال دریافت اطلاعات…</section>
                    {include file="db-backup-section.tpl"}
                    {include file="full-backup-section.tpl"}
                    </div>
                </div>
                <div class="tab-pane fade" id="monitoring" role="tabpanel" aria-labelledby="monitoring-tab">
                    <section class="ovlp" data-panel="monitoring">در حال دریافت اطلاعات…</section>
                    <section id="nodeMonitor" aria-labelledby="nodeMonitorTitle">
                      <div class="nm-toolbar"><h2 id="nodeMonitorTitle">مانیتورینگ سرورهای متصل</h2>
                        <button type="button">تازه‌سازی</button></div>
                      <p class="nm-status" role="status">در حال دریافت اطلاعات…</p>
                      <div class="nm-grid"></div>
                      <p class="nm-muted">وضعیت پروتکل‌ها نشان‌دهنده وضعیت سرویس روی سرور است. تعداد نشست‌ها از گزارش زنده پنل دریافت می‌شود.</p>
                    </section>
                </div>
                <div class="tab-pane fade" id="maintenance" role="tabpanel" aria-labelledby="maintenance-tab">
                    <section class="ovlp" id="maintenanceManager" data-csrf="{$brand_csrf}">
                  <h2>نگهداری و آرشیو</h2>
                  <p role="status" id="maintenanceMessage">در حال دریافت تنظیمات…</p>
                  <form id="maintenanceForm" hidden>
                    <div class="row g-3">
                    <div class="col-md-6"><label>نگهداری نشست‌های اتصال (روز)</label><input class="form-control" name="state" type="number" min="1" max="3650" required></div>
                    <div class="col-md-6"><label>نگهداری مصرف روزانه (روز)</label><input class="form-control" name="usage" type="number" min="1" max="3650" required></div>
                    <div class="col-md-6"><label>نگهداری لاگ سیستم (روز)</label><input class="form-control" name="journal" type="number" min="1" max="3650" required></div>
                    <div class="col-md-6"><label>نگهداری فایل‌های آرشیو (روز)</label><input class="form-control" name="archive" type="number" min="1" max="3650" required></div>
                    <div class="col-md-6"><label>تناوب اجرا</label><select class="form-select" name="frequency"><option value="daily">روزانه</option><option value="weekly">هفتگی، دوشنبه</option><option value="monthly">ماهانه، روز اول</option></select></div>
                    <div class="col-md-6"><label>ساعت اجرا، منطقه زمانی میزبان</label><input class="form-control" type="time" name="time" required></div>
                    <div class="col-12"><button class="btn btn-primary" type="submit">ذخیره تنظیمات سرویس</button></div>
                    </div>
                  </form>
                  <h3 class="mt-4">گزارش اجراها</h3>
                  <button type="button" class="btn btn-outline-secondary mb-2" id="maintenanceRefresh">تازه‌سازی گزارش</button>
                  <div id="maintenanceLogs" style="max-height:420px;overflow:auto"></div>
                </section>
                </div>
                <div class="tab-pane fade" id="brand" role="tabpanel">
                  <h3>هویت و لوگوی سایت</h3>
                  {if isset($smarty.session.brand_result)}<p role="status">{$smarty.session.brand_result|escape:'html'}</p>{/if}
                  <form action="ajax/brand-save.php" method="post" enctype="multipart/form-data">
                    <input type="hidden" name="csrf" value="{$brand_csrf}">
                    <div class="row g-3">
                    {foreach from=['name'=>'نام پنل','subtitle'=>'زیرعنوان','url'=>'دامنه HTTPS'] key=k item=label}
                      <div class="col-12"><label class="form-label">{$label}</label>
                      <input class="form-control" name="{$k}" value="{$brand[$k]|escape:'html'}" required></div>
                    {/foreach}
                    <div class="col-12"><h4>متادیتای اشتراک‌گذاری</h4></div>
                    <div class="col-12"><label for="metaTitle">عنوان لینک</label>
                    <input id="metaTitle" class="form-control" name="title" value="{$brand.title|escape:'html'}" required></div>
                    <div class="col-12"><label for="metaDescription">توضیحات لینک</label>
                    <textarea id="metaDescription" class="form-control" name="description" rows="3" required>{$brand.description|escape:'html'}</textarea></div>
                    <div class="col-12"><label for="metaImage">تصویر متادیتا PNG</label>
                    <img src="asset/img/brand-share.png?v={$brand.share_version}" alt="پیش‌نمایش تصویر لینک" style="display:block;width:min(100%,360px);height:auto;margin:8px 0">
                    <input id="metaImage" class="form-control" type="file" name="share" accept="image/png">
                    <small>تصویر پیشنهادی ۱۲۰۰×۶۳۰ پیکسل است. در صورت بارگذاری نشدن، تصویر فعلی حفظ می‌شود.</small></div>
                    <div class="col-12"><label>لوگوی اصلی PNG</label><img src="brand-image.php?slot=logo" style="width:100px;height:100px;object-fit:contain;display:block"><input class="form-control" type="file" name="logo" accept="image/png"></div>
                    <div class="col-12"><label>اندازه‌ها به پیکسل، جداشده با ویرگول</label><input id="brandSizes" class="form-control" name="sizes" value="{foreach $brand.sizes as $n}{$n},{/foreach}"></div>
                    <div class="col-12" id="brandSlots"></div>
                    
                    <div class="col-12"><button class="btn btn-primary" type="submit">ذخیره هویت پنل</button></div>
                    </div>
                  </form>
                  {literal}<script>
                  (function(){
                    const input=document.getElementById('brandSizes'),root=document.getElementById('brandSlots');
                    function draw(){
                      const sizes=[...new Set(input.value.split(',').map(Number).filter(n=>Number.isInteger(n)&&n>=16&&n<=2048))];
                      const old=new Map([...root.querySelectorAll('input')].map(e=>[e.name,e]));
                      root.replaceChildren();
                      for(const n of sizes){
                        const label=document.createElement('label');label.textContent='PNG اختصاصی '+n+' × '+n;
                        const f=old.get('custom['+n+']') || document.createElement('input');
                        f.type='file';f.accept='image/png';f.name='custom['+n+']';f.className='form-control';
                        root.append(label,f);
                      }
                    }
                    input.addEventListener('change',draw);draw();
                    const open=()=>{if(location.hash==='#brand')bootstrap.Tab.getOrCreateInstance(document.getElementById('brand-tab')).show()};
                    window.addEventListener('load',open);window.addEventListener('hashchange',open);
                  })();
                  </script>{/literal}
                </div>
                <div class="tab-pane fade" id="notifications" role="tabpanel" aria-labelledby="notifications-tab">
                    <section class="ovlp" data-panel="notifications">در حال دریافت اطلاعات…</section>
                </div>
                <div class="tab-pane fade" id="audit" role="tabpanel" aria-labelledby="audit-tab">
                    <section class="ovlp" data-panel="audit">در حال دریافت اطلاعات…</section>
                </div>
            </div>

        </main>
    </div>
</div>
<div class="settings-page-version" aria-hidden="true">OpenGate · Settings Center</div>
<link rel="stylesheet" href="asset/css/admin-settings.css?v=20261228-2">
{include file="layout/modal.adminpanel.tpl"}
{include file="layout/modal.serveradminpanel.tpl"}
<script src="asset/js/adminpanel.js"></script>
<script src="asset/js/serveradminpanel.js?v=20261228-2"></script>
<script src="asset/js/adminpanel-settings.js?v=20261228-1"></script>
<link rel="stylesheet" href="asset/css/ovl-panel.css">
<script defer src="asset/js/ovl-panel.js?v=dbbackup12"></script>
{literal}<script>
(function(){
 function activate(){
 const id=location.hash.slice(1);
 if(["serverlist","ras","protocols","security","audit","general","database","monitoring","maintenance","notifications"].includes(id)){
 const tab=document.getElementById(id+'-tab');
 if(tab)tab.click();
 }}
 window.addEventListener('hashchange',activate);
 window.addEventListener('load',activate);
})();
</script>{/literal}
{literal}<style>
body.opengate-app .settings-layout{display:block!important}
body.opengate-app .settings-topnav{display:flex;flex-wrap:wrap;gap:7px;margin:0 0 18px;padding:12px;border:1px solid #294660;border-radius:14px;background:#0d2036}
body.opengate-app .settings-topnav .settings-nav-link{display:inline-flex;align-items:center;gap:7px;min-height:40px;padding:8px 12px;border-radius:9px;white-space:nowrap}
@media(max-width:767px){body.opengate-app .settings-topnav{flex-wrap:nowrap;overflow-x:auto;scrollbar-width:thin}body.opengate-app .settings-topnav .settings-nav-link{flex:0 0 auto}}
</style>
<script>
document.addEventListener('DOMContentLoaded',function(){
 const nav=document.getElementById('settingsSidebar');
 if(!nav)return;
 function activate(){
  const target=document.getElementById(location.hash.slice(1)+'-tab');
  if(target && nav.contains(target)) bootstrap.Tab.getOrCreateInstance(target).show();
 }
 window.addEventListener('hashchange',activate);
 activate();
});
</script>{/literal}
<script src="asset/js/maintenance-manager.js?v=2" defer></script>
<link rel="stylesheet" href="asset/css/db-backup.css?v=1">
<script src="asset/js/db-backup.js?v=2" defer></script>
<link rel="stylesheet" href="asset/css/full-backup.css?v=2">
<script src="asset/js/full-backup.js?v=1" defer></script>
<link rel="stylesheet" href="asset/css/node-monitor.css?v=1">
<script src="asset/js/node-monitor.js?v=1" defer></script>
{include file="global/footer.tpl"}
