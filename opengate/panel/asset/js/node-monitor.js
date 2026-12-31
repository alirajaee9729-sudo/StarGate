(()=>{
'use strict';
const root=document.getElementById('nodeMonitor');
if(!root)return;
const list=root.querySelector('.nm-grid'), status=root.querySelector('.nm-status');
const fmt=n=>Number(n).toLocaleString('fa-IR',{maximumFractionDigits:1});
const bytes=n=>n>=1073741824?fmt(n/1073741824)+' GiB':fmt(n/1048576)+' MiB';
const rate=n=>n>=1048576?fmt(n/1048576)+' MiB/s':fmt(n/1024)+' KiB/s';
const labels={active:'فعال',inactive:'غیرفعال',failed:'خطا',activating:'در حال راه‌اندازی',deactivating:'در حال توقف',unknown:'نامشخص'};
function el(tag,text,cls){const e=document.createElement(tag);if(text!=null)e.textContent=text;if(cls)e.className=cls;return e;}
function draw(data,now){
 list.replaceChildren();
 const stale=now-data.time>90 || now<data.time-30;
 status.textContent=stale?'اطلاعات قدیمی است':'آخرین دریافت '+new Date(data.time*1000).toLocaleTimeString('fa-IR',{timeZone:'Asia/Tehran'});
 if(!data.nodes.length)list.append(el('p','سروری در فهرست ثبت نشده است.'));
 for(const n of data.nodes){
  const card=el('article',null,'nm-card'),head=el('div',null,'nm-head');
  head.append(el('h3',n.name),el('span',stale?'قدیمی':n.status==='online'?'در دسترس':'دریافت نشد','nm-badge '+(!stale&&n.status==='online'?'good':'warn')));
  card.append(head);
  const m=n.metrics;
  if(!m || n.status!=='online'){card.append(el('p','ارتباط پایش SSH برقرار نشد یا پاسخ معتبر نبود.','nm-muted'));list.append(card);continue;}
  function meter(title,value,detail){
   const row=el('div',null,'nm-metric'),line=el('div',null,'nm-line');
   line.append(el('span',title),el('b',detail));const bar=el('progress');bar.max=100;bar.value=Math.max(0,Math.min(100,value));bar.setAttribute('aria-label',title);
   row.append(line,bar);card.append(row);
  }
  meter('پردازنده',m.cpu,fmt(m.cpu)+'٪');
  const ram=100*m.ram_used/Math.max(1,m.ram_total),disk=100*m.disk_used/Math.max(1,m.disk_total);
  meter('حافظه',ram,bytes(m.ram_used)+' / '+bytes(m.ram_total));
  meter('دیسک /',disk,bytes(m.disk_used)+' / '+bytes(m.disk_total));
  const net=el('div',null,'nm-line');net.append(el('span','دریافت '+rate(m.rx_bps)),el('span','ارسال '+rate(m.tx_bps)));card.append(net);
  card.append(el('p','زمان روشن بودن '+fmt(Math.floor(m.uptime/86400))+' روز و '+fmt(Math.floor(m.uptime%86400/3600))+' ساعت','nm-muted'));
  const protocols=el('div',null,'nm-protocols');
  for(const name of ['OpenVPN','WireGuard','Cisco','L2TP','IKEv2']){
   const state=m.protocols[name]||'unknown',item=el('div',null,'nm-line');
   const title=name+(Number.isInteger(n.sessions?.[name])?' · '+fmt(n.sessions[name])+' نشست':'');
   item.append(el('span',title),el('span',labels[state]||'نامشخص','nm-badge '+(state==='active'?'good':'warn')));protocols.append(item);
  }
  card.append(protocols);list.append(card);
 }
}
let pending=false;
async function refresh(){
 if(pending||document.hidden||!document.getElementById('monitoring').classList.contains('active'))return;
 pending=true;
 try{const r=await fetch('ajax/node-monitor.php',{cache:'no-store',credentials:'same-origin'});const d=await r.json();if(!r.ok||!d.ok)throw Error();draw(d.snapshot,d.now);}
 catch(e){status.textContent='دریافت اطلاعات پایش ممکن نشد';list.replaceChildren();}
 finally{pending=false;}
}
document.getElementById('monitoring-tab').addEventListener('shown.bs.tab',refresh);
root.querySelector('button').addEventListener('click',refresh);
document.addEventListener('visibilitychange',refresh);
setInterval(refresh,30000);refresh();
})();
