#!/usr/bin/python3
"""Collect registered OVL nodes over existing, host-key-verified SSH."""
import concurrent.futures, ipaddress, json, os, subprocess, tempfile, time
from pathlib import Path

BASE=Path('/var/lib/ovl-monitoring')
SCRIPT=Path('/usr/local/lib/ovl-monitoring/node-metrics.py')
def inventory():
    q="""SELECT JSON_OBJECT('uuid',s.server_uuid,'name',s.name,'address',s.api_ip)
         FROM server s JOIN ovl_server_registry r USING(server_uuid)
         WHERE r.status IN ('active','maintenance') ORDER BY s.name,s.server_uuid"""
    out=subprocess.run(['mariadb','--no-defaults','--protocol=socket','-BN','opengate','-e',q],
                       capture_output=True,text=True,check=True,timeout=8).stdout
    return [json.loads(line) for line in out.splitlines() if line]

def collect(node, script):
    result={'uuid':node['uuid'],'name':node['name'],'seen':int(time.time()),'status':'unavailable'}
    try:
        address=str(ipaddress.ip_address(node['address']))
        if not ipaddress.ip_address(address).is_private or ipaddress.ip_address(address).is_loopback: raise ValueError('invalid address')
        p=subprocess.run(['ssh','-T','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes',
          '-o','ConnectTimeout=4','-o','ConnectionAttempts=1','-o','ServerAliveInterval=3',
          '-p','1010','root@'+address,'python3','-I','-'],
          input=script,capture_output=True,text=True,timeout=12,check=True)
        if len(p.stdout)>16384: raise ValueError('oversize')
        metrics=json.loads(p.stdout)
        required=('cpu','ram_used','ram_total','disk_used','disk_total','rx_bps','tx_bps','uptime')
        if not all(type(metrics.get(k)) in (int,float) and metrics[k]>=0 for k in required):
            raise ValueError('invalid metrics')
        if not isinstance(metrics.get('protocols'),dict): raise ValueError('invalid protocols')
        result.update(status='online',seen=int(time.time()),metrics=metrics)
    except (ValueError,TypeError,OSError,subprocess.SubprocessError):
        pass
    return result

def main():
    nodes=inventory()
    script=SCRIPT.read_text()
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        futures=[pool.submit(collect,n,script) for n in nodes]
        results=[f.result() for f in futures]
    # Reuse the dashboard's reconciled, read-only session counts when fresh.
    try:
        dash=json.loads(Path('/var/lib/ovl-dashboard/live.json').read_text())
        if 0 <= time.time()-dash['at'] <= 90:
            byname={}
            for n in dash['nodes']: byname.setdefault(n['name'],[]).append(n)
            for n in results:
                matches=byname.get(n['name'],[])
                if len(matches)==1 and matches[0].get('registered'):
                    n['sessions']={k:v for k,v in matches[0].get('checks',{}).items()
                                   if type(v) is int and v>=0}
    except (OSError,ValueError,KeyError,TypeError):
        pass
    data={'time':int(time.time()),'nodes':results}
    fd,tmp=tempfile.mkstemp(dir=BASE)
    try:
        with os.fdopen(fd,'w') as f: json.dump(data,f,ensure_ascii=False)
        import grp
        os.chown(tmp,0,grp.getgrnam('www-data').gr_gid)
        os.chmod(tmp,0o640)
        os.replace(tmp,BASE/'snapshot.json')
    finally:
        if os.path.exists(tmp): os.unlink(tmp)
if __name__=='__main__': main()
