(() => {
  'use strict';
  const panes = [...document.querySelectorAll('.ovlp[data-panel]')];
  if (!panes.length) return;
  const url = 'ajax/panel-settings.ajax.php';
  const names = {networkUndo:'بازگشت پیش‌نویس سرور',network:'پیش‌نویس شبکه',general:'تنظیمات عمومی',protocols:'پروتکل‌ها و شبکه',security:'امنیت و نشست‌ها',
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
      422:'مقادیر معتبر نیستند. قالب رنج، هم‌پوشانی شبکه‌ها و تکرار پورت در هر نوع انتقال را بررسی کنید.'})[res.status] || 'دریافت یا ذخیرهٔ تنظیمات ممکن نشد.');
    return res.json();
  }
  async function save(root,section,values) {
    if(busy) return;
    busy=true;
    const message=note(root,'در حال ذخیره…');
    try {
      await request('',{section,values,revision:state.revision,csrf:state.csrf});
      await refresh(section==='rollout'?'درخواست در صف ثبت شد. نتیجه پس از پاسخ سرور نمایش داده می‌شود.':'نسخهٔ جدید ذخیره شد.');
      if(section==='rollout'||section==='network'){
        const cards=[...document.querySelectorAll('[data-panel="protocols"] details')];
        const at=(state.snapshot?.nodes||[]).filter(n=>state.inventory?.[n.uuid]).findIndex(n=>n.uuid===values.uuid);
        if(cards[at])cards[at].open=true;
      }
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
    [...Object.keys(fields),'network','networkUndo','restore'].forEach(k=>filter.add(new Option(names[k],k)));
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
        if(window.confirm('همهٔ ترجیحات و پیش‌نویس‌های شبکه به نسخهٔ '+num(version)+' بازگردند؟ تاریخچه حفظ می‌شود.'))
          save(root,'restore',{revision:version});
      });
    }
    filter.onchange=q.oninput=()=>{limit=10;draw();};draw();
    if(state.revision) root.append(restore(0));
  }
  function networkEditor(root,node){
    const uuid=node.uuid, raw=state.inventory?.[uuid];
    if(!raw){note(root,'کنترل شبکه در انتظار ثبت عامل معتبر و دریافت گزارش پایهٔ این سرور است.',true);return;}
    const titles={openvpn:'OpenVPN TCP',wireguard:'WireGuard UDP',cisco:'Cisco TCP',l2tp:'L2TP UDP',ikev2:'IKEv2 UDP'};
    const labels={socket_busy:'پورت روی همان نوع انتقال در استفاده است',rule_busy:'پورت با قاعدهٔ شبکهٔ سرور تداخل دارد',failed:'اجرا ناموفق بود',unknown:'نتیجه نامشخص است، وضعیت فعال را بررسی کنید',queued:'در صف',running:'در اجرا',waiting:'انتظار پایان نشست‌ها',checked:'بررسی موفق',conflict:'تداخل یا تغییر نسخه',unsupported:'ناسازگار',expired:'پایان مهلت',blocked:'تغییر مسدود شد',applied:'اجرا شد',rolled_back:'بازگشت انجام شد',reverted:'بازگشت خودکار',cancelled:'لغو شد',drift:'مغایرت با سرور',unchanged:'بدون تغییر',manual_review:'نیازمند بررسی'};
    const box=el('details'), body=el('div',null,'ovlp-execution');
    box.append(el('summary','تغییر پورت و رنج IP • '+node.label),body);root.append(box);
    let key,field=1,timer,version=0,pending=false;
    const clone=x=>JSON.parse(JSON.stringify(x));
    const same=(a,b)=>Object.keys(titles).every(k=>String(a?.[k])===String(b?.[k]));
    function draw(){
      clearTimeout(timer);
      const seq=++version, rev=state.revision, info=state.rollouts?.[uuid], s=info?.stats;
      const j=info?.jobs?.[0], p=s?.parallel||{}, m=s?.migration||{}, aliases=p.aliases||{};
      const draft=state.config.network?.[uuid];
      body.replaceChildren();
      async function reload(){
        if(seq!==version||!box.isConnected)return;
        if(busy){timer=setTimeout(reload,1500);return;}
        try{
          const next=await request();
          if(busy){timer=setTimeout(reload,1500);return;}
          if(seq!==version||next.revision<state.revision){
            if(seq===version)timer=setTimeout(reload,1500);
            return;
          }
          state=next;draw();
        }catch(e){note(body,e.message,true);body.append(button('تلاش دوباره',reload));}
      }
      async function send(action,target=0,extra={},plan){
        if(pending)return;
        pending=true;
        while(busy)await new Promise(resolve=>setTimeout(resolve,200));
        pending=false;
        if(seq!==version)return;
        busy=true;clearTimeout(timer);
        const msg=note(body,'در حال ثبت درخواست…');
        try{
          let current=await request();
          if(!same(current.config.network?.[uuid],draft)){
            state=current;draw();note(body,'پیش‌نویس این سرور تغییر کرده است. مقادیر تازه را بررسی کنید.',true);return;
          }
          const live=current.rollouts?.[uuid]?.stats;
          if(plan&&(!same(live?.observed,s.observed)||!same(live?.migration?.plan,m.plan)||JSON.stringify(live?.parallel?.aliases||{})!==JSON.stringify(aliases))){
            state=current;draw();note(body,'وضعیت واقعی سرور تغییر کرده است. دوباره بررسی کنید.',true);return;
          }
          async function post(section,values){
            const result=await request('',{section,values,revision:current.revision,csrf:current.csrf});
            current=await request();
            if(current.revision!==result.revision&&section==='network'&&!same(current.config.network?.[uuid],values.plan))throw Error('پیش‌نویس همین سرور تغییر کرد. وضعیت را دریافت کنید.');
            state=current;
          }
          if(plan&&!same(plan,draft))await post('network',{uuid,plan});
          await post('rollout',{uuid,action,target:Number(target),...extra});
          draw();
        }catch(e){msg.textContent=e.message;msg.className='ovlp-warn';body.append(button('دریافت وضعیت',reload));}
        finally{busy=false;}
      }
      function maintenance(text,act,id,extra={},token=node.label){
        return button(text,()=>{
          if(window.prompt(node.label+' • '+text+'\nپنجرهٔ ۱۵ دقیقه‌ای، فقط پس از پایان نشست‌ها. برای تأیید بنویسید '+token)===String(token))
            send(act,id,{maintenance:900,...extra});
        });
      }
      if(info)row(body,'گزارش سرور',date(info.seen));
      if(p.last==='reverted'||m.last==='reverted')note(body,'در سابقهٔ سرور بازگشت ثبت شده است. مقدار فعال را بررسی کنید.');
      if(j){
        const what={apply:'آزمایش پورت',mapply:'آزمایش رنج یا IPsec',confirm:'تأیید اتصال',promote:'انتقال پورت اصلی',mconfirm:'تثبیت تغییر',rollback:'بازگشت',mrollback:'بازگشت',check:'فقط بررسی',mcheck:'فقط بررسی'};
        row(body,(what[j.action]||j.action)+' • '+j.id,labels[j.status]||j.status);
      }
      if(['queued','running','waiting'].includes(j?.status)){
        note(body,j.status==='waiting'?'انتظار برای پایان نشست‌ها یا همگام‌سازی سرور. اتصال کاربران قطع نمی‌شود.':'پاسخ سرور خودکار نمایش داده می‌شود.');
        row(body,'مهلت درخواست',date(Number(j.created)+900));
        if(state.now-info.seen>150)note(body,'گزارش سرور به‌روز نیست.',true);
        if(j.status!=='running')body.append(button('بازگشت • لغو درخواست',()=>send('cancel',j.id)));
        timer=setTimeout(reload,3000);return;
      }
      if(!s?.observed||state.now-info.seen>150||s.error||p.error||['manual_review','changing'].includes(s.cutover?.phase)){
        note(body,'گزارش معتبر و تازه در دسترس نیست. اجرا متوقف است.',true);
        body.append(button('دریافت وضعیت',reload));if(box.open)timer=setTimeout(reload,10000);return;
      }
      const base=clone(m.plan||s.observed);
      for(const [k,v] of Object.entries(aliases))base[k][1]=v;
      const changes=Object.keys(titles).flatMap(k=>base[k].map((v,i)=>draft?.[k]&&draft[k][i]!==v?[k,i]:null).filter(Boolean));
      const trial=p.id&&!p.confirmed, native=m.phase==='trial';
      if(trial||native){
        const t=native?m:p;
        note(body,native?'تغییر آزمایشی • '+Object.keys(titles).filter(k=>String(m.plan[k])!==String(raw[k])).map(k=>titles[k]+' '+m.plan[k].join(' / ')).join('، '):
          'پورت آزمایشی • '+Object.keys(aliases).filter(k=>aliases[k]!==p.previous_confirmed?.aliases?.[k]).map(k=>titles[k]+' '+aliases[k]).join('، '));
        note(body,'اتصال و اینترنت را تا '+date(t.until)+' تست کنید. بدون تأیید، بازگشت خودکار انجام می‌شود.');
        if(t.until>state.now){
          if(native)body.append(button('تأیید نهایی',()=>send('mconfirm',m.id)));
          else {
            const protocol=Object.keys(aliases)[0],oldPort=s.observed[protocol][1],newPort=aliases[protocol];
            row(body,'پورت اصلی فعلی',oldPort);
            if(Object.keys(aliases).length===1 && s.promote_version===1){
              note(body,'بعد از تست، پورت '+newPort+' اصلی و '+oldPort+' بسته می‌شود.');
              body.append(maintenance('تأیید نهایی • بستن '+oldPort,'finish',p.id,{protocol,oldPort,newPort},oldPort));
            }
          }
        }
        body.append(native?maintenance('بازگشت','mrollback',t.id):button('بازگشت',()=>send('rollback',t.id)));
        timer=setTimeout(reload,10000);return;
      }
      if(m.phase&&m.phase!=='confirmed'){
        note(body,labels[m.phase]||m.phase,true);timer=setTimeout(reload,10000);return;
      }
      if(Object.keys(aliases).length===1){key=Object.keys(aliases)[0];field=1;}
      if(!key)[key,field]=changes.length===1?changes[0]:[Object.keys(aliases)[0]||'openvpn',1];
      function picker(title,opts,val,fn){
        const l=el('label',title),select=el('select');
        for(const [v,t] of Object.entries(opts)){const o=el('option',t);o.value=v;select.append(o);}
        select.value=String(val);select.onchange=()=>{fn(select.value);draw();};l.append(select);body.append(l);
      }
      if(!Object.keys(aliases).length)picker('پروتکل',titles,key,k=>{key=k;field=1;});
      row(body,'پورت اصلی '+titles[key],s.observed[key][1]);
      row(body,'رنج تخصیص IP',base[key][0]);
      if(changes.some(([k,i])=>k===key&&i===field))note(body,'مقدار کادر زیر پیش‌نویس است. مقدار فعال در بالا آمده است.');
      if(aliases[key])row(body,titles[key]+' • موازی تأییدشده',aliases[key]);
      if(!Object.keys(aliases).length)picker('نوع تغییر',key==='ikev2'?{0:'رنج IP',1:'پورت',2:'NAT-T'}:{0:'رنج IP',1:'پورت'},field,v=>field=Number(v));
      if(field&&aliases[key]){
        const oldPort=s.observed[key][1],newPort=aliases[key];
        if(s.promote_version===1)body.append(maintenance('تأیید نهایی • اصلی کردن '+newPort+' و بستن '+oldPort,'promote',p.id,{protocol:key,oldPort,newPort},oldPort));
        if(Object.keys(aliases).length===1)body.append(button('بازگشت • حذف پورت موازی '+newPort,()=>{if(window.confirm('اتصال از '+newPort+' قطع خواهد شد. ادامه؟'))send('rollback',p.id);}));
        return;
      }
      const parallel=field===1&&['openvpn','wireguard','cisco'].includes(key);
      const simple=['openvpn','wireguard','cisco'].includes(key);
      const check=simple?(parallel?'trial':'mtrial'):'mcheck';
      if(parallel)note(body,'پورت ۴۴۳ و پورت‌های آزاد از ۱۰۲۴ تا '+((s.port_limit||32768)-1)+' مجازند.'+(key==='cisco'?' پورت ۸۰ هم مجاز است.':'')+'');
      if(!field&&key!=='l2tp')note(body,'زیرشبکه‌ای از '+raw[key][0]+' تا /28'+(key==='wireguard'?' با همان آدرس شروع، فقط برای تخصیص جدید پس از تأیید':''));
      else if(!parallel)note(body,'تغییر مستقیم IPsec به کلاینت سازگار نیاز دارد.',true);
      const input=el('input'),label=el('label',field?'پورت جدید':key==='l2tp'?'شروع-پایان IPv4':'شبکه IPv4 / CIDR');
      input.dir='ltr';input.required=true;input.autocomplete='off';
      if(field){input.type='text';input.inputMode='numeric';input.pattern='[0-9]{1,5}';}
      input.value=draft?.[key]?.[field]??base[key][field];
      const bar=el('div',null,'ovlp-links');label.append(input);body.append(label,bar);
      function update(){
        if(field)input.value=String(input.value).trim().replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)&15));
        const plan=clone(base);
        plan[key][field]=field?Number(input.value):input.value.trim();
        bar.replaceChildren();
        const text=titles[key]+' • '+plan[key][field];
        if(!simple&&same(plan,draft)&&changes.length===1&&j?.action===check&&j.status==='checked'&&Number(j.revision)===rev&&state.now-j.modified<600){
          bar.append(parallel?button('فعال‌سازی آزمایشی '+text,()=>send('apply',j.id)):maintenance('اجرای آزمایشی '+text,'mapply',j.id));return;
        }
        if(parallel&&[1701,1812,1813,1819,4500,7080,7081,7443,10050,12345].includes(plan[key][1])){note(bar,'این پورت برای سرویس دیگری رزرو شده است.',true);return;}
        const b=button(simple?'اعمال آزمایشی':'ثبت و بررسی روی '+node.label,()=>{
          if(changes.length&&!same(plan,draft)&&!window.confirm('پیش‌نویس قبلی این سرور با '+text+' جایگزین شود؟'))return;
          if(simple&&!parallel&&window.prompt(node.label+' • '+text+'\nپنجره نگهداری ۱۵ دقیقه‌ای بعد از پایان نشست‌ها. نام سرور را وارد کنید.')!==node.label)return;
          send(check,0,check==='mtrial'?{maintenance:900}:{},plan);
        });
        const port=plan[key][field];
        let why='';
        if(!input.checkValidity()||!String(port).trim()||(field&&(!Number.isInteger(port)||port<1||port>65535)))why='مقدار معتبر وارد کنید.';
        else if(same(plan,base))why='برای اعمال، مقدار جدید را وارد کنید.';
        else if(parallel&&port!==443&&!(key==='cisco'&&port===80)&&(port<1024||port>=(s.port_limit||32768)))why='این پورت خارج از محدودهٔ مجاز سرور است.';
        else if(parallel&&key!=='wireguard'&&base[key==='cisco'?'openvpn':'cisco'][1]===port)why='این پورت TCP در اختیار پروتکل دیگر است.';
        else if(parallel&&key==='wireguard'&&[...base.l2tp.slice(1),...base.ikev2.slice(1)].includes(port))why='این پورت UDP در اختیار IPsec است.';
        b.disabled=!!why;bar.append(b);
        if(why)note(bar,why,!same(plan,base));
      }
      input.oninput=update;update();
      if(m.phase==='confirmed'&&!m.port_cutover&&!parallel&&m.plan?.[key]?.[field]!==raw[key][field])body.append(maintenance('بازگشت آخرین تغییر اصلی سرور • '+m.id,'mrollback',m.id));
    }
    box.ontoggle=()=>{if(box.open&&!busy&&state.now-(state.rollouts?.[uuid]?.seen||0)>150)draw();};
    draw();
  }
  function editLinks(root,node) {
    if(!node.uuid) return;
    const actions=el('div',null,'ovlp-links');
    for(const [tab,selector,title] of [['serverlist','.edit_btn_s','ویرایش سرور'],['ras','.ras-edit','ویرایش RAS']]){
      const matches=[...document.querySelectorAll('#'+tab+' tr[data-server-uuid]')]
        .filter(tr=>tr.dataset.serverUuid===node.uuid);
      const target=matches.length===1 && matches[0].querySelector(selector);
      const nav=document.getElementById(tab+'-tab');
      if(!target || !nav) continue;
      actions.append(button(title,()=>{
        if(!target.isConnected || target.closest('tr')?.dataset.serverUuid!==node.uuid)
          return note(root,'فهرست سرورها تغییر کرده است. صفحه را تازه کنید.',true);
        nav.click();
        target.click();
      }));
    }
    if(actions.childElementCount) root.append(actions);
    else note(root,'برای ویرایش، فهرست سرورها را تازه کنید.',true);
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
          Object.assign(state,{snapshot:data.snapshot, rollouts:data.rollouts, now:data.now, csrf:data.csrf, expires:data.expires});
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
          editLinks(root,node);networkEditor(root,node);
          row(root,'ثبت نود',({pending:'در انتظار تأیید',active:'فعال',unregistered:'ثبت‌نشده'})[node.status]||node.status,node.status==='active'?'ovlp-ok':'ovlp-warn');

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
        row(root,'چک‌سام آرشیوهای بخشی',m?.verified?'در آخرین بررسی تأیید شد':'تأیید نشده',m?.verified?'ovlp-ok':'ovlp-warn');
        note(root,'این گزارش دوره‌ای فقط آرشیو اتصال و مصرف روزانه را پوشش می‌دهد. وضعیت زنده و پشتیبان کامل در کادر پایین است.');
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
