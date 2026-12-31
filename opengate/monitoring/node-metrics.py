#!/usr/bin/python3
"""Read-only OVL node metrics. No user identities or secrets are returned."""
import json, os, re, shutil, subprocess, time
from pathlib import Path

def command(args):
    try:
        return subprocess.run(args, capture_output=True, text=True, timeout=3,
                              check=True).stdout.strip()
    except (OSError, subprocess.SubprocessError):
        return None

def ticks():
    a = list(map(int, Path('/proc/stat').read_text().splitlines()[0].split()[1:9]))
    return sum(a), a[3] + a[4]

def counters():
    rx = tx = 0
    for line in Path('/proc/net/dev').read_text().splitlines()[2:]:
        name, data = line.split(':', 1)
        name = name.strip()
        # Only hardware-backed interfaces, avoiding duplicate VPN tunnel traffic.
        if not (Path('/sys/class/net') / name / 'device').exists():
            continue
        values = data.split()
        rx += int(values[0]); tx += int(values[8])
    return rx, tx

def unit(name):
    s = command(['systemctl','show',name,'-p','ActiveState','--value'])
    return s if s in ('active','inactive','failed','activating','deactivating') else 'unknown'

def main():
    t1, i1 = ticks(); r1, w1 = counters(); start = time.monotonic()
    time.sleep(.3)
    t2, i2 = ticks(); r2, w2 = counters(); elapsed = time.monotonic()-start
    mem = {line.split(':')[0]:int(line.split()[1])*1024
           for line in Path('/proc/meminfo').read_text().splitlines()}
    disk = shutil.disk_usage('/')
    ipsec = command(['ipsec','statusall'])
    wg = command(['wg','show','interfaces'])
    oc = command(['occtl','--json','show','status'])
    try:
        ocstate = json.loads(oc).get('Status','').lower() if oc else ''
    except (ValueError, AttributeError):
        ocstate = ''
    units = command(['systemctl','list-units','--all','--type=service','--plain','--no-legend',
                     'openvpn@*.service','openvpn-server@*.service'])
    ov = 'unknown' if units is None else ('active' if any(
        len(x.split()) >= 3 and x.split()[1:3] == ['loaded','active']
        for x in units.splitlines()) else 'inactive')
    xl = unit('xl2tpd.service')
    def ipstate(version, prerequisite=True):
        if ipsec is None: return 'unknown'
        if not prerequisite: return 'inactive' if xl != 'unknown' else 'unknown'
        return 'active' if re.search(r'\b'+version+r'\b',ipsec) and 'Status of IKE charon daemon' in ipsec else 'inactive'
    return {
      'cpu': round(max(0,min(100,100*(1-(i2-i1)/max(1,t2-t1)))),1),
      'ram_used':mem['MemTotal']-mem['MemAvailable'], 'ram_total':mem['MemTotal'],
      'disk_used':disk.used, 'disk_total':disk.total,
      'rx_bps':max(0,round((r2-r1)/elapsed)), 'tx_bps':max(0,round((w2-w1)/elapsed)),
      'uptime':int(float(Path('/proc/uptime').read_text().split()[0])),
      'protocols':{'OpenVPN':ov, 'WireGuard':('active' if wg else 'inactive') if wg is not None else 'unknown',
       'Cisco':('active' if ocstate=='online' else 'inactive') if ocstate else 'unknown',
       'L2TP':ipstate('IKEv1',xl=='active'), 'IKEv2':ipstate('IKEv2')}
    }

if __name__ == '__main__':
    print(json.dumps(main(),separators=(',',':')))
