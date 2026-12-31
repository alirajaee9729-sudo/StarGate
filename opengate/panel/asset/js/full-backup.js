(()=>{
'use strict';
const root=document.getElementById('fullBackup');if(!root)return;
const q=s=>root.querySelector(s),msg=q('.fb-message'),list=q('.fb-list'),log=q('.fb-logs');
let csrf='',target='',local=[],selected='',info=null,busy=false;
const el=(tag,text)=>{const n=document.createElement(tag);if(text!=null)n.textContent=text;return n;};
const btn=(text,fn)=>{const b=el('button',text);b.type='button';b.onclick=fn;return b;};
const date=t=>new Date(t*1000).toLocaleString('fa-IR',{timeZone:'Asia/Tehran'});
const pass=()=>{const p=q('.fb-pass').value;if(p.length<12)throw Error('گذرواژه حداقل ۱۲ نویسه لازم دارد');return p;};
async function init(){const r=await fetch('ajax/full-backup.php',{cache:'no-store'}),d=await r.json();if(!d.ok)throw Error(d.error);csrf=d.csrf;}
async function req(body,url='ajax/full-backup.php',raw=false){
 const r=await fetch(url,{method:'POST',credentials:'same-origin',headers:{'X-OVL-CSRF':csrf,...(raw?{'Content-Type':'application/octet-stream'}:{'Content-Type':'application/json'})},body:raw?body:JSON.stringify(body)});
 const d=await r.json();if(!r.ok||!d.ok)throw Error(d.error||'عملیات ناموفق');return d;
}
async function run(fn){if(busy)return;busy=true;root.setAttribute('aria-busy','true');msg.textContent='در حال انجام…';
 try{if(!csrf)await init();await fn();}catch(e){msg.textContent=e.message||'عملیات ناموفق';}
 finally{busy=false;root.removeAttribute('aria-busy');}}
function choose(id,i){
 selected=id;info=i;q('.fb-selection').textContent='مبدأ '+i.hostname+' · '+date(i.created)+' · '+i.files.toLocaleString('fa-IR')+' مسیر';
 const box=q('.fb-mapping');box.replaceChildren();
 for(const ip of i.addresses){
  const label=el('label','IP مبدأ '+ip),input=el('input');input.type='text';input.dir='ltr';input.dataset.source=ip;
  input.placeholder='IP مقصد یا keep';if(local.includes(ip))input.value=ip;
  label.append(input);box.append(label);
 }
 q('.fb-ack').checked=false;q('.fb-confirm').value='';
}
async function status(){
 const d=await req({action:'status'});target=d.hostname;local=d.addresses;
 q('.fb-target').textContent='مقصد '+target+' · IPهای محلی '+local.join('، ');
 list.replaceChildren();
 for(const b of d.backups){
  const line=el('div');line.className='fb-row';
  line.append(el('span',date(b.created)+' · '+Math.round(b.bytes/1048576).toLocaleString('fa-IR')+' MiB'),
   btn('انتخاب و بررسی',()=>run(async()=>{const v=await req({action:'inspect',id:b.id,password:pass()});choose(b.id,v.info);msg.textContent='بسته معتبر است.';})),
   btn('دانلود',()=>run(async()=>{await download(b.id);msg.textContent='دانلود آماده شد.';})));
  list.append(line);
 }
 log.replaceChildren();
 const states={validating:'اعتبارسنجی',stopping:'توقف موقت',backup:'پشتیبان‌گیری',restoring:'بازیابی',success:'موفق',
  rolled_back:'بازگشت به نسخه پیشین',rollback_failed:'بازگشت ناموفق؛ بررسی مدیر لازم است',aborted:'متوقف شد',failed:'ناموفق',service_start_failed:'خطای سرویس'};
 if(d.state)log.append(el('p','وضعیت '+(states[d.state.state]||d.state.state)+' · '+date(d.state.at)));
 for(const l of (d.logs||[]).slice().reverse())log.append(el('p',date(l.at)+' · '+(l.ok?'موفق':'خطا')+' · '+l.message));
}
async function download(id){
 const d=await req({action:'ticket',id});const a=el('a');a.href=d.url;a.click();
}
q('.fb-export').onclick=()=>run(async()=>{
 const p=pass();if(p!==q('.fb-repeat').value)throw Error('تکرار گذرواژه یکسان نیست');
 const d=await req({action:'export',password:p});await download(d.id);await status();msg.textContent='فول بکاپ ساخته و اعتبارسنجی شد.';
});
q('.fb-upload').onclick=()=>run(async()=>{
 const p=pass(),f=q('.fb-file').files[0];if(!f||f.size>2147483648||f.size<52)throw Error('فایل معتبر انتخاب کنید');
 const u=await req({action:'upload-start',size:f.size});
 for(let n=0;n<f.size;n+=524288){
  msg.textContent='بارگذاری '+Math.round(100*n/f.size).toLocaleString('fa-IR')+'٪';
  await req(f.slice(n,n+524288),'ajax/full-backup.php?action=chunk&id='+u.upload+'&offset='+n,true);
 }
 msg.textContent='در حال رمزگشایی و بررسی در محیط جداگانه…';
 const d=await req({action:'stage',upload:u.upload,password:p});choose(d.id,d.info);await status();msg.textContent='بسته معتبر و آماده بررسی مقصد است.';
});
q('.fb-restore').onclick=()=>run(async()=>{
 if(!selected||!info)throw Error('ابتدا بسته را بررسی و انتخاب کنید');
 if(!q('.fb-ack').checked||q('.fb-confirm').value!==target)throw Error('نام میزبان و تأیید مقصد لازم است');
 const mapping={};for(const n of q('.fb-mapping').querySelectorAll('input')){if(!n.value.trim())throw Error('نگاشت همه IPها را مشخص کنید');mapping[n.dataset.source]=n.value.trim();}
 const d=await req({action:'restore',id:selected,password:pass(),confirm:target,ack:true,mapping});
 q('.fb-pass').value='';q('.fb-repeat').value='';msg.textContent='بازیابی در صف ثبت شد. پس از راه‌اندازی پنل، گزارش را تازه کنید.';
});
q('.fb-refresh').onclick=()=>run(async()=>{await status();msg.textContent='گزارش تازه شد.';});
document.getElementById('database-tab').addEventListener('shown.bs.tab',()=>run(async()=>{await status();msg.textContent='آماده';}));
})();
