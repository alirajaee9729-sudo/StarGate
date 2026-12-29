"""CLI collector. No writes to application tables and no secrets in output."""
import hashlib
import json
import re
import shutil
import subprocess
import time
from datetime import datetime
from pathlib import Path


def run(argv):
    return subprocess.run(argv, capture_output=True, timeout=6, check=True,
                          text=True).stdout.strip()


def sql(query):
    raw = run(["mariadb", "--no-defaults", "--protocol=socket", "-BN", "opengate",
               "-e", "START TRANSACTION READ ONLY; " + query + "; COMMIT"])
    return [line.split("\t") for line in raw.splitlines()]


def read_cpu():
    ticks = list(map(int, Path("/proc/stat").read_text().splitlines()[0].split()[1:9]))
    return sum(ticks), sum(ticks[3:5])


def host():
    total, idle = read_cpu()
    time.sleep(.25)
    end, idle_end = read_cpu()
    memory = {line.split(':')[0]: int(line.split()[1])
              for line in Path('/proc/meminfo').read_text().splitlines()}
    disk = shutil.disk_usage('/')
    return dict(cpu=round(100*(1-(idle_end-idle)/max(1, end-total)), 1),
                ram=round(100*(1-memory['MemAvailable']/memory['MemTotal']), 1),
                disk=round(100*disk.used/disk.total, 1), free=disk.free)


def services():
    units = ['apache2', 'mariadb', 'redis-server', 'freeradius', 'go-auth-api',
             'go-status-api', 'ovl-unified-shadow-api']
    return {name: run(['systemctl', 'show', name+'.service',
                       '-p', 'ActiveState', '--value']) or 'unknown' for name in units}


def maintenance():
    next_run = run(['systemctl', 'show', 'opengate-maintenance.timer',
                    '-p', 'NextElapseUSecRealtime', '--value'])
    result = run(['systemctl', 'show', 'opengate-maintenance.service',
                  '-p', 'Result', '--value'])
    state = run(['systemctl', 'show', 'opengate-maintenance.timer',
                 '-p', 'ActiveState', '--value'])
    out = dict(next=next_run, result=result, timer=state)
    base = Path('/var/backups/opengate-maintenance')
    for folder in sorted(base.glob('????????-??????'), reverse=True):
        manifest = folder/'MANIFEST.txt'
        if folder.is_symlink() or not manifest.is_file() or manifest.is_symlink():
            continue
        data = dict(line.split('=', 1) for line in manifest.read_text().splitlines() if '=' in line)
        if 'last' not in out:
            out.update(last=int(datetime.fromisoformat(data['created']).timestamp()),
                       sessions=int(data['state_connect_retention_days']),
                       usage=int(data['daily_usage_customer_retention_days']),
                       journal=int(data['journal_retention_days']))
        checks = folder/'SHA256SUMS'
        if not checks.is_file() or checks.is_symlink() or not checks.stat().st_size:
            continue
        out['archive'] = int(datetime.fromisoformat(data['created']).timestamp())
        out['verified'] = False
        seen = set()
        for row in checks.read_text().splitlines():
            digest, name = row.split(maxsplit=1)
            path = Path(name)
            if (path.parent != folder or path.is_symlink() or
                    not re.fullmatch(r'(state_connect|daily_usage_customer)-older-\d+d\.sql\.gz', path.name)):
                return out
            h = hashlib.sha256()
            with path.open('rb') as stream:
                for block in iter(lambda: stream.read(262144), b''):
                    h.update(block)
            if digest != h.hexdigest():
                return out
            seen.add(path.name.split('-')[0])
        out['verified'] = seen == {'state_connect', 'daily_usage_customer'}
        break
    return out


def nodes():
    rows = sql("""SELECT n.node_uuid,s.name,n.status,s.ovpn_port,e.protocol,e.transport,
                  SUM(e.status='active') FROM ovl_nodes n
                  JOIN ovl_server_registry r USING(server_uuid)
                  JOIN server s USING(server_uuid)
                  LEFT JOIN ovl_radius_endpoints e ON e.server_uuid=n.server_uuid
                  AND e.protocol IN ('wireguard','ikev2','l2tp','ocserv')
                  WHERE r.status='active'
                  GROUP BY n.node_uuid,s.name,n.status,s.ovpn_port,e.protocol,e.transport
                  ORDER BY s.name,n.node_uuid,e.protocol""")
    items = {}
    for key, label, status, port, protocol, transport, count in rows:
        node = items.setdefault(key, dict(label=label, status=status, port=port, endpoints=[]))
        if protocol != 'NULL':
            node['endpoints'].append(dict(protocol=protocol, transport=transport, active=int(count)))
    return list(items.values())


def database():
    tables = sql("""SELECT TABLE_NAME, ENGINE, COALESCE(DATA_LENGTH+INDEX_LENGTH,0)
                    FROM information_schema.TABLES WHERE TABLE_SCHEMA=DATABASE()
                    AND TABLE_TYPE='BASE TABLE' ORDER BY 3 DESC""")
    return [dict(name=name, engine=engine, bytes=int(size)) for name, engine, size in tables]


if __name__ == '__main__':
    report = {}
    for section in (host, services, maintenance, nodes, database):
        try:
            report[section.__name__] = section()
        except (OSError, ValueError, KeyError, subprocess.SubprocessError):
            report[section.__name__] = None
    report['time'] = int(time.time())
    print(json.dumps(report, ensure_ascii=False))
