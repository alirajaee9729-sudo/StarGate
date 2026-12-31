(()=>{
'use strict';
const root=document.getElementById('dbBackupManager');if(!root)return;
const msg=root.querySelector('.dbm-message'),list=root.querySelector('.dbm-list'),logs=root.querySelector('.dbm-logs');
const file=root.querySelector('input[type=file]'),selected=root.querySelector('.dbm-selected');
let csrf='',chosen='',busy=false;
const fmt=t=>new Date(t*1000).toLocaleString('fa-IR',{timeZone:'Asia/Tehran'});
function el(tag,text){const n=document.createElement(tag);if(text!=null)n.textContent=text;return n;}
function button(text,fn){const b=el('button',text);b.type='button';b.onclick=fn;return b;}
async function init(){const r=await fetch('ajax/db-backup.php',{cache:'no-store'});const d=await r.json();if(!d.ok)throw Error(d.error);csrf=d.csrf;}
async function request(body,url='ajax/db-backup.php',raw=false){
 const r=await fetch(url,{method:'POST',credentials:'same-origin',headers:{'X-OVL-CSRF':csrf,...(raw?{'Content-Type':'application/octet-stream'}:{'Content-Type':'application/json'})},body:raw?body:JSON.stringify(body)});
 const d=await r.json();if(!r.ok||!d.ok)throw Error(d.error||'عملیات ناموفق');return d;
}
async function run(fn){if(busy)return;busy=true;root.setAttribute('aria-busy','true');msg.textContent='در حال انجام…';
 try{await fn();}catch(e){const error=e.message||'عملیات ناموفق';if(csrf){try{await status();}catch(_){} }msg.textContent=error;}finally{busy=false;root.removeAttribute('aria-busy');}}
function choose(id){chosen=id;selected.textContent='پشتیبان انتخاب‌شده '+id.slice(0,12);}
async function download(id){
 const r=await fetch('ajax/db-backup.php',{method:'POST',headers:{'Content-Type':'application/json','X-OVL-CSRF':csrf},body:JSON.stringify({action:'download',id})});
 if(!r.ok)throw Error('دریافت فایل ناموفق بود');
 const url=URL.createObjectURL(await r.blob()),a=el('a');a.href=url;a.download='opengate-'+id+'.sql.gz';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
}
async function status(){
 const d=await request({action:'status'});
 root.querySelector('.dbm-live').textContent=d.live?'اتصال زنده MariaDB تأیید شد · '+Number(d.tables).toLocaleString('fa-IR')+' جدول':'اتصال نامشخص';
 list.replaceChildren();
 for(const b of d.backups){
  const line=el('div');line.className='dbm-line';
  line.append(el('span',fmt(b.created)+' · '+Math.round(b.bytes/1024).toLocaleString('fa-IR')+' KiB · اعتبارسنجی شد'),
   button('انتخاب',()=>choose(b.id)),button('خروجی',()=>run(async()=>{await download(b.id);msg.textContent='فایل آماده دریافت شد.';})));
  list.append(line);
 }
 logs.replaceChildren();
 if(d.restore)logs.append(el('p','وضعیت بازیابی '+({queued:'در صف',stopping:'توقف موقت سرویس‌ها',backup:'پشتیبان‌گیری',restoring:'در حال بازیابی',success:'موفق',rolled_back:'بازگشت به پشتیبان',rollback_failed:'خطای بازگشت؛ بررسی مدیر لازم است',service_start_failed:'خطای راه‌اندازی سرویس',aborted:'متوقف شد',failed:'ناموفق'})[d.restore.state]+' · '+fmt(d.restore.at)));
 for(const l of (d.logs||[]).slice().reverse())logs.append(el('p',fmt(l.at)+' · '+(l.ok?'موفق':'خطا')+' · '+l.message));
}
root.querySelector('.dbm-refresh').onclick=()=>run(async()=>{await status();msg.textContent='وضعیت تازه شد.';});
root.querySelector('.dbm-export').onclick=()=>run(async()=>{const d=await request({action:'create'});await download(d.id);await status();msg.textContent='پشتیبان اعتبارسنجی‌شده آماده دریافت شد.';});
root.querySelector('.dbm-create').onclick=()=>run(async()=>{const d=await request({action:'create'});choose(d.id);await status();msg.textContent='پشتیبان کامل ساخته و آزمایش شد.';});
root.querySelector('.dbm-upload').onclick=()=>run(async()=>{
 const f=file.files[0];if(!f)throw Error('فایل را انتخاب کنید');
 if(f.size>134217728||!f.size)throw Error('حجم فایل نامعتبر است');
 const u=await request({action:'upload-start',size:f.size});
 for(let pos=0;pos<f.size;pos+=524288){
  msg.textContent='بارگذاری '+Math.round(100*pos/f.size).toLocaleString('fa-IR')+'٪';
  await request(f.slice(pos,pos+524288),'ajax/db-backup.php?action=chunk&id='+u.upload+'&offset='+pos,true);
 }
 msg.textContent='در حال اعتبارسنجی در دیتابیس جداگانه…';
 const d=await request({action:'stage',upload:u.upload});choose(d.id);await status();msg.textContent='فایل معتبر و آماده بازیابی است.';
});
root.querySelector('.dbm-restore').onclick=()=>run(async()=>{
 if(!chosen)throw Error('ابتدا پشتیبان معتبر را انتخاب کنید');
 const confirm=window.prompt('بازیابی باعث توقف موقت سرویس‌های پنل و احراز هویت می‌شود. پیش از تغییر پشتیبان گرفته خواهد شد. برای ادامه RESTORE OPENGATE را وارد کنید.');
 if(confirm!=='RESTORE OPENGATE'){msg.textContent='بازیابی لغو شد.';return;}
 const d=await request({action:'restore',id:chosen,confirm});msg.textContent='درخواست بازیابی ثبت شد. پس از بازگشت پنل گزارش را تازه کنید.';
});
document.getElementById('database-tab').addEventListener('shown.bs.tab',()=>run(async()=>{if(!csrf)await init();await status();msg.textContent='آماده';}));
run(async()=>{await init();await status();msg.textContent='آماده';});
})();
