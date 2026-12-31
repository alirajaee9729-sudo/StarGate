{include file="global/header.tpl"}
{literal}<style>
.report-detail{min-width:220px}
.report-summary{display:grid;gap:8px}
.report-change{border:1px solid #34516a;border-radius:10px;padding:10px 12px;background:#102840;color:#e5effb}
.report-change strong{display:block;margin-bottom:6px;font-size:.88rem}
.report-values{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.report-values span{padding:4px 8px;border-radius:7px;overflow-wrap:anywhere}
.report-before{background:#293c51;color:#d4dfeb}
.report-after{background:#12483e;color:#a6f2d8}
.report-values small{opacity:.85}
.report-empty{color:#a7bfd6}
@media(max-width:767px){.report-detail{min-width:0}.report-change{padding:9px}}
</style>{/literal}
<div class="container py-4" dir="rtl">
 <div class="d-flex justify-content-between align-items-center mb-3"><h3>گزارش تغییرات نمایندگان</h3><a class="btn btn-outline-secondary" href="agents">مدیریت نمایندگان</a></div>
 <form method="get" class="card card-body mb-4 row g-3">
  <div class="col-md-4"><label class="form-label">مدیر یا نماینده</label><select class="form-select" name="agent" required><option value="">انتخاب مدیر یا نماینده</option>{foreach $agents as $a}<option value="{$a->id}" {if $filter_agent==$a->id}selected{/if}>{$a->name|escape} ({$a->username|escape})</option>{/foreach}</select></div>
  <div class="col-md-3"><label class="form-label">از تاریخ</label><input class="form-control" type="date" name="from" value="{$filter_from}" required></div>
  <div class="col-md-3"><label class="form-label">تا تاریخ</label><input class="form-control" type="date" name="to" value="{$filter_to}" required></div>
  <div class="col-md-2 d-flex align-items-end"><button class="btn btn-primary w-100">نمایش گزارش</button></div>
 </form>
 <div class="card"><div class="card-header">تغییرات ثبت‌شده به تفکیک کاربر و زمان (حداکثر ۵۰۰۰ مورد)</div><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>تاریخ و ساعت</th><th>نام کاربری</th><th>عملیات</th><th>جزئیات تغییر</th></tr></thead><tbody>
 {foreach $logs as $l}<tr><td class="text-nowrap">{$l->date_text}</td><td><strong>{$l->customer_username|escape|default:$l->profile_name|escape}</strong></td><td>{$l->action_text}</td><td class="report-detail">
 {if $l->report_changes}
   <div class="report-summary">
   {foreach $l->report_changes as $c}
     <div class="report-change">
       <strong>{$c.label|escape}</strong>
       <div class="report-values">
       {if $c.before !== null}<span class="report-before"><small>قبل</small> <bdi>{$c.before|escape}</bdi></span><i class="bi bi-arrow-left" aria-hidden="true"></i>{/if}
       <span class="report-after"><small>بعد</small> <bdi>{$c.after|escape}</bdi></span>
       </div>
     </div>
   {/foreach}
   </div>
 {else}<span class="report-empty">جزئیات ثبت نشده</span>{/if}
 </td></tr>{foreachelse}<tr><td colspan="4" class="text-center">برای این حساب و بازه زمانی تغییری ثبت نشده است.</td></tr>{/foreach}
 </tbody></table></div></div>
 <div class="alert alert-secondary mt-3 mb-0">حجم اولیه و تغییرات بعدی از زمان فعال‌سازی ثبت دقیق گزارش نمایش داده می‌شود. برای رویدادهای قدیمی، جزئیاتی که قبلاً ذخیره نشده‌اند قابل بازیابی نیستند.</div>
</div>
{include file="global/footer.tpl"}
