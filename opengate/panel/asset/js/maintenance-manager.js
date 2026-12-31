(()=>{
const root=document.getElementById('maintenanceManager');if(!root)return;
const form=document.getElementById('maintenanceForm'),msg=document.getElementById('maintenanceMessage'),logs=document.getElementById('maintenanceLogs');
async function call(action,config){
 const r=await fetch('ajax/maintenance-control.php',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({csrf:root.dataset.csrf,action,config})});
 const d=await r.json();if(!r.ok||!d.ok)throw Error(d.message||'درخواست انجام نشد');return d;
}
function render(d){
 if(d.config)for(const [k,v] of Object.entries(d.config))if(form.elements[k])form.elements[k].value=v;
 form.hidden=false;
 if(d.timer){
  let info=document.getElementById('maintenanceTimer');
  if(!info){info=document.createElement('p');info.id='maintenanceTimer';root.insertBefore(info,form);}
  info.textContent=d.timer.split('\n').filter(v=>v.startsWith('NextElapseUSecRealtime=')||v.startsWith('RandomizedDelayUSec=')).map(v=>v.replace('NextElapseUSecRealtime=','اجرای بعدی ').replace('RandomizedDelayUSec=','حداکثر تأخیر تصادفی ')).join(' · ');
 }
 if(d.archives){
  let box=document.getElementById('maintenanceArchives');
  if(!box){box=document.createElement('div');box.id='maintenanceArchives';logs.before(box);}
  box.replaceChildren();
  const title=document.createElement('h4');title.textContent='آرشیوهای موجود';box.append(title);
  if(!d.archives.length)box.append('آرشیوی پیدا نشد');
  for(const a of d.archives){
   const line=document.createElement('div');line.className='p-2 border-bottom';
   line.textContent=a.name+' · اتصال‌ها '+a.state+' · مصرف روزانه '+a.usage+' · '+(a.checksums?'فایل چک‌سام موجود':'بدون چک‌سام');box.append(line);
  }
  const title2=document.createElement('h4');title2.textContent='پیام‌های سرویس';box.append(title2);
 }
 if(d.logs){
  logs.replaceChildren();
  if(!d.logs.length)logs.textContent='هنوز گزارشی از اجرای سرویس در journal ثبت نشده است.';
  for(const entry of d.logs){
   const line=document.createElement('div');line.className='p-2 border-bottom';
   const date=document.createElement('small');date.textContent=new Date(entry.at*1000).toLocaleString('fa-IR');
   const text=document.createElement('div');text.textContent=entry.message;line.append(date,text);logs.append(line);
  }
 }
}
async function refresh(){try{const d=await call('status');render(d);msg.textContent=d.timer.includes('ActiveState=active')?'تایمر فعال است':'وضعیت تایمر را بررسی کنید';}catch(e){msg.textContent=e.message;}}
form.addEventListener('submit',async e=>{
 e.preventDefault();
 if(!confirm('تنظیمات پاک‌سازی و زمان‌بندی سرویس تغییر کند؟ کاهش مدت نگهداری می‌تواند داده‌های بیشتری را در اجرای بعدی آرشیو و حذف کند.'))return;
 const config=Object.fromEntries(new FormData(form));
 for(const k of ['state','usage','journal','archive'])config[k]=Number(config[k]);
 msg.textContent='در حال ذخیره…';
 try{const d=await call('save',config);render(d);await refresh();msg.textContent='تنظیمات سرویس ذخیره شد.';}catch(e){msg.textContent=e.message;}
});
document.getElementById('maintenanceDry').addEventListener('click',async()=>{
 msg.textContent='در حال بررسی بدون حذف…';
 try{const d=await call('dry-run');msg.textContent=d.output;}catch(e){msg.textContent=e.message;}
});
document.getElementById('maintenanceRefresh').addEventListener('click',refresh);
refresh();
})();
