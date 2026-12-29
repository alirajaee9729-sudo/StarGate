(() => {
  'use strict';
  const panes = [...document.querySelectorAll('.ovlp[data-panel]')];
  if (!panes.length) return;
  const url = 'ajax/panel-settings.ajax.php';
  const names = {general:'تنظیمات عمومی',protocols:'پروتکل‌ها و شبکه',security:'امنیت و نشست‌ها',
    database:'دیتابیس و پشتیبان‌گیری',monitoring:'مانیتورینگ',maintenance:'نگهداری و آرشیو',
    notifications:'اعلان‌ها',audit:'تاریخچهٔ تغییرات',restore:'بازگشت'};
  const yes = {on:'روشن',off:'خاموش'};
  const fields = {
    general:{
      calendar:['تقویم',{persian:'شمسی',gregory:'میلادی'}],
      zone:['منطقهٔ زمانی',{'Asia/Tehran':'تهران',UTC:'UTC'}],
      digits:['اعداد',{arabext:'فارسی',latn:'لاتین'}],
      unit:['واحد حجم',{MiB:'MiB',GiB:'GiB'}],
      density:['فاصلهٔ ردیف‌ها',{normal:'معمولی',compact:'فشرده'}]
    },
    security:{writeMinutes:['اعتبار فرم ویرایش (دقیقه)',[5,10,15,30]]},
    notifications:{serviceAlerts:['توقف سرویس',yes],nodeAlerts:['ثبت ناقص سرور',yes],
      diskPercent:['هشدار فضای مصرفی (درصد)',[75,85,90,95]],backupDays:['حداکثر عمر آرشیو داده (روز)',[7,14,30,60]]}
  };
  let state, date, num, size, busy=false;
  function el(tag, text, cls) {
    const n=document.createElement(tag);
    if (text!=null) n.textContent=String(text);
    if (cls) n.className=cls;
    return n;
  }
  function button(text, fn) {
    const b=el('button',text);
    b.type='button'; b.onclick=fn;
    return b;
  }
  function row(root,key,value,style='') {
    const r=el('div',null,'ovlp-line');
    const v=el('bdi',value,style);
    r.append(el('span',key),v); root.append(r);
    return r;
  }
  function note(root,text,warning=false) {
    const p=el('p',text,warning?'ovlp-warn':'ovlp-note');
    p.setAttribute('role','status');root.append(p);return p;
  }
  async function request(suffix='', payload) {
    const res=await fetch(url+suffix,{credentials:'same-origin',cache:'no-store',
      ...(payload ? {method:'POST', headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)} : {})});
    if(!res.ok) throw new Error(({403:'فقط مدیر اصلی با فرم معتبر مجاز است. صفحه را تازه کنید.',
      409:'نسخهٔ دیگری ذخیره شده است. پیش از ویرایش، صفحه را تازه کنید.',
      422:'مقادیر ارسالی معتبر نیستند.'})[res.status] || 'دریافت یا ذخیرهٔ تنظیمات ممکن نشد.');
    return res.json();
  }
  async function save(root,section,values) {
    if(busy) return;
    busy=true;
    const message=note(root,'در حال ذخیره…');
    try {
      await request('',{section,values,revision:state.revision,csrf:state.csrf});
      await refresh('نسخهٔ جدید ذخیره شد.');
    } catch(e) {message.textContent=e.message;message.className='ovlp-warn';}
    finally {busy=false;}
  }
  function editor(root,key) {
    const form=el('form'), grid=el('div',null,'ovlp-grid');
    for(const [name,[caption,choices]] of Object.entries(fields[key])){
      const label=el('label',caption), select=el('select');
      select.name=name;
      const options=Array.isArray(choices)?choices.map(v=>[v,num(v)]):Object.entries(choices);
      options.forEach(([v,text])=>select.add(new Option(text,v)));
      select.value=state.config[key][name];label.append(select);grid.append(label);
    }
    const submit=el('button','ذخیرهٔ تغییرات');
    submit.type='submit';form.append(grid,submit);
    form.onsubmit=e=>{e.preventDefault();save(root,key,Object.fromEntries(new FormData(form)));};
    root.append(form);
  }
  function alerts(root,s) {
    const a=state.config.notifications, issues=[];
    if(!s || state.now-s.time>900 || s.time>state.now+60) issues.push('اطلاعات وضعیت تازه نیست.');
    if(a.serviceAlerts==='on' && s?.services) {
      for(const [k,v] of Object.entries(s.services)) if(v!=='active') issues.push(k+' • '+v);
    }
    if(a.nodeAlerts==='on') (s?.nodes||[]).filter(n=>n.status!=='active').forEach(n=>issues.push(n.label+' • '+n.status));
    if(s?.host?.disk>=Number(a.diskPercent)) issues.push('مصرف دیسک از آستانه گذشته است.');
    if(!s?.maintenance?.verified) issues.push('صحت آخرین آرشیو داده تأیید نشده است.');
    if(s?.maintenance?.archive && state.now-s.maintenance.archive>86400*Number(a.backupDays)) issues.push('آرشیو داده قدیمی است.');
    if(!s?.services || !s?.host || !s?.nodes?.length || !s?.database) issues.push('بخشی از داده‌های پایش موجود نیست.');
    issues.forEach(t=>note(root,t,true));
    if(!issues.length) note(root,'برای آستانه‌های فعلی هشداری ثبت نشد.');
  }
  function audit(root) {
    const q=el('input'), filter=el('select'), list=el('div');
    q.type='search'; q.placeholder='جست‌وجوی بخش، مدیر یا نسخه';
    q.setAttribute('aria-label',q.placeholder);filter.setAttribute('aria-label','بخش تنظیمات');
    filter.add(new Option('همهٔ بخش‌ها',''));
    [...Object.keys(fields),'restore'].forEach(k=>filter.add(new Option(names[k],k)));
    const grid=el('div',null,'ovlp-grid'); grid.append(q,filter);root.append(grid,list);
    let limit=10;
    function draw() {
      list.replaceChildren();
      const matches=state.history.filter(r=>(!filter.value||filter.value===r.section) &&
        [names[r.section],r.actor_id,num(r.actor_id),r.revision,num(r.revision),date(r.changed_at)].join(' ').includes(q.value.trim()));
      for(const r of matches.slice(0,limit)){
        const line=row(list,names[r.section]+' • نسخهٔ '+num(r.revision)+' • مدیر '+num(r.actor_id),
          date(r.changed_at)+(r.restored_from!=null?' • از نسخهٔ '+num(r.restored_from):''));
        if(Number(r.revision)<state.revision) line.append(restore(Number(r.revision)));
      }
      if(!matches.length) note(list,'در نسخه‌های بارگذاری‌شده موردی یافت نشد.');
      if(limit<matches.length) list.append(button('۱۰ مورد بعدی',()=>{limit+=10;draw();}));
      const last=state.history.at(-1);
      if(last && Number(last.revision)>1) list.append(button('دریافت نسخه‌های قدیمی‌تر',async e=>{
        e.target.disabled=true;
        try {const page=await request('?before='+last.revision);state.history.push(...page.history);draw();}
        catch(err){note(list,err.message,true);e.target.disabled=false;}
      }));
    }
    function restore(version) {
      return button(version?'بازیابی':'بازگشت به پیش‌فرض',()=>{
        if(window.confirm('همهٔ ترجیحات این بخش‌ها به نسخهٔ '+num(version)+' بازگردند؟ تاریخچه حفظ می‌شود.'))
          save(root,'restore',{revision:version});
      });
    }
    filter.onchange=q.oninput=()=>{limit=10;draw();};draw();
    if(state.revision) root.append(restore(0));
  }
  function render(root, key, success) {
    const s=state.snapshot, m=s?.maintenance;
    root.replaceChildren();
    root.classList.toggle('ovlp-tight',state.config.general.density==='compact');
    const head=el('div',null,'ovlp-top');
    head.append(el('h2',names[key]),el('small','نسخهٔ '+num(state.revision)));
    root.append(head);
    if(success && root.parentElement.classList.contains('active')) note(root,success);
    if(!['general','security','audit'].includes(key)){
      const stale=!s || state.now-s.time>900 || s.time>state.now+60;
      note(root,!s?'گزارش وضعیت موجود نیست.':(stale?'گزارش قدیمی • ':'زمان گزارش • ')+date(s.time),stale);
      root.append(button('به‌روزرسانی گزارش',async ()=>{
        try {const data=await request();
          if(data.revision!==state.revision) return note(root,'نسخه تغییر کرده است. صفحه را تازه کنید.',true);
          Object.assign(state,{snapshot:data.snapshot, now:data.now, csrf:data.csrf, expires:data.expires});
          render(root,key);
        } catch(e){note(root,e.message,true);}
      }));
    }
    switch(key) {
      case 'general': note(root,'این ترجیحات در هشت تب جدید اعمال می‌شوند.');break;
      case 'security':
        row(root,'مجوز ویرایش','فقط مدیر اصلی');
        row(root,'اعتبار فرم تا',date(state.expires));
        note(root,'پس از انقضای فرم، صفحه را تازه کنید. زمان ورود مدیر و نشست VPN تغییر نمی‌کند.');break;
      case 'notifications':
        alerts(root,s);note(root,'هشدارهای داخل پنل هنگام دریافت گزارش محاسبه می‌شوند.');break;
      case 'audit': audit(root);break;
      case 'protocols':
        note(root,'نگاشت ثبت‌شده در پنل • وضعیت اتصال زنده و رنج‌های تأییدنشده نمایش داده نمی‌شوند.');
        if(!s?.nodes?.length) note(root,'اطلاعات سرورها در دسترس نیست.',true);
        for(const node of s?.nodes||[]){
          root.append(el('h3',node.label));
          row(root,'ثبت نود',node.status,node.status==='active'?'ovlp-ok':'ovlp-warn');
          row(root,'OpenVPN',Number(node.port)>0?'TCP / '+node.port:'نامشخص');
          for(const [code,label] of Object.entries({wireguard:'WireGuard',ocserv:'Cisco',l2tp:'L2TP',ikev2:'IKEv2'})){
            const links=node.endpoints.filter(x=>x.protocol===code);
            row(root,label,links.map(x=>x.transport.toUpperCase()+' × '+num(x.active)).join(' • ')||'بدون نگاشت');
          }
        } break;
      case 'monitoring':
        if(s?.host) {
          for(const [k,t] of Object.entries({cpu:'پردازنده',ram:'حافظه',disk:'دیسک'})){
            const line=row(root,t,num(s.host[k])+'٪');
            const meter=el('meter');meter.max=100;meter.value=s.host[k];meter.setAttribute('aria-label',t);line.append(meter);
          }
          row(root,'فضای آزاد',size(s.host.free));
        } else note(root,'شاخص‌های میزبان در دسترس نیست.',true);
        if(!s?.services) note(root,'وضعیت سرویس‌ها نامشخص است.',true);
        for(const [name,status] of Object.entries(s?.services||{})) row(root,name,status,status==='active'?'ovlp-ok':'ovlp-warn');
        break;
      case 'maintenance':
        if(!m){note(root,'گزارش نگهداری موجود نیست.',true);break;}
        row(root,'تایمر نگهداری',m.timer);row(root,'زمان بعدی روی میزبان',m.next||'نامشخص');
        row(root,'آخرین گزارش',date(m.last)); row(root,'نتیجهٔ سرویس',m.result);
        for(const [k,t] of Object.entries({sessions:'اتصال‌ها',usage:'مصرف روزانه',journal:'لاگ سیستم'}))
          row(root,'نگهداری '+t,m[k]!=null?num(m[k])+' روز':'نامشخص');
        break;
      case 'database':
        row(root,'آخرین آرشیو داده',date(m?.archive));
        row(root,'تطبیق چک‌سام دو آرشیو',m?.verified?'تأیید شد':'تأیید نشده',m?.verified?'ovlp-ok':'ovlp-warn');
        note(root,'این بررسی فقط آرشیو اتصال و مصرف روزانه را پوشش می‌دهد.');
        if(!s?.database?.length){note(root,'اطلاعات جدول‌ها موجود نیست.',true);break;}
        row(root,'حجم داده و ایندکس • '+num(s.database.length)+' جدول',size(s.database.reduce((n,t)=>n+t.bytes,0)));
        const details=el('details');details.append(el('summary','نمایش جدول‌ها به ترتیب حجم'));
        s.database.forEach(t=>row(details,t.name,t.engine+' • '+size(t.bytes)));root.append(details);break;
    }
    if(fields[key]) editor(root,key);
  }
  async function refresh(success) {
    try {
      state=await request();
      const g=state.config.general, locale='fa-IR-u-ca-'+g.calendar+'-nu-'+g.digits;
      const formatter=new Intl.DateTimeFormat(locale,{timeZone:g.zone,year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'});
      date=t=>t?formatter.format(new Date(Number(t)*1000)):'نامشخص';
      num=n=>Number(n).toLocaleString(locale,{maximumFractionDigits:2});
      size=b=>num(b/(g.unit==='GiB'?1073741824:1048576))+' '+g.unit;
      panes.forEach(p=>render(p,p.dataset.panel,success));
    } catch(e) {
      panes.forEach(p=>{p.replaceChildren();note(p,e.message,true);p.append(button('تلاش دوباره',()=>refresh()));});
    }
  }
  refresh();
})();
