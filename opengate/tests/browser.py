"""Use the runner's installed browser. The fixture never contacts a server."""
from pathlib import Path
import shutil
import subprocess
import tempfile

assets = Path(__file__).resolve().parents[1] / 'assets'
js = (assets/'ovl-panel.js').read_text()
css = (assets/'ovl-panel.css').read_text()
browser = shutil.which('google-chrome') or shutil.which('chromium')
if not browser:
    raise SystemExit('Chrome required')
tabs = 'general protocols security monitoring maintenance notifications database audit'.split()
panes = ''.join(f'<div class="active"><section class="ovlp" data-panel="{key}"></section></div>' for key in tabs)
fixture = """
const now=1700000000;
const config={
 general:{calendar:'persian',zone:'Asia/Tehran',unit:'MiB',density:'normal',digits:'arabext'},
 security:{writeMinutes:'10'},
 notifications:{serviceAlerts:'on',nodeAlerts:'on',diskPercent:'85',backupDays:'14'}
};
const snapshot={
 time:now,host:{cpu:5,ram:55,disk:90,free:15000000},services:{redis:'inactive',mariadb:'active'},
 maintenance:{last:now,next:'Fri 2027-01-01 00:18:50 +0330',result:'success',timer:'active',sessions:180,usage:365,journal:30,archive:now,verified:true},
 nodes:[{label:'Example <img src=x>',status:'pending',port:443,endpoints:[{protocol:'ocserv',transport:'radius',active:2}]}],
 database:[{name:'ovl_unified_capacity_reservations',engine:'InnoDB',bytes:12000000}]
};
const data={config,snapshot,now,csrf:'test',revision:12,expires:now+600,
 history:Array.from({length:12},(_,i)=>({section:'general',actor_id:7,revision:12-i,changed_at:now-i}))};
let calls=0;
window.fetch=async (url,opt)=>{
 if(opt.method==='POST'){
  const body=JSON.parse(opt.body);
  if(body.csrf!=='test'||body.revision!==data.revision)throw Error('wrong revision');
  calls++;
  if(body.section!=='restore')config[body.section]=body.values;
  data.revision++;
 }
 return {ok:true,json:async()=>JSON.parse(JSON.stringify(data))};
};
"""
checks = """
(async()=>{
 const wait=()=>new Promise(resolve=>setTimeout(resolve,35));
 const pane=k=>document.querySelector('[data-panel="'+k+'"]');
 const ok=(v,msg)=>{if(!v)throw Error(msg);};
 await wait();
 ok(document.querySelectorAll('.ovlp h2').length===8,'missing tabs');
 ok(!document.querySelector('img')&&pane('protocols').textContent.includes('RADIUS'),'unsafe protocol display');
 ok(pane('notifications').textContent.includes('redis'),'missing alert');
 ok(pane('maintenance').textContent.includes('success'),'maintenance');
 ok(pane('security').querySelector('select'),'security');
 ok(pane('monitoring').querySelectorAll('meter').length===3,'metrics');
 pane('general').querySelector('[name=unit]').value='GiB';
 pane('general').querySelector('[type=submit]').click();
 await wait();
 ok(calls===1&&pane('database').textContent.includes('GiB'),'save');
 pane('database').querySelector('details').open=true;
 const log=pane('audit');
 ok(log.querySelectorAll('.ovlp-line').length===10,'pagination');
 const input=log.querySelector('input');
 input.value='missing';input.dispatchEvent(new Event('input'));
 ok(!log.querySelector('.ovlp-line'),'search');
 input.value='';input.dispatchEvent(new Event('input'));
 window.confirm=()=>true;
 log.querySelector('.ovlp-line button').click();
 await wait();
 ok(calls===2,'restore');
 pane('database').querySelector('details').open=true;
 ok(document.body.clientWidth===WIDTH,'fixture width');
 for(const p of document.querySelectorAll('.ovlp'))ok(p.scrollWidth<=p.clientWidth+1,'overflow '+p.dataset.panel);
 document.body.textContent='PASS-'+WIDTH;
})().catch(err=>{document.body.textContent='FAIL '+err.message;});
"""
with tempfile.TemporaryDirectory() as tmp:
    for width in [320,390,768,1440]:
        path = Path(tmp)/'index.html'
        path.write_text(f'<!doctype html><meta charset="utf-8"><body dir="rtl" style="margin:0;width:{width}px">'
                        f'<style>{css}</style>{panes}<script>{fixture}</script><script>{js}</script>'
                        f'<script>const WIDTH={width};{checks}</script></body>')
        run = subprocess.run([browser, '--headless', '--disable-gpu', '--disable-background-networking',
                              '--user-data-dir='+tmp+'/profile', '--virtual-time-budget=3000',
                              '--dump-dom', path.as_uri()], capture_output=True, timeout=30, text=True)
        if run.returncode or f'>PASS-{width}<' not in run.stdout:
            raise SystemExit(run.stdout[-500:] + run.stderr[-350:])
        print('Panel browser fixture OK', width)
