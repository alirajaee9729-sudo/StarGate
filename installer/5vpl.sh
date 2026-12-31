#!/usr/bin/env bash
# OVL five-protocol installer. Read the bilingual guide before use.
set -euo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C.UTF-8
umask 077
[[ -x /usr/bin/python3 ]] || { echo "Install python3 first." >&2; exit 1; }
exec /usr/bin/python3 -I -B - "$@" 3<&0 <<'OVL_PYTHON'
"""OVL 5vpl 2.0.0 - fresh VPN nodes only. No panel or peer-node writes."""
import argparse, base64, contextlib, datetime, fcntl, getpass, hashlib
import io, ipaddress, itertools, json, os, re, shlex, shutil, socket, ssl
import stat, subprocess as sp, sys, tarfile, tempfile, time
from pathlib import Path as P
from string import Template
from urllib.parse import urlsplit
from urllib import request

VERSION = "2.0.0"
ORDER = ("openvpn", "wireguard", "cisco", "l2tp", "ikev2")
LABEL = dict(zip(ORDER, ("OpenVPN", "WireGuard", "Cisco (ocserv)", "L2TP/IPsec", "IKEv2")))
PREFIX = dict(zip(ORDER, ("OVPN","WG","OC","L2TP","IKE")))
BASE = P("/etc/ovl")
STATE = BASE / "5vpl.conf"
ASSETS = {}
SITE_KEYS = ("GATE","PEER_HOST","IKE_HOST","OC_HOST","L2TP_HOST","CONTROL_IP")
class Stop(Exception):
    pass

def check(ok, message):
    if not ok:
        raise Stop(message)

def run(*a, data=None, timeout=60, soft=False, env=None):
    r = sp.run(list(map(str,a)), input=data, stdin=sp.DEVNULL if data is None else None,
               stdout=sp.PIPE, stderr=sp.PIPE, text=True, timeout=timeout, env=env)
    if r.returncode and not soft:
        # Never echo the full command, a daemon config, or stderr containing credentials.
        raise Stop(f"{P(a[0]).name} {a[1] if len(a)>1 and not str(a[1]).startswith('/') else ''} exited {r.returncode}")
    return r.stdout.strip() if not r.returncode else ""

def ipv4(v):
    a=ipaddress.IPv4Address(v)
    check(not (a.is_multicast or a.is_loopback or a.is_unspecified or a.is_link_local
               or a.is_reserved), "Use a unicast IPv4 address.")
    return str(a)

def cidr(v):
    n=ipaddress.IPv4Network(v)
    check(n.prefixlen==24 and ipv4(str(n.network_address)) and any(n.subnet_of(ipaddress.IPv4Network(r)) for r in ("10.0.0.0/8","172.16.0.0/12","192.168.0.0/16")),"Choose private IPv4 space.")
    check(n.prefixlen==24 and ipv4(str(n.network_address)), "Use an aligned IPv4 /24.")
    return str(n)

def bounded(lo,hi):
    def validate(v):
        check(re.fullmatch(r'[0-9]{1,6}',v) and lo<=int(v)<=hi, f"Use {lo}..{hi}.")
        return str(int(v))
    return validate

def pattern(regex, hint):
    def validate(v):
        check(re.fullmatch(regex,v),hint)
        return v
    return validate

def options(*values):
    return pattern("(?:"+"|".join(map(re.escape,values))+")","Choose: "+", ".join(values))

def domain(v):
    v=v.lower()
    check(3<=len(v)<=253 and "." in v and not v.split(".")[-1].isdigit()
          and all(re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?",x) for x in v.split(".")),
          "Use a DNS name in ASCII, without a scheme, port or path.")
    return v

def dns(v):
    pair=[ipv4(i.strip()) for i in v.split(",")]
    check(len(pair)==2 and len(set(pair))==2,"Use two distinct IPv4 addresses separated by a comma.")
    return ",".join(pair)

def port(v):
    return bounded(1,65535)(v)

def ca_path(v):
    if v=="system": return v
    check(re.fullmatch(r'/[A-Za-z0-9_./-]{1,240}',v) and '..' not in P(v).parts,"Use an absolute CA path or system.")
    return v

def default_route(host=None):
    if not shutil.which("ip"): return {}
    args=["get",host] if host else ["show","default"]
    return (json.loads(run("ip","-j","-4","route",*args,soft=True) or "[]") or [{}])[0]

def local_addrs():
    if not shutil.which("ip"): return []
    return [a['local'] for d in json.loads(run("ip","-j","-4","addr","show",soft=True) or "[]")
            for a in d.get("addr_info",[]) if a.get('scope')=='global']

def site_defaults(path):
    if not path: return {}
    p=P(path)
    st=p.lstat()
    check(stat.S_ISREG(st.st_mode) and not st.st_mode & 0o077 and st.st_uid==os.geteuid()
          and st.st_size<4096, "Site JSON must be a private, regular file owned by the operator.")
    d=json.loads(p.read_text())
    check(isinstance(d,dict) and set(d)<=set(SITE_KEYS) and all(type(v)==str for v in d.values()),
          "Only documented, non-secret site IPs are allowed.")
    return {k:ipv4(v) for k,v in d.items()}

class Wizard:
    def __init__(self, plan=False, site=None, reader=None):
        self.c={}
        self.site=site or {}
        self.plan=plan
        self.reader=reader
        self.secrets={}
        self.listeners={}
        self.enabled=[]
        self.pools={}
        self.routes={}
        self.answers=[]
        self.addrs=local_addrs() if not reader else ['192.0.2.31','10.90.0.31']
        self.default={'dev':'eth0'} if reader else default_route()
    def ask(self,k,label,default=None,validate=None,hide=False):
        if k in self.site: default=self.site[k]
        display=f"{k} | {label}" + (f" [{default}]" if default not in (None,"") else " [required]") + ": "
        while True:
            if self.reader:
                value=self.reader(k,default)
            elif hide and self.plan:
                print(k+" | "+label+" [hidden; skipped in plan]")
                return
            elif hide:
                check(sys.stdin.isatty(),"Use an interactive terminal for secrets.")
                import warnings
                warnings.filterwarnings('error',category=getpass.GetPassWarning)
                try: value=getpass.getpass(display)
                except getpass.GetPassWarning: raise Stop("No secure terminal input; refusing to echo a secret.")
            else:
                value=input(display).strip()
            v=value or (str(default) if default is not None else "")
            try:
                check(v and len(v)<=320 and v.isascii() and v.isprintable(),"A printable ASCII value is required.")
                if validate: v=validate(v)
                if hide: self.secrets[k]=v
                else: self.c[k]=v
                self.answers.append(k)
                return v
            except (Stop,ValueError) as e:
                if self.reader: raise
                print("Invalid value." if hide else "Invalid: "+str(e))
    def yes(self,k,label,default='y'):
        return self.ask(k,label,default,lambda v:options('y','n')(v.lower().replace("yes","y").replace("no","n") if v.lower() in ('yes','no') else v.lower()))=='y'
    def secret(self,k,label,lo=16,hi=128,extra="._-"):
        return self.ask(k,label+" (hidden)",None,pattern(r"[A-Za-z0-9"+re.escape(extra)+r"]{"+str(lo)+","+str(hi)+"}","Invalid secret format."),True)
    def listen(self,key,label,default,proto,optional=False):
        v=self.ask(key,label,default,bounded(0 if optional else 1,65535))
        if v!='0': self.reserve(proto,v,key)
        return v
    def reserve(self,proto,v,name):
        pair=proto,int(v)
        check(pair not in self.listeners,f"{proto}/{v} conflicts with {self.listeners.get(pair)}.")
        self.listeners[pair]=name
    def route(self,ip):
        if self.reader: return {'prefsrc':self.addrs[-1],'dev':'eth0'}
        return default_route(ip)
    def run(self):
        q=self.ask
        active=self.enabled
        c=self.c
        for p in ORDER:
            if self.yes("INSTALL_"+PREFIX[p],"Install "+LABEL[p]+"?"): active.append(p)
        if not active: return
        a,b,d,l,i=[p in active for p in ORDER]
        rad=d or l or i
        api=b or l or i
        tls=d or i
        c['ENABLED']=','.join(active)
        profile=q('PROFILE','New node profile/name',socket.gethostname().split('.')[0][:48],identifier)
        g=q('REFERENCE','Use which server as defaults? (ger1 or ger2)','ger1',options('ger1','ger2'))
        first=g=='ger1'
        c['PROFILE']=profile
        c['REFERENCE']=g
        host=q("NODE_HOSTNAME","Node label (does not rename the OS)",socket.gethostname().split('.')[0][:48],
               pattern(r'[A-Za-z0-9][A-Za-z0-9.-]{0,47}',"Use a short hostname."))
        ident=q("SERVER_ID","OpenGate server identity for session hooks",host,identifier)
        wan=q("WAN","Internet egress interface",self.default.get("dev"),pattern(r'[A-Za-z0-9][A-Za-z0-9_.-]{0,14}',"Invalid interface."))
        public=q("PUBLIC_IP","Node public IPv4 (not a management address)",next((x for x in self.addrs if ipaddress.ip_address(x).is_global),None),ipv4)
        if d: q("OC_BIND","Cisco local listen IPv4",public,ipv4)
        try:
            guess=socket.gethostbyname('opengate') if not self.reader else None
            if guess and not ipaddress.ip_address(guess).is_private: guess=None
        except OSError: guess=None
        gate=q("GATE","OpenGate management IPv4",guess,ipv4)
        if rad:
            q("RADIUS_IP","Primary RADIUS/OpenGate address",gate,ipv4)
            if sum((d,l,i))>1:
                if not self.yes("SHARED","Use one RADIUS secret for selected protocols?"):
                    print("Set individual client secrets; verify by observed source IP on OpenGate.")
                    for key,label in (("OC","Cisco"),("L2TP","L2TP"),("IKE","IKEv2")):
                        if c["INSTALL_"+key]=="y":
                            self.secret(key+"_SECRET",label+" RADIUS secret")
            if c.get('SHARED','y')=='y':
                self.secret("RADIUS_SECRET","RADIUS shared secret for this node")
            q("RADIUS_TIMEOUT" ,"RADIUS response timeout in seconds",5,bounded(1,30))
            q("RADIUS_RETRIES","RADIUS retries (radcli and PPP)",3,bounded(1,8))
            for key,lab,au,ac,nas in [
                ("OC","Cisco",1817,1818,f"ovl-{ident}-ocserv"),
                ("L2TP","L2TP",1814,1815,f"{ident}-l2tp"),
                ("IKE","IKEv2",1816,1813,f"ovl-{ident}-ikev2")]:
                if c["INSTALL_"+key]!="y": continue
                addr=q(key+"_HOST",lab+" RADIUS IPv4",c["RADIUS_IP"],ipv4)
                src=self.route(addr).get("prefsrc")
                if not self.reader and not src:print(lab+": no preferred local source detected. Verify the management route.")
                q(key+"_SOURCE",lab+" local RADIUS source (must match route)",src,ipv4)
                q(key+"_AUTH",lab+" RADIUS authentication UDP",au,port)
                q(key+"_ACCT",lab+" RADIUS accounting UDP",ac,port)
                q(key+"_NAS_ID",lab+" NAS-Identifier",nas,identifier)
                if self.reader or not self.plan:
                    check(src and c[key+"_SOURCE"]==src,lab+": route/NAS source mismatch; fix routing first.")
                if l and key=="L2TP":
                    self.reserve('udp',1814,'loopback auth')
                    self.reserve('udp',1815,'loopback accounting')
            if d:
                q("CONTROL_IP","OpenGate source allowed to disconnect Cisco users",gate,ipv4)
                self.listen("CONTROL_PORT","Cisco private control TCP",1819,"tcp")
                self.secret("OC_CONTROL_KEY","Cisco control HMAC key",32,128,"._~+-/=")
        if a:
            q("OVPN_API_HOST","OpenGate auth and status IPv4",gate,ipv4)
            q("AUTH_PORT","OpenVPN Auth API TCP",7081,port)
            q("STATUS_PORT","OpenVPN Status API TCP",7080,port)
            q("OVPN_SCHEME","Use HTTPS or HTTP on a protected management link","http",options("https","http"))
            for k,portkey,path in (("AUTH_API","AUTH_PORT","authapi"),("STATUS_API","STATUS_PORT","getstatusapi")):
                c[k]=f"{c['OVPN_SCHEME']}://{c['OVPN_API_HOST']}:{c[portkey]}/{path}"
        if api:
            h=q('PEER_HOST','OpenGate HTTPS API IPv4 (must match TLS SAN)',gate,ipv4)
            w=q('PEER_PORT','Peer and quota API TCP',7443,port)
            c["WG_API"]=f"https://{h}:{w}/"
            q("WG_CA_FILE","Trusted OpenGate CA path or system","/etc/ovl/wg-api-ca.crt",ca_path)
            self.secret("WG_API_TOKEN","Node API bearer token",32,256,"._~+/=-")
        if tls:
            q("DOMAIN","Public DNS name for the VPN certificate",None,domain)
            if self.yes("ISSUE_CERT","Request a new RSA certificate via HTTP-01?"):
                q("LE_EMAIL","ACME contact email",None,pattern(r'[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,63}',"Enter an email address."))
            else: print("Expected: /etc/letsencrypt/live/"+c['DOMAIN']+"/{fullchain,privkey}.pem (RSA).")
        if l:
            self.secret("L2TP_PSK","Unique L2TP IPsec pre-shared key",20,128)
        slot=q("SLOT","New pool slot; reserve globally before use",3,bounded(3,254))
        print('Reference only: occupied pools must never be reused.')
        print("Suggested new pools avoid copying those occupied addresses.")
        for n,p in enumerate(ORDER,1):
            if p not in active: continue
            k=PREFIX[p]
            print("Reference network (in use, do not copy):",str(10 if first else 20)+"."+str(n)+".0.0/24")
            net=q(k+"_NET",LABEL[p]+" IPv4 pool",f"10.{n}.{slot}.0/24",cidr)
            self.pools[p]=ipaddress.ip_network(net)
            if p!='wireguard':
                pair={'openvpn':('8.8.8.8,1.1.1.1','1.0.0.1,1.1.1.1'),
                      'cisco':('8.8.8.8,1.1.1.1','1.0.0.1,1.1.1.1'),
                      'l2tp':('8.8.8.8,1.1.1.1','1.1.1.1,9.9.9.9'),
                      'ikev2':('1.1.1.1,8.8.8.8',)*2}[p]
                q(k+"_DNS",LABEL[p]+" DNS pair",pair[0 if first else 1],dns)
            if p=="openvpn":
                proto=q("OVPN_PROTO","OpenVPN transport","tcp6",options("tcp6","tcp4","udp4"))
                self.listen("OVPN_PORT","OpenVPN port",443,proto[:3])
                q("OVPN_MTU","OpenVPN tunnel MTU",1450 if first else 1500,bounded(1280,1500))
                q("OVPN_MSS","OpenVPN mssfix (UDP; 0 = omit)",1360 if first else 0,bounded(0,1460))
                q("OVPN_CLIENTS","OpenVPN simultaneous clients",250,bounded(1,250))
                q("OVPN_UPLINK","OpenVPN egress: wan or existing vpn policy table",
                  "vpn" if not self.reader and shutil.which("ip") and run("ip","-4","route","show","table","vpn","default",soft=True) else "wan",options("wan","vpn"))
            if p=="wireguard":
                self.listen("WG_PORT","WireGuard UDP",443,"udp")
                q("WG_MTU","WireGuard MTU",1420 if first else 1380,bounded(1280,1500))
                q("WG_KEEPALIVE","Peer keepalive seconds (0 = off)",25,bounded(0,65535))
                q("WG_SYNC","Peer sync and accounting seconds",30,bounded(10,300))
            if p=="cisco":
                self.listen("OC_TCP_PORT","Cisco TCP",80,"tcp")
                self.listen("OC_UDP_PORT","Cisco DTLS UDP (0 = off)",0,"udp",True)
                q("OC_MTU","Cisco MTU (0 = server negotiation)",0,bounded(0,1500))
                q("OC_CLIENTS","Cisco max clients",256,bounded(1,10000))
                q("OC_SAME","Cisco max connections per user",16,bounded(1,256))
                q("OC_REPORT","Cisco stats interval seconds",30,bounded(10,300))
            if p=="l2tp":
                self.listen("L2TP_PORT","L2TP protected UDP",1701,"udp")
                q("L2TP_START","L2TP first lease host number",10,bounded(2,253))
                q("L2TP_END","L2TP final lease host number",254 if first else 200,bounded(3,254))
                q("L2TP_MTU","PPP MTU and MRU",1450,bounded(576,1500))
                q("L2TP_COMPAT","Legacy IKEv1 client compatibility (includes weak suites)?","n",options("y","n"))
            if p=="ikev2":
                q("IKE_INTERVAL","IKEv2 interim accounting seconds",30,bounded(10,300))
                q("IKE_DPD","IKEv2 DPD seconds",30,bounded(10,600))
                q("IKE_MOBIKE","Enable IKEv2 MOBIKE?","y",options("y","n"))
        if l or i:
            self.listen("IKE_PORT","Shared IPsec IKE UDP",500,"udp")
            self.listen("NATT_PORT","Shared IPsec NAT-T UDP",4500,"udp")
        q('NAT','Install scoped IPv4 forwarding and NAT rules?','y',options('y','n'))
        self.validate()

    def validate(self):
        c=self.c
        for a,b in itertools.combinations(self.pools,2):
            check(not self.pools[a].overlaps(self.pools[b]),f"Overlapping pools: {a} and {b}.")
        hosts=[v for k,v in c.items() if k.endswith(('_HOST','_SOURCE')) or k in ('GATE','PUBLIC_IP','RADIUS_IP','CONTROL_IP','OC_BIND')]
        for p,n in self.pools.items():
            check(not any(ipaddress.ip_address(h) in n for h in hosts+self.addrs),p+": overlaps a node or control address.")
        if 'L2TP_START' in c: check(int(c['L2TP_START'])<=int(c['L2TP_END']),"Reversed L2TP range.")
        if 'OVPN_MSS' in c: check(int(c['OVPN_MSS'])==0 or 536<=int(c['OVPN_MSS'])<int(c['OVPN_MTU']),"Invalid MSS/MTU pair.")
        if c.get('OVPN_PROTO')=='udp6':
            check(False,"Use UDP4 for the generated IPv4 client.")
        if 'OC_MTU' in c: check(c['OC_MTU']=='0' or int(c['OC_MTU'])>=576,"Invalid Cisco MTU.")
        if 'OC_SAME' in c: check(int(c['OC_SAME'])<=int(c['OC_CLIENTS']),"Cisco per-user count exceeds total.")
        if 'CONTROL_IP' in c: check(c["OC_SOURCE"]!=c["CONTROL_IP"],"Cisco source and listener must differ.")

        if 'OC_SOURCE' in c:
            check(c['OC_SOURCE']!=c['OC_BIND'],'Use separate Cisco control and client listener IPs.')
        if c.get('ISSUE_CERT')=='y':
            check(('tcp',80) not in self.listeners or self.listeners['tcp',80]=='OC_TCP_PORT',"ACME needs TCP 80; use a pre-provisioned certificate.")
        for k in ('OC','L2TP','IKE'):
            if k+'_AUTH' in c: check(c[k+'_AUTH']!=c[k+'_ACCT'],k+": choose distinct RADIUS ports.")
        for k in ('OC','L2TP','IKE'):
            for j in ('OC','L2TP','IKE'):
                if k+'_HOST' in c and c.get(k+'_HOST')==c.get(j+'_HOST') and c[k+"_SOURCE"]==c[j+"_SOURCE"]:
                    check(self.secrets.get(k+'_SECRET',self.secrets.get("RADIUS_SECRET"))==self.secrets.get(j+'_SECRET',self.secrets.get("RADIUS_SECRET")),
                          "One RADIUS host and source require the same secret.")
        if 'L2TP_PORT' in c:
            check(c['L2TP_PORT']=='1701',"Use standard L2TP port 1701 with native clients.")
        if 'IKE_PORT' in c:
            check({c['IKE_PORT'],c['NATT_PORT']}=={'500','4500'} and c['IKE_PORT']=='500',
                  "This build supports standard IPsec listeners only (500/4500).")
        if 'OVPN_API_HOST' in c and c["OVPN_SCHEME"]=="http":
            check(ipaddress.ip_address(c["OVPN_API_HOST"]).is_private,"Plain HTTP needs a private, protected OpenGate route.")

    def summary(self):
        print("\nOVL",VERSION,"| Selected:",", ".join(self.enabled) or "none")
        for k,v in self.c.items():
            if not k.startswith('INSTALL_'): print(f"  {k} = {v}")
        print("Secrets: hidden. Review all source addresses, NAS IDs, routes and pool allocations.")
        if self.enabled:
            print("Packages:",' '.join(packages(self.enabled)))
            print("Listeners:",' '.join(f"{p}/{n}" for p,n in self.listeners))
            if "wireguard" in self.enabled: print("Register this node's new WG public key, pool, endpoint and port.")
            if "WG_API" in self.c: print("OpenGate must authorize this node's observed egress for API sync/enforcement.")
            if "RADIUS_IP" in self.c: print("Match NAS source IPs and secrets in OpenGate AND FreeRADIUS.")
            if "openvpn" in self.enabled: print("Allow both OpenVPN APIs and register the exact server label.")
            print("No panel records, SSH settings, GRE tunnels or external firewall rules are provisioned.")

identifier=pattern(r'[A-Za-z0-9][A-Za-z0-9_.-]{0,63}',"Use 1-64 letters, digits, dot, underscore or hyphen.")

def packages(active):
    pkgs={'ca-certificates','iproute2','iptables','openssl','python3','kmod'}
    for k in active:
        pkgs.update({
            'openvpn':'openvpn easy-rsa',
            'wireguard':'wireguard-tools',
            'cisco':'ocserv libradcli4',
            'l2tp':'xl2tpd ppp',
            'ikev2':'strongswan-pki'
        }[k].split())
    if {'l2tp','ikev2'}.intersection(active):
        pkgs.update("strongswan strongswan-starter libcharon-extra-plugins libstrongswan-standard-plugins libcharon-extauth-plugins".split())
    return sorted(pkgs)


# Hooks run after OpenVPN drops privileges. Only non-secret API metadata belongs here.
OVPN_HOOK=r'''#!/usr/bin/python3 -I
import os,json,re,sys,time,tempfile,urllib.request
from pathlib import Path
os.umask(0o077)
base=Path('/etc/openvpn')
settings=json.loads((base/'ovl-hooks.json').read_text())
queue=Path('/var/lib/ovl-openvpn/retry')
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args): return None
def post(url,data):
    r=urllib.request.Request(url,json.dumps(data).encode(),{'Content-Type':'application/json'})
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),NoRedirect())
    with opener.open(r,timeout=8) as response:
        body=response.read(4096).strip().lower()
        return response.status==200 and (body==b'success' or body.startswith(b'success . is welcome: '))
def main():
    event=sys.argv[1]
    if event=='retry':
        for path in sorted(queue.glob('*.json'))[:100]:
            try:
                payload=json.loads(path.read_text())
                if payload['rule']=='down_client' and post(settings['STATUS_API'],payload):
                    path.unlink()
            except Exception: return 1
        return 0
    e=os.environ
    if event=='auth':
        if len(sys.argv)<3: return 1
        pair=Path(sys.argv[2]).read_bytes().decode('utf-8').splitlines()
        if len(pair)!=2 or not all(pair): return 1
        return 0 if post(settings['AUTH_API'],dict(username=pair[0],password=pair[1],rule='ovs_auth_user_pass')) else 1
    if event not in ('up','down'): return 1
    name=e.get('common_name') or e.get('username')
    if not name or not e.get('ifconfig_pool_remote_ip'): return 1
    payload=dict(profile_name=name,server=settings['SERVER_ID'],ip=e['ifconfig_pool_remote_ip'],
                 rule='up_client_radius' if event=='up' else 'down_client')
    if event=='down': payload.update(br=int(e.get('bytes_received',0)),bs=int(e.get('bytes_sent',0)))
    try:
        if post(settings['STATUS_API'],payload):return 0
    except Exception:pass
    if event=='up':return 1
    with tempfile.NamedTemporaryFile(dir=queue,delete=False,mode='w') as f:
        json.dump(payload,f)
    os.replace(f.name,f.name+'.json')
    return 0
if __name__=='__main__':
    try: sys.exit(main())
    except Exception: sys.exit(1)
'''

WG_SYNC=r'''#!/usr/bin/python3 -I
import base64,ipaddress,json,os,ssl,subprocess,tempfile,urllib.request,sys
from pathlib import Path
os.umask(0o077)
C=json.loads(Path('/etc/ovl/peers.json').read_text())
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args): return None
def post(obj):
    ctx=ssl.create_default_context(cafile=C['WG_CA_FILE'] or None)
    token=Path('/etc/ovl/wg-api.token').read_text().strip()
    req=urllib.request.Request(C['WG_API'],data=json.dumps(obj).encode(),
        headers={'Authorization':'Bearer '+token,'Content-Type':'application/json'})
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),NoRedirect(),urllib.request.HTTPSHandler(context=ctx))
    with opener.open(req,timeout=12) as res: result=json.loads(res.read(2**21))
    if result.get("ok") is not True: raise ValueError("OpenGate denied request")
    return result
def validate(rows,network):
    if not isinstance(rows,list): raise ValueError("Invalid peer list")
    seen=set()
    lines=[]
    for row in rows:
        key=row['public_key']
        ip=ipaddress.IPv4Address(row['tunnel_ip'])
        if (len(key)!=44 or len(base64.b64decode(key,validate=True))!=32 or key in seen or ip in seen
            or not network[1]<ip<network.broadcast_address):
            raise ValueError("Invalid peer record")
        seen.update((key,ip))
        lines+=['[Peer]','PublicKey = '+key,'AllowedIPs = '+str(ip)+'/32',
                'PersistentKeepalive = '+C['WG_KEEPALIVE'],'']
    return lines
def main():
    data=subprocess.check_output(['wg','show','wg0','dump'],text=True).splitlines()
    peers=[]
    for line in data[1:]:
        f=line.split('\t')
        peers.append(dict(public_key=f[0],latest_handshake=int(f[4]),rx_bytes=int(f[5]),tx_bytes=int(f[6])))
    if peers: post({'action':'accounting','peers':peers})
    rows=post({'action':'sync'})['peers']
    addr=json.loads(subprocess.check_output(['ip','-j','-4','addr','show','dev','wg0']))[0]['addr_info'][0]
    net=ipaddress.ip_network(addr['local']+'/'+str(addr['prefixlen']),strict=False)
    lines=validate(rows,net)
    # Peers only. Never revert a port migration or change the interface key.
    with tempfile.NamedTemporaryFile(dir='/etc/wireguard',mode='w',delete=False) as f:
        f.write('[Interface]\n'+'\n'.join(lines)+'\n')
    try:
        subprocess.run(['wg','syncconf','wg0',f.name],check=True,timeout=12)
        os.replace(f.name,'/etc/wireguard/peers.conf')
    finally:
        Path(f.name).unlink(missing_ok=True)
    print("Synchronized peer count:",len(rows))
if __name__=='__main__':
    try: main()
    except Exception as e: print("WG sync failed:",type(e).__name__,file=sys.stderr);sys.exit(1)
'''

def service(desc,cmd,after="",oneshot=False,extra="",user="root"):
    return f"""[Unit]
Description=OVL {desc}
After=network-online.target {after}
Wants=network-online.target
[Service]
Type={'oneshot' if oneshot else 'simple'}
User={user}
ExecStart={cmd}
NoNewPrivileges=true
PrivateTmp=true
{extra}
[Install]
WantedBy=multi-user.target
"""

def timer(desc,delay):
    return f"""[Unit]
Description=OVL {desc}
[Timer]
OnBootSec=60s
OnUnitActiveSec={delay}s
AccuracySec=3s
[Install]
WantedBy=timers.target
"""

def firewall(w):
    # No flush, generic INPUT accept, default-route changes or SSH edits.
    c=w.c
    lines=['#!/bin/sh','set -eu','ipt() { /usr/sbin/iptables -w 5 "$@"; }',
           'rule() { table=$1; chain=$2; shift 2; ipt -t "$table" -C "$chain" "$@" 2>/dev/null || ipt -t "$table" -A "$chain" "$@"; }',
           'first() { chain=$1; shift; ipt -C "$chain" "$@" 2>/dev/null || ipt -I "$chain" 1 "$@"; }']
    if 'L2TP_PORT' in c:
        p=c['L2TP_PORT']
        lines+= [f'first INPUT -p udp --dport {p} -m policy --dir in --pol none -j DROP',
                 f'first INPUT -p udp --dport {p} -m policy --dir in --pol ipsec --mode transport -j ACCEPT']
    if 'OC_SOURCE' in c:
        lines += [f"first INPUT -d {c['OC_SOURCE']} -p tcp --dport {c['CONTROL_PORT']} ! -s {c['CONTROL_IP']} -j DROP"]
    for p,n in w.pools.items():
        wan=c['WAN']
        if p=='openvpn' and c["OVPN_UPLINK"]=='vpn':
            lines += [f'ip -4 rule show | grep -Fq "from {n} lookup vpn" || ip -4 rule add from {n} table vpn']
            continue
        if c['NAT']=='n': continue
        tag={'wireguard':'WG','openvpn':'OPENVPN','cisco':'OCSERV','l2tp':'L2TP','ikev2':'IKEV2'}[p]
        lines += [f'rule nat POSTROUTING -s {n} -o {wan} -m policy --dir out --pol none -m comment --comment OVL-{tag}-internet -j MASQUERADE',
                  f'rule filter FORWARD -s {n} -o {wan} -m comment --comment OVL-{tag}-forward -j ACCEPT',
                  f'rule filter FORWARD -d {n} -i {wan} -m conntrack --ctstate RELATED,ESTABLISHED -m comment --comment OVL-{tag}-return -j ACCEPT']
    lines[3:5]=[
        'rule() { table=$1; chain=$2; shift 2; op=-A; if [ "$table" = first ]; then table=filter; op=-I; fi; if ipt -t "$table" -C "$chain" "$@" 2>/dev/null; then if [ "$undo" = y ]; then ipt -t "$table" -D "$chain" "$@"; fi; elif [ "$undo" = n ]; then ipt -t "$table" "$op" "$chain" "$@"; fi; }',
        'first() { rule first "$@"; }','undo=n; if [ "$'+'{1:-add}" = remove ]; then undo=y; fi']
    for j,line in enumerate(lines):
        if line.startswith("ip -4 rule show"):
            lines[j]='if [ "$undo" = n ]; then '+line+'; else '+line.replace(' || ',' && ').replace('rule add','rule del')+' || :; fi'
        if line.startswith('first '): lines[j]=line.replace(' -j ',' -m comment --comment ovl-installer -j ')
        if line.startswith('rule filter FORWARD -s '):
            proto=next(x for x,n in w.pools.items() if ' -s '+str(n)+' ' in line)
            match={'openvpn':'-i tun+','wireguard':'-i wg0','cisco':'-i vpns+','l2tp':'-i ppp+','ikev2':'-m policy --dir in --pol ipsec'}[proto]
            lines[j]=line.replace(' -s ',' '+match+' -s ')
    return "\n".join(lines)+"\n"

def render(w,private='PLAN-ONLY'):
    c=w.c.copy()
    s=w.secrets
    files={}
    services=[]
    q=lambda key:c.get('INSTALL_'+key)=='y'
    a,b,d,l,i=[q(PREFIX[p]) for p in ORDER]
    ctl='/etc/systemd/system/'
    def put(path,body,mode=0o600):
        check(path.startswith("/") and path not in files,"Duplicate or invalid target: "+path)
        files[path]=(body,mode)
    def asset(path,mode=0o600,raw=False,**kw):
        src=ASSETS[path]
        body=src if raw else Template(src).substitute({**c,**kw})
        put(path.replace('$name',kw.get("name","")),body,mode)
    def periodic(name,command,after="",delay=30,user="root"):
        put(ctl+name+'.service',service(name,command,after,True,user=user),0o644)
        put(ctl+name+'.timer',timer(name,delay),0o644)
        services.append(name+'.timer')
    def include(paths,raw=False,mode=0o600):
        for p in paths.split(): asset(p,mode,raw)
    c.update(CONTRACT_VERSION='ovl-vpn-node-v2',SCRIPT_VERSION=VERSION)
    for k in ['OC','IKE','L2TP']:
        if q(k): c[k+"_SECRET"]=s.get(k+"_SECRET",s.get("RADIUS_SECRET","PLAN-ONLY"))
    for name in w.enabled:
        k=PREFIX[name]
        c[k+"_BASE"]=str(w.pools[name].network_address)
        if k+"_DNS" in c:
            c[k+"_DNS1"],c[k+"_DNS2"]=c[k+"_DNS"].split(',')
    public={k:v for k,v in w.c.items() if not k.startswith('INSTALL_')}
    public.update(SCRIPT_VERSION=VERSION,CONTRACT_VERSION=c['CONTRACT_VERSION'])
    if "WG_CA_FILE" in c and c["WG_CA_FILE"]=="system": public["WG_CA_FILE"]=""
    if 'WG_API' in c:
        put('/etc/ovl/wg-api.token',s.get('WG_API_TOKEN','PLAN-ONLY'))
        put('/etc/ovl/peers.json',json.dumps({k:public[k] for k in ('WG_CA_FILE','WG_API','WG_KEEPALIVE') if k in public})+'\n')
    if 'RADIUS_IP' in c and c.get('SHARED','y')=='y': put('/etc/ovl/radius.secret',s.get('RADIUS_SECRET','PLAN-ONLY'))
    if d:
        public.update(RADIUS_AUTH_PORT=c['OC_AUTH'],RADIUS_ACCT_PORT=c['OC_ACCT'],RADIUS_SOURCE=c['OC_SOURCE'])
    for k in ('IKE','L2TP'):
        if q(k): public.update({k+'_RADIUS_'+f+'_PORT':c[k+'_'+f] for f in ('AUTH','ACCT')})
    for path,pre in [(str(STATE),''),('/etc/ovl/runtime.env','OVL_')]:
        put(path,''.join(pre+k+'='+shlex.quote(str(v))+'\n' for k,v in sorted(public.items())))
    put('/etc/ovl/install-manifest.txt','\n'.join(f'{k}={v}' for k,v in sorted(public.items()))+'\n')
    if a:
        put('/etc/openvpn/ovl-hooks.json',json.dumps({k:c[k] for k in ('AUTH_API','STATUS_API','SERVER_ID')})+'\n',0o644)
        put('/usr/local/sbin/ovl-openvpn-hook',OVPN_HOOK,0o755)
        for k,event in (('auth','auth'),('up','up'),('down','down')):
            put('/etc/openvpn/'+k+'.sh','#!/bin/sh\nexec /usr/local/sbin/ovl-openvpn-hook '+event+' "$@"\n' ,0o755)
        proto={'tcp6':'tcp6-server','tcp4':'tcp4-server','udp4':'udp4','udp6':'udp6'}[c['OVPN_PROTO']]
        mtu=c['OVPN_MTU']
        mss='mssfix '+c['OVPN_MSS'] if c['OVPN_MSS']!='0' and proto.startswith('udp') else '' 
        put('/etc/openvpn/server.conf',f"""port {c['OVPN_PORT']}
proto {proto}
dev tun0
topology subnet
server {c['OVPN_BASE']} 255.255.255.0
keepalive 10 120
persist-key
persist-tun
user nobody
group nogroup
max-clients {c['OVPN_CLIENTS']}
push "dhcp-option DNS {c['OVPN_DNS1']}"
push "dhcp-option DNS {c['OVPN_DNS2']}"
push "redirect-gateway def1 bypass-dhcp"
push "block-ipv6"
tun-mtu {mtu}
{mss}
ca /etc/openvpn/ca.crt
cert /etc/openvpn/server.crt
key /etc/openvpn/server.key
dh none
tls-crypt /etc/openvpn/tls-crypt.key
tls-version-min 1.2
auth SHA256
data-ciphers AES-128-GCM
verify-client-cert none
username-as-common-name
duplicate-cn
client-config-dir /etc/openvpn/ccd
script-security 2
auth-user-pass-verify /etc/openvpn/auth.sh via-file
client-connect /etc/openvpn/up.sh
client-disconnect /etc/openvpn/down.sh
status /var/log/openvpn/status.log 10
status-version 3
verb 3
""",0o644)
        periodic('ovl-openvpn-retry','/usr/local/sbin/ovl-openvpn-hook retry','openvpn@server.service',60,'nobody')
        services.append("openvpn@server.service")
    if b:
        put('/etc/wireguard/wg0.conf',f"""[Interface]
Address = {w.pools['wireguard'][1]}/24
ListenPort = {c['WG_PORT']}
PrivateKey = {private}
MTU = {c['WG_MTU']}
SaveConfig = false
""")
        put('/usr/local/sbin/ovl-wg-sync.py',WG_SYNC,0o750)
        asset('/etc/systemd/system/ovl-wg-sync.service',0o644,True)
        asset('/etc/systemd/system/ovl-wg-sync.timer',0o644)
        services += ['wg-quick@wg0.service','ovl-wg-sync.timer']
    if d:
        c['MTU_LINE']='mtu = '+c['OC_MTU'] if c['OC_MTU']!='0' else ''
        include('/etc/radcli/ocserv.conf /etc/radcli/servers /etc/ocserv/ocserv.conf')
        put('/etc/ovl/ocserv-control.key',s.get('OC_CONTROL_KEY','PLAN-ONLY'))
        asset('/usr/local/sbin/ovl-ocserv-control.py',0o750)
        asset(ctl+'ovl-ocserv-control.service',0o644,True)
        services+=['ocserv.service','ovl-ocserv-control.service']
    if l or i:
        head,l2,ike=re.split('(?m)(?=^conn )',ASSETS['/etc/ipsec.conf'])
        charon="charon {\n    port = "+c['IKE_PORT']+"\n    port_nat_t = "+c['NATT_PORT']+"\n}\n"
        put('/etc/strongswan.d/ovl-listeners.conf',charon,0o644)
        creds=[]
        if l:
            if c["L2TP_COMPAT"]=="n":
                l2=re.sub(r'(?m)^    ike=.*$',"    ike=aes256-sha1-modp2048,aes128-sha1-modp2048!",l2)
            creds.append(': PSK "'+s.get('L2TP_PSK','PLAN-ONLY')+'"')
        if i:
            c['MOBIKE']='yes' if c['IKE_MOBIKE']=='y' else 'no'
            creds.append(': RSA /etc/ipsec.d/private/ovl-node.pem')
            asset('/etc/strongswan.d/charon/eap-radius.conf')
            put('/etc/strongswan.d/charon/eap-identity.conf','eap-identity {\n    load = yes\n}\n',0o644)
        put('/etc/ipsec.conf',Template(head+(l2 if l else '')+(ike if i else '')).substitute(c),0o644)
        put('/etc/ipsec.secrets','\n'.join(creds)+'\n')
        services.append('strongswan-starter.service')
    if d or i:
        reloads=[]
        if i:
            reloads+=['install -m 0644 "$RENEWED_LINEAGE/cert.pem" /etc/ipsec.d/certs/ovl-node.pem',
                      'install -m 0644 "$RENEWED_LINEAGE/chain.pem" /etc/ipsec.d/cacerts/ovl-chain.pem',
                      'install -m 0600 "$RENEWED_LINEAGE/privkey.pem" /etc/ipsec.d/private/ovl-node.pem',
                      'systemctl restart strongswan-starter.service']
        if d: reloads+=['if systemctl is-active --quiet ocserv.service; then systemctl reload-or-restart ocserv.service; fi']
        put('/etc/letsencrypt/renewal-hooks/deploy/ovl-vpn','#!/bin/sh\nset -eu\n[ "$RENEWED_LINEAGE" = "/etc/letsencrypt/live/'+c['DOMAIN']+'" ] || exit 0\n'+'\n'.join(reloads)+'\n',0o750)
        if d and c['OC_TCP_PORT']=='80' and c['ISSUE_CERT']=='y':
            put('/etc/letsencrypt/renewal-hooks/pre/ovl-http','#!/bin/sh\nset -eu\nif systemctl is-active --quiet ocserv; then\n touch /run/ovl-acme-resume\n systemctl stop ocserv\nfi\n',0o750)
            put('/etc/letsencrypt/renewal-hooks/post/ovl-http','#!/bin/sh\nset -eu\nif [ -f /run/ovl-acme-resume ]; then\n systemctl start ocserv\n rm -f /run/ovl-acme-resume\nfi\n',0o750)
        if c['ISSUE_CERT']=='y': services.append("certbot.timer")
    if l:
        n=w.pools['l2tp']
        c['L2TP_RANGE']=str(n[int(c["L2TP_START"])])+'-'+str(n[int(c["L2TP_END"])])
        c['L2TP_LOCAL']=str(n[1])
        include('/etc/xl2tpd/xl2tpd.conf /etc/ppp/options.xl2tpd /etc/radiusclient/radiusclient.conf /etc/radiusclient/servers')
        put('/etc/radiusclient/port-id-map','',0o644)
        asset('/etc/radiusclient/dictionary.ovl',0o644,True)
        put('/etc/ovl/l2tp-radius-proxy.env',Template('UPSTREAM_IP=$L2TP_HOST\nUPSTREAM_SOURCE=$L2TP_SOURCE\nAUTH_PORT=$L2TP_AUTH\nACCT_PORT=$L2TP_ACCT\n').substitute(c))
        asset('/usr/local/lib/ovl/l2tp-radius-ma-proxy.py',0o750,True)
        asset(ctl+'ovl-l2tp-radius-ma-proxy.service',0o644,True)
        include('/etc/ppp/ip-up.d/ovl-l2tp-session /etc/ppp/ip-down.d/ovl-l2tp-session',True,0o750)
        put(ctl+'xl2tpd.service.d/ovl-policy.conf',"""[Unit]
Requires=ovl-vpn-internet-nat.service ovl-l2tp-radius-ma-proxy.service strongswan-starter.service
After=ovl-vpn-internet-nat.service ovl-l2tp-radius-ma-proxy.service strongswan-starter.service
""",0o644)
        services+=['ovl-l2tp-radius-ma-proxy.service','xl2tpd.service']
    for name in ('l2tp','ikev2'):
        if name not in w.enabled: continue
        asset('/usr/local/sbin/ovl-'+name+'-enforce.py',0o750,True)
        for suffix in ('timer','service'):
            asset(ctl+'ovl-$name-enforce.'+suffix,0o644,name=name)
        services.append('ovl-'+name+'-enforce.timer')
    if c['NAT']=='y':
        put('/etc/sysctl.d/90-ovl-vpn.conf','net.ipv4.ip_forward=1\n',0o644)
    put('/usr/local/sbin/ovl-vpn-internet-nat.sh',firewall(w),0o750)
    unit=ASSETS[ctl+'ovl-vpn-internet-nat.service'].replace('RemainAfterExit=yes','ExecStop=/usr/local/sbin/ovl-vpn-internet-nat.sh remove\nRemainAfterExit=yes')
    put(ctl+'ovl-vpn-internet-nat.service',unit,0o644)
    services.insert(0,'ovl-vpn-internet-nat.service')
    asset('/usr/local/sbin/ovl-dashboard-probe',0o750,True)
    if len(w.enabled)==5:
        for name,value in worker().items():
            put('/etc/ovl/rollout/'+name,value)
    put('/etc/ovl/installed-units.json',json.dumps(services)+'\n')
    return files,services


def worker():
    blob=base64.b64decode(ASSETS['rollout'])
    check(hashlib.sha256(blob).hexdigest()=='6ef26de153db6fce2834786e8fed2b341cb2688cecbda7ac352b83187a78b402','Invalid rollout bundle.')
    result={}
    with tarfile.open(fileobj=io.BytesIO(blob),mode="r:gz") as t:
        for m in t:
            check(m.isfile() and re.fullmatch('[a-z]+[.]py',m.name) and 0<m.size<65536,
                  "Unexpected rollout member.")
            source=t.extractfile(m).read().decode('ascii')
            compile(source,m.name,'exec')
            result[m.name]=source
    check(len(result)>=7 and 'agent.py' in result,"Incomplete rollout worker.")
    return result

def safe_plan(w,files):
    for path,(src,mode) in files.items():
        check(src.isascii(),"Non-ASCII output: "+path)
        if path.endswith('.service'):
            for cmd in re.findall(r'(?m)^ExecStart=(.+)$',src):
                for arg in cmd.split():
                    if arg.startswith('/usr/local/'):check(arg in files,"Service references missing helper: "+arg)
        if path.endswith('.py') or src.startswith(('#!/usr/bin/python','#!/usr/bin/env python')):
            compile(src,path,'exec')
        elif src.startswith('#!/bin/sh'):
            run('/bin/sh','-n',data=src)
        check(not re.search(r'\$\{?[A-Z][A-Z_0-9]+',src) or path.endswith(('.py','.sh'))
              or src.startswith('#!') or 'renewal-hooks' in path, "Unresolved setting: "+path)
        if mode & 0o077:
            check(not any(secret in src for secret in w.secrets.values()),"Secret in a readable artifact: "+path)
    if 'openvpn' in w.enabled:
        conf=files['/etc/openvpn/server.conf'][0]
        check(conf.count('auth-user-pass-verify ')==1 and 'script-security 2' in conf,'Invalid OpenVPN hook mode.')
    for k in ('ikev2','l2tp'):
        if k in w.enabled:
            check('conn ovl-'+k+'-' in files['/etc/ipsec.conf'][0],"Missing selected IPsec connection.")
    if 'l2tp' in w.enabled:
        check('17/'+w.c['L2TP_PORT'] in files['/etc/ipsec.conf'][0],"L2TP selector mismatch.")
    if 'cisco' in w.enabled:
        check('authserver '+w.c['OC_HOST']+':'+w.c['OC_AUTH'] in files['/etc/radcli/ocserv.conf'][0],"Cisco auth mismatch.")
    # Verify the generated RADIUS consumers using in-memory comparisons only.
    for k,p in [('OC','/etc/radcli/servers'),('IKE','/etc/strongswan.d/charon/eap-radius.conf'),('L2TP','/etc/radiusclient/servers')]:
        if p in files:
            expected=w.secrets.get(k+'_SECRET',w.secrets.get("RADIUS_SECRET","PLAN-ONLY"))
            check(expected in files[p][0].split(),k+" RADIUS secret mismatch.")

def require_os():
    check(os.geteuid()==0,"Use sudo bash on a fresh node.")
    info={}
    for line in P('/etc/os-release').read_text().splitlines():
        if '=' in line:
            k,v=line.split('=',1);info[k]=v.strip('"')
    check(info.get('ID')=='ubuntu' and info.get('VERSION_ID') in ('22.04','24.04'),"Only Ubuntu 22.04/24.04 is supported.")
    check(P('/run/systemd/system').is_dir(),"A booted systemd host is required.")
    for cmd in ('ip','ss','apt-get','systemctl','dpkg-query','openssl','tar','sysctl','flock'):
        check(shutil.which(cmd),"Missing: "+cmd)
    check(sys.stdin.isatty(),"Run from an interactive terminal. Never pipe into Bash.")

def refuse_managed():
    check(not STATE.exists() and not (BASE/'install-manifest.txt').exists() and
          not (BASE/'rollout').exists() and not (BASE/'unified-node-agent.json').exists(),
          "Already managed. Refusing installation or reconfiguration on an enrolled node.")
    for path in ('/etc/openvpn/server.conf','/etc/openvpn/server/server.conf','/etc/wireguard/wg0.conf',
                 '/etc/ocserv/ocserv.conf','/etc/ipsec.conf','/etc/xl2tpd/xl2tpd.conf'):
        check(not P(path).exists() and not P(path).is_symlink(),"Existing VPN state. New VM only.")

def fresh(w,files):
    c=w.c
    refuse_managed()
    for k in ('IKE','OC','L2TP'):
        if k+'_HOST' in c:
            check(default_route(c[k+'_HOST']).get('prefsrc')==c[k+'_SOURCE'],k+': RADIUS route changed during review.')
    for path in ('/var/lib/ovl-openvpn/retry','/etc/ovl/installed-units.json','/etc/wireguard/server.pub'):
        check(not P(path).exists(),'Existing deployment: '+path)
    # The installer owns a fresh VPN stack, not an upgrade of arbitrary services.
    for p in ("/etc/openvpn/server.conf","/etc/openvpn/server/server.conf","/etc/wireguard/wg0.conf",
              "/etc/ipsec.conf","/etc/ocserv/ocserv.conf","/etc/xl2tpd/xl2tpd.conf",
              "/etc/ovl/ocserv-control.key","/etc/ovl/radius.secret","/etc/ovl/wg-api.token",
              "/etc/ovl/l2tp.psk","/etc/ipsec.secrets","/etc/wireguard/server.key"):
        check(not P(p).exists() and not P(p).is_symlink(),"Existing VPN state: "+p+"; refuse in-place installation.")
    for k in ('openvpn','xl2tpd','ocserv','strongswan-starter','strongswan','wg-quick@wg0'):
        check(run("systemctl","is-active",k,soft=True)!='active',"VPN service already active: "+k)
    check(not P('/sys/class/net/tun0').exists() and not P('/sys/class/net/tun0').exists() and not P('/sys/class/net/wg0').exists() and not P('/run/charon.pid').exists(),"Existing VPN interface or IPsec daemon.")
    check(not P('/usr/sbin/policy-rc.d').exists() and not P('/usr/sbin/policy-rc.d').is_symlink(),
          "A site package policy exists. Use a clean VM; this script never overwrites that policy.")
    for p in files:
        check(not P(p).is_symlink() and (not P(p).exists() or p in ('/etc/radcli/servers',)),
              "Existing target: "+p)
    check(P('/sys/class/net',c['WAN']).exists(),"Unknown egress interface.")
    if 'OC_BIND' in c:
        check(c['OC_BIND'] in w.addrs and c['OC_SOURCE'] in w.addrs,"Cisco bind addresses must exist locally.")
        check(c['OC_SOURCE']!=c['OC_BIND'] and c['OC_SOURCE']!=c['PUBLIC_IP'] and ipaddress.IPv4Address(c['OC_SOURCE']).is_private,
              "The Cisco control listener needs a private address.")
    if 'wireguard' in w.enabled:
        check(not P('/etc/wireguard/peers.conf').exists(),'Existing WG peers.')
    if c.get('OVPN_UPLINK')=='vpn':
        check(run("ip","-4","route","show","table","vpn","default",soft=True),"No default route in the existing vpn table.")
    if c.get('OVPN_PROTO','').endswith('6'):
        check(run('sysctl','-n','net.ipv6.bindv6only')=='0' and socket.has_ipv6,"Dual-stack unavailable; choose tcp4 or udp4.")
    if c.get('ISSUE_CERT')=='y':
        check(not P('/etc/letsencrypt/live',c['DOMAIN']).exists(),"Certificate lineage exists; choose n to reuse.")
    if 'DOMAIN' in c and c['ISSUE_CERT']=='n': verify_cert(c)
    routes=json.loads(run('ip','-j','-4','route','show','table','all'))
    for dest in routes:
        if dest.get("dst","default")=="default": continue
        net=ipaddress.IPv4Network(dest["dst"],strict=False)
        for pool in w.pools.values():
            check(not net.overlaps(pool),f"{pool} conflicts with route {net}.")
    if 'OC_SOURCE' in c:
        check(c['OC_SOURCE']!=c['OC_BIND'],'Cisco control and public VPN must bind different IPs.')
    if 'wireguard' in w.enabled:
        check(not P('/etc/wireguard/server.key').exists(),"Existing WireGuard key.")
    for p,n in w.listeners:
        test_port(p,n)
    if c.get('ISSUE_CERT')=='y':
        test_port('tcp',80)
        check(c['PUBLIC_IP'] in {x[4][0] for x in socket.getaddrinfo(c["DOMAIN"],80,socket.AF_INET)},
              "The public DNS A record must point to this node before HTTP-01.")
    if 'WG_API' in c:
        ca=None if c["WG_CA_FILE"]=="system" else c['WG_CA_FILE']
        if ca:
            st=P(ca).stat()
            check(st.st_uid==0 and stat.S_ISREG(st.st_mode) and not st.st_mode & 0o022,"Use a trusted root-owned CA bundle.")
        ctx=ssl.create_default_context(cafile=ca)
        with socket.create_connection((c['PEER_HOST'],int(c['PEER_PORT'])),timeout=8) as sock:
            with ctx.wrap_socket(sock,server_hostname=c['PEER_HOST']): pass
    if 'AUTH_API' in c:
        for k in ['AUTH_PORT','STATUS_PORT']:
            with socket.create_connection((c['OVPN_API_HOST'],int(c[k])),timeout=6) as sock:
                if c['OVPN_SCHEME']=='https':
                    with ssl.create_default_context().wrap_socket(sock,server_hostname=c['OVPN_API_HOST']): pass
    if c.get("NAT")=='y' and shutil.which('ufw'):
        check(not run('ufw','status',soft=True).startswith("Status: active"),
              "Manage forwarding in the existing firewall instead. Set NAT=n or use a clean VM.")
    if 'wireguard' in w.enabled: run('modprobe','-n','wireguard')
    if 'l2tp' in w.enabled:
        check(P('/dev/ppp').exists() or run('modinfo','-F','filename','ppp_generic',soft=True),"PPP kernel support missing.")
    if "l2tp" in w.enabled or 'ikev2' in w.enabled:
        for mod in ('af_key','xfrm_user','xt_policy'):
            run('modprobe','-n',mod)
    check(shutil.disk_usage('/').free>=2*1024**3,"Need 2 GiB free on the root filesystem.")

def test_port(protocol,n):
    check(not run('ss','-H','-ln'+protocol[0],'sport','=',':'+str(n)),f"Busy: {protocol}/{n}.")
    if n==22 or (os.getenv('SSH_CONNECTION','').split() or [''])[-1]==str(n):
        raise Stop("Refusing to overlap the management port.")

def verify_cert(c):
    root=P('/etc/letsencrypt/live',c['DOMAIN'])
    cert=root/'cert.pem'
    key=root/'privkey.pem'
    for f in ('cert.pem','fullchain.pem','privkey.pem','chain.pem'):
        check((root/f).is_file(),"Missing certificate component: "+f)
    run("openssl","x509","-noout","-checkend","604800","-in",cert)
    check('does match' in run("openssl","x509","-noout","-checkhost",c['DOMAIN'],"-in",cert),
          "Certificate hostname mismatch.")
    check(run("openssl","x509","-noout","-pubkey","-in",cert)==run("openssl","rsa","-pubout","-in",key),
          "A matching RSA key is required.")
    run("openssl","verify","-untrusted",root/"chain.pem",cert)

def atomic(path,data,mode):
    path=P(path)
    check(not path.is_symlink() and not any(p.is_symlink() for p in path.parents if p!=P('/var/run')),
          "Refusing a linked output path: "+str(path))
    check(not path.exists() or path.is_file(),"Unexpected target type: "+str(path))
    path.parent.mkdir(parents=True,exist_ok=True,mode=0o755)
    with tempfile.NamedTemporaryFile(dir=path.parent,delete=False) as t:
        tmp=P(t.name)
        try:
            os.fchmod(t.fileno(),mode)
            t.write(data if isinstance(data,bytes) else data.encode())
            t.flush()
            os.fsync(t.fileno())
            os.replace(tmp,path)
        finally: tmp.unlink(missing_ok=True)

class Install:
    def __init__(self,w,files,units):
        self.w=w
        self.c=w.c
        self.files=files
        self.units=units
        self.started=[]
        self.saved=set()
        self.original={}
        self.forward=run("sysctl","-n","net.ipv4.ip_forward")
        self.vpn_rule=run("ip","-4","rule","show")
        self.bak=P('/var/backups/ovl-5vpl')/datetime.datetime.utcnow().strftime('%Y%m%dT%H%M%SZ-%f')
        self.bak.mkdir(parents=True,mode=0o700)
        print("Root-only backup:",self.bak,flush=True)
        self.record('started')

    def record(self,phase):
        atomic(self.bak/'progress.json',json.dumps({'version':VERSION,'phase':phase,'choices':self.w.enabled,
              'units':self.units,'started':self.started,'paths':sorted(self.original)}),0o600)
    def save(self,path):
        p=P(path)
        if str(p) in self.original: return
        check(not p.is_symlink() and (not p.exists() or p.is_file()),"Unsafe target: "+str(p))
        if p.exists():
            dest=self.bak/str(p).lstrip('/')
            dest.parent.mkdir(parents=True,exist_ok=True)
            shutil.copy2(p,dest)
            self.original[str(p)]=True
        else:self.original[str(p)]=False
    def write(self,path,body,mode=0o600):
        self.save(path)
        atomic(path,body,mode)
    def dependencies(self):
        print("Installing selected packages with automatic daemon startup inhibited.",flush=True)
        env=dict(os.environ,DEBIAN_FRONTEND='noninteractive',NEEDRESTART_MODE='l',LC_ALL='C')
        policy=P('/usr/sbin/policy-rc.d')
        with policy.open("xb") as f:
            f.write(b'#!/bin/sh\nexit 101\n')
            os.fchmod(f.fileno(),0o755)
        try:
            run('apt-get','-o','Acquire::Retries=2','update',timeout=900,env=env)
            pkgs=packages(self.w.enabled)
            if self.c.get('ISSUE_CERT')=='y': pkgs+=['certbot']
            run('apt-get','--no-install-recommends','-y','install',*pkgs,timeout=1400,env=env)
        finally:
            if policy.exists() and policy.read_bytes()==b'#!/bin/sh\nexit 101\n': policy.unlink()
        for p in self.files: self.save(p)
        if 'l2tp' in self.w.enabled:
            check(list(P('/usr/lib/pppd').glob('*/radius.so')) and list(P('/usr/lib/pppd').glob('*/radattr.so')),
                  "PPP RADIUS plugins absent.")
            run("modprobe","pppol2tp")
        if "ikev2" in self.w.enabled:
            for name in ('eap-radius','eap-identity','eap-mschapv2'):
                check(P('/usr/lib/ipsec/plugins/libstrongswan-'+name+'.so').is_file(),name+" plugin missing.")
        if 'cisco' in self.w.enabled:
            check(P('/etc/radcli/dictionary').is_file(),"Install the radcli dictionary for this Ubuntu release.")
            if not run('id','-u','ocserv',soft=True):
                run('useradd','--system','--user-group','--home-dir','/var/lib/ocserv','--no-create-home','--shell','/usr/sbin/nologin','ocserv')
            P('/var/lib/ocserv').mkdir(mode=0o755,exist_ok=True)
            if run("systemctl","cat","ocserv.socket",soft=True): run("systemctl","disable","--now","ocserv.socket")
        if 'openvpn' in self.w.enabled:
            run('modprobe','tun')
            run('systemctl','disable','openvpn.service',soft=True)
        for cmd in ('wg-quick','ocserv','openvpn','xl2tpd','ipsec'):
            if cmd=='ipsec' and set(self.w.enabled)&{'l2tp','ikev2'}:check(shutil.which(cmd),'IPsec CLI missing.')
    def certificate(self):
        c=self.c
        if 'DOMAIN' not in c: return
        if c['ISSUE_CERT']=='y':
            print("Requesting a new certificate. TCP 80 must already be reachable.",flush=True)
            run('certbot','certonly','--standalone','--non-interactive','--agree-tos','--key-type','rsa',
                '--rsa-key-size','3072','--email',c['LE_EMAIL'],'--cert-name',c['DOMAIN'],'-d',c['DOMAIN'],timeout=300)
        verify_cert(c)
        if 'ikev2' in self.w.enabled:
            path=P('/etc/letsencrypt/live',c['DOMAIN'])
            for src,dst,mode in [('cert','certs/ovl-node',0o644),('chain','cacerts/ovl-chain',0o644),('privkey','private/ovl-node',0o600)]:
                self.write('/etc/ipsec.d/'+dst+'.pem',(path/(src+'.pem')).read_bytes(),mode)
    def keys(self):
        c=self.c
        if "wireguard" in self.w.enabled:
            private=run("wg","genkey")
            pub=run("wg","pubkey",data=private+'\n')
            check(len(private)==len(pub)==44,"WireGuard key generation failed.")
            self.write("/etc/wireguard/server.key",private+"\n")
            self.write("/etc/wireguard/server.pub",pub+"\n",0o644)
            self.files,self.units=render(self.w,private)
            print("New WireGuard PUBLIC key:",pub)
        if "openvpn" in self.w.enabled:
            root=P("/etc/openvpn")
            (root/'ccd').mkdir(exist_ok=True,mode=0o755)
            for x in ('ca.crt','ca.key','server.key','server.crt','tls-crypt.key','client-template.txt'):
                check(not (root/x).exists(),"Refusing to replace OpenVPN PKI: "+x)
            with tempfile.TemporaryDirectory(dir=self.bak) as tmp:
                p=P(tmp)
                run('openssl','ecparam','-name','prime256v1','-genkey','-noout','-out',p/'ca.key')
                run('openssl','req','-new','-x509','-days','3650','-sha256','-key',p/'ca.key',
                    '-subj','/CN=OVL-Node-CA','-out',p/'ca.crt')
                run('openssl','ecparam','-name','prime256v1','-genkey','-noout','-out',p/'server.key')
                run('openssl','req','-new','-sha256','-key',p/'server.key','-subj','/CN='+c['SERVER_ID'],'-out',p/'node.csr')
                (p/'ext').write_text('basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\n')
                run('openssl','x509','-req','-in',p/'node.csr','-CA',p/'ca.crt','-CAkey',p/'ca.key',
                    '-CAcreateserial','-days','825','-sha256','-extfile',p/'ext','-out',p/'server.crt')
                run('openssl','verify','-purpose','sslserver','-CAfile',p/'ca.crt',p/'server.crt')
                run('openvpn','--genkey','secret',p/'tls-crypt.key')
                for x in ('ca.crt','ca.key','server.key','server.crt','tls-crypt.key'):
                    self.write(root/x,(p/x).read_bytes(),0o644 if x.endswith('.crt') else 0o600)
                proto=c["OVPN_PROTO"].replace('tcp','tcp-client').replace('udp4','udp').replace('udp6','udp')
                profile='client\ndev tun\nproto '+('tcp-client' if proto.startswith('tcp') else 'udp')+'\nremote '+c['PUBLIC_IP']+' '+c['OVPN_PORT']+'\nremote-cert-tls server\nverify-x509-name '+c['SERVER_ID']+' name\nauth-user-pass\nauth-nocache\nverb 3\n'
                profile+='tun-mtu '+c['OVPN_MTU']+'\n'
                profile+='<ca>\n'+(root/'ca.crt').read_text()+'</ca>\n<tls-crypt>\n'+(root/'tls-crypt.key').read_text()+'</tls-crypt>\n'
                self.write(root/'client-template.txt',profile)
            P('/var/log/openvpn').mkdir(mode=0o755,exist_ok=True)
            P('/var/lib/ovl-openvpn').mkdir(mode=0o755,exist_ok=True)
            q=P('/var/lib/ovl-openvpn/retry')
            q.mkdir(mode=0o700,exist_ok=False)
            os.chmod(q.parent,0o755)
            os.chmod(root/'ccd',0o755)
            shutil.chown(q,user='nobody',group='nogroup')
    def activate(self):
        c=self.c
        print("Validating selected configurations and starting services.",flush=True)
        for p,(body,mode) in self.files.items():
            self.write(p,body,mode)
        if 'openvpn' in self.w.enabled:
            run('install','-d','-m','0755','/var/lib/ovl-openvpn')
            run('install','-d','-m','0755','/var/log/openvpn')
        if 'wireguard' in self.w.enabled:
            os.chmod('/etc/wireguard',0o700)
        if 'openvpn' in self.w.enabled:
            check('openvpn@server' in run('systemctl','list-unit-files','openvpn@.service','--no-legend')
                  or run('systemctl','cat','openvpn@server.service',soft=True),"No compatible OpenVPN service template.")
        if 'wireguard' in self.w.enabled:
            run("wg-quick","strip","wg0")
        if 'cisco' in self.w.enabled:
            run("ocserv","--test-config","--config=/etc/ocserv/ocserv.conf")
        if 'openvpn' in self.w.enabled:
            check(P('/etc/openvpn').stat().st_mode & 0o001,"OpenVPN hooks need directory traversal.")
        if c['NAT']=='y':
            run("sysctl","-w","net.ipv4.ip_forward=1")
        run("systemctl","daemon-reload")
        for unit in self.units:
            if "timer" in unit: continue
            print("Starting",unit,flush=True)
            self.started.append(unit)
            if unit in ('xl2tpd.service','strongswan-starter.service'):
                run("systemctl","enable",unit,timeout=60,soft=True)
                run("systemctl","start",unit,timeout=120)
            else:run("systemctl","enable","--now",unit,timeout=120)
            check(run("systemctl","is-active",unit)=="active","Inactive: "+unit)
        time.sleep(2)
        verify_node(self.w.enabled,c)
        for unit in self.units:
            if not unit.endswith('.timer'):continue
            self.started.append(unit)
            run("systemctl","enable","--now",unit)
            check(run("systemctl","is-active",unit)=="active","Inactive timer: "+unit)
        self.record('complete')
    def rollback(self):
        print("Install failed. Stopping only newly activated units and restoring staged files.",file=sys.stderr)
        failed=[]
        def attempt(*args):
            try: run(*args,timeout=45)
            except Exception: failed.append(P(args[0]).name+':'+str(args[1]))
        for u in reversed(self.started):
            attempt("systemctl","disable","--now",u)
        if 'ovl-vpn-internet-nat.service' in self.started:
            attempt('/usr/local/sbin/ovl-vpn-internet-nat.sh','remove')
        for path,exists in reversed(list(self.original.items())):
            try:
                p=P(path)
                if exists: shutil.copy2(self.bak/path.lstrip('/'),p)
                else: p.unlink(missing_ok=True)
            except OSError: failed.append(path)
        if self.c['NAT']=='y':attempt("sysctl","-w","net.ipv4.ip_forward="+self.forward)
        attempt("systemctl","daemon-reload")
        self.record("rollback-review" if failed else "config-restored")
        print("Review backup and APT/ACME, routes and firewall before retry:",self.bak)
        if failed: print("Manual recovery required for:",*failed)


def fixture(mask,profile='ger1',changes=None,log=None):
    vals={'PROFILE':'new-node','REFERENCE':profile,'WAN':'eth0','PUBLIC_IP':'192.0.2.31','GATE':'10.90.0.1',
          'NODE_HOSTNAME':'example-node','DOMAIN':'vpn.example.org','LE_EMAIL':'ops@example.org'}
    vals.update({'INSTALL_'+PREFIX[p]:('y' if (mask>>j)&1 else 'n') for j,p in enumerate(ORDER)})
    vals.update(changes or {})
    def answer(k,default):
        if log is not None:log.append([k,default])
        if k in vals:return vals[k]
        if default is None:return "ExampleValueOnly1234567890abcdefghijklmnop"
        return ""
    w=Wizard(reader=answer)
    with contextlib.redirect_stdout(io.StringIO()): w.run()
    return w

def self_test():
    variants=0
    for g,mask in itertools.product(('ger1','ger2'),range(32)):
        w=fixture(mask,g)
        expected=[p for j,p in enumerate(ORDER) if mask & (1<<j)]
        check(w.enabled==expected,"Protocol selection failed.")
        if expected:
            files,units=render(w)
            safe_plan(w,files)
            test_paths=['/etc/openvpn/server.conf','/etc/wireguard/wg0.conf','/etc/ocserv/ocserv.conf',
                        '/etc/xl2tpd/xl2tpd.conf','/etc/strongswan.d/charon/eap-radius.conf']
            for name,path in zip(ORDER,test_paths):
                check((path in files)==(name in expected),"Selection leaked: "+name)
            conf=dict(line.split('=',1) for line in files[str(STATE)][0].splitlines() if '=' in line)
            check(conf.get('SCRIPT_VERSION')==VERSION and conf.get('ENABLED')==','.join(w.enabled),"Manifest roundtrip failed.")
            check(json.loads(files['/etc/ovl/installed-units.json'][0])==units,"Incomplete unit set.")
            script=firewall(w)
            check('1:-add' in script and 'remove' in script,'Firewall apply/undo argument failure.')
            for p,(body,mode) in files.items():
                if p.endswith('.service') and 'ExecStart=' in body:
                    for command in re.findall(r'(?m)^ExecStart=(.+)$',body):
                        for arg in command.split():
                            if arg.startswith('/usr/local/'):check(arg in files,"Missing helper: "+arg)
            check(len(units)==len(set(units)),"Duplicate service.")
            check(('strongswan-starter.service' in units)==bool(mask&24),"Incorrect shared IPsec service.")
        variants+=1
    for bad in [{'WG_PORT':'500'},{'WG_NET':'10.1.3.0/24'},{'OC_AUTH':'1818'},
                {'L2TP_START':'130','L2TP_END':'100'},{'OC_SOURCE':'192.0.2.31'},
                {'GATE':'0.0.0.0'},{'OC_TCP_PORT':'443'},{'WG_API_TOKEN':'bad'},
                {'WAN':'bad;exit'},{'OVPN_NET':'192.0.2.0/24'}]:
        try:fixture(31,changes=bad)
        except (ValueError,Stop):continue
        raise Stop("Invalid test input accepted: "+next(iter(bad)))
    print("PASS:",variants,"selection/profile cases and 10 negative cases. Offline checks only.")


def verify_node(enabled,c):
    units={'openvpn':'openvpn@server','wireguard':'wg-quick@wg0','cisco':'ocserv','l2tp':'xl2tpd','ikev2':'strongswan-starter'}
    for p in enabled:
        check(run("systemctl","is-active",units[p],soft=True)=="active","Inactive: "+units[p])
    if 'wireguard' in enabled:
        check(run('wg','show','wg0','listen-port')==c['WG_PORT'],"WireGuard listen port mismatch.")
        check(run('wg','show','wg0','public-key')==P('/etc/wireguard/server.pub').read_text().strip(),"WireGuard public key mismatch.")
    if 'openvpn' in enabled:check(P('/sys/class/net/tun0').is_dir(),"Expected OpenVPN tun0 interface.")
    if set(enabled)&{'l2tp','ikev2'}:
        text=run('ipsec','statusall')
        for p in ('l2tp','ikev2'):
            if p in enabled:check("ovl-"+p+"-" in text,"Missing IPsec profile: "+p)
    for k,protocol in [('OVPN_PORT',c.get('OVPN_PROTO','')[:3]),('OC_TCP_PORT','tcp'),('OC_UDP_PORT','udp'),
                        ('CONTROL_PORT','tcp'),('L2TP_PORT','udp'),('IKE_PORT','udp'),('NATT_PORT','udp')]:
        if c.get(k,'0')!='0':
            check(run('ss','-H','-ln'+protocol[0],'sport','=',':'+c[k]),"Missing listener: "+k)
    if 'l2tp' in enabled:
        for port in (1814,1815):
            check('127.0.0.1' in run('ss','-H','-lnu','sport','=',':'+str(port)),"Loopback RADIUS proxy missing.")
    if c['NAT']=='y':check(run('sysctl','-n','net.ipv4.ip_forward')=='1',"IPv4 forwarding off.")
    print("Local listeners and services passed. Real client auth/accounting still required.")

def health():
    check(os.geteuid()==0 and STATE.is_file(),"No v2 node state; --check is not for legacy servers.")
    c=dict(line.split('=',1) for line in STATE.read_text().splitlines() if '=' in line)
    enabled=c['ENABLED'].split(',')
    check(c.get('SCRIPT_VERSION')==VERSION and set(enabled)<=set(ORDER),"Legacy or unknown node state.")
    verify_node(enabled,c)
    for unit in json.loads((BASE/'installed-units.json').read_text()):
        check(run('systemctl','is-active',unit,soft=True)=='active','Inactive unit: '+unit)
        if unit.endswith('.timer'):
            last=run('systemctl','show',unit[:-6]+'.service','-p','Result','--value',soft=True)
            check(last in ('','success'),"Last scheduled job failed: "+unit)
    print("Timers active; timers may not have fired yet.")

def main():
    parser=argparse.ArgumentParser(prog=STATE.stem+'.sh',description="OVL node wizard. Default: install on a fresh node only.")
    mode=parser.add_mutually_exclusive_group()
    mode.add_argument('--plan',action='store_true',help='Render and validate without writes, secrets or package changes')
    mode.add_argument('--check',action='store_true',help='Read local v2 service and listener state')
    mode.add_argument('--self-test',action='store_true',help='Offline selection and validation suite')
    parser.add_argument('--site',help='Private JSON with trusted address defaults')
    parser.add_argument('--version',action='version',version=VERSION)
    args=parser.parse_args()
    if args.self_test: return self_test()
    if args.check: return health()
    if not args.plan:
        require_os()
        refuse_managed()

    w=Wizard(plan=args.plan,site=site_defaults(args.site))
    print("OVL",VERSION,"|", "PLAN: no changes" if args.plan else "NEW NODE INSTALLATION ONLY")
    print("Enter accepts a displayed default. Type y or n. Secrets never have defaults.")
    w.run()
    if not w.enabled:
        print("All five skipped. No changes.")
        return
    files,units=render(w)
    safe_plan(w,files)
    w.summary()
    print("Units:",*units)
    print("Rendered and checked",len(files),"files. No authentication or accounting test performed.")
    if args.plan:
        print("Plan only. No packages, keys, remote API writes or service changes.")
        return
    with open('/run/ovl-5vpl.lock','a') as lock:
        fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        fresh(w,files)
        print("Confirm OpenGate enrollment, unique pools, DNS, access rules, CA and a recoverable VM snapshot.")
        print("Remember: HTTP-01 renewal can briefly interrupt Cisco on TCP 80.")
        check(input("Type REGISTERED if OpenGate is ready: ").strip()=="REGISTERED","Cancelled before package changes.")
        check(input("Type APPLY to install this plan: ").strip()=="APPLY","Cancelled before package changes.")
        job=Install(w,files,units)
        try:
            job.dependencies()
            job.certificate()
            job.keys()
            job.activate()
        except BaseException:
            job.rollback()
            raise
    print("Local installation completed. Read /etc/ovl/install-manifest.txt and run --check.")
    print("Before admitting users: register keys, run real per-protocol auth, quota, disconnect and accounting tests.")
    if 'openvpn' in w.enabled:print("Private OpenVPN client template: /etc/openvpn/client-template.txt")
    if len(w.enabled)==5:print("Rollout helper staged only. Register the node agent separately.")


ASSETS['/etc/radcli/ocserv.conf'] = r'''# OVL generated; contract $CONTRACT_VERSION
authserver $OC_HOST:$OC_AUTH
acctserver $OC_HOST:$OC_ACCT
servers /etc/radcli/servers
dictionary /etc/radcli/dictionary
nas-identifier $OC_NAS_ID
bindaddr $OC_SOURCE
radius_timeout $RADIUS_TIMEOUT
radius_retries $RADIUS_RETRIES
'''

ASSETS['/etc/radcli/servers'] = r'''$OC_HOST $OC_SECRET
'''

ASSETS['/etc/ocserv/ocserv.conf'] = r'''# OVL generated; contract $CONTRACT_VERSION
auth = "radius[config=/etc/radcli/ocserv.conf,groupconfig=true,nas-identifier=$OC_NAS_ID]"
acct = "radius[config=/etc/radcli/ocserv.conf]"
tcp-port = $OC_TCP_PORT
udp-port = $OC_UDP_PORT
listen-host = $OC_BIND
server-cert = /etc/letsencrypt/live/$DOMAIN/fullchain.pem
server-key = /etc/letsencrypt/live/$DOMAIN/privkey.pem
device = vpns
ipv4-network = $OC_BASE
ipv4-netmask = 255.255.255.0
isolate-workers = true
max-clients = $OC_CLIENTS
max-same-clients = $OC_SAME
rate-limit-ms = 100
stats-report-time = $OC_REPORT
run-as-user = ocserv
run-as-group = ocserv
chroot-dir = /var/lib/ocserv
socket-file = /run/ocserv-socket
use-occtl = true
pid-file = /run/ocserv.pid
keepalive = 32400
dpd = 90
mobile-dpd = 1800
try-mtu-discovery = false
dns = $OC_DNS1
dns = $OC_DNS2
route = default
tunnel-all-dns = true
ping-leases = false
predictable-ips = true
log-level = 2
$MTU_LINE
'''

ASSETS['/etc/ipsec.conf'] = r'''# OVL generated; contract $CONTRACT_VERSION
config setup
    uniqueids=no

conn ovl-l2tp-psk
    keyexchange=ikev1
    authby=secret
    type=transport
    left=%defaultroute
    leftid=$PUBLIC_IP
    leftprotoport=17/$L2TP_PORT
    right=%any
    rightprotoport=17/%any
    ike=aes128-sha1-modp1024,aes256-sha1-modp2048,aes128-sha1-modp2048,3des-sha1-modp2048,3des-sha1-modp1024!
    esp=aes256-sha1,aes192-sha1,aes128-sha1!
    ikelifetime=1d
    lifetime=30m
    dpddelay=120s
    dpdtimeout=600s
    dpdaction=clear
    rekey=no
    forceencaps=yes
    mobike=no
    auto=add

conn ovl-ikev2-eap
    keyexchange=ikev2
    type=tunnel
    auto=add
    left=%defaultroute
    leftid=@$DOMAIN
    leftauth=pubkey
    leftcert=/etc/ipsec.d/certs/ovl-node.pem
    leftsendcert=always
    leftsubnet=0.0.0.0/0
    right=%any
    rightauth=eap-radius
    eap_identity=%identity
    rightsourceip=$IKE_NET
    rightdns=$IKE_DNS
    ike=aes256gcm16-prfsha384-ecp384,aes128gcm16-prfsha256-ecp256!
    esp=aes256gcm16-ecp384,aes128gcm16-ecp256!
    dpddelay=${IKE_DPD}s
    dpdaction=clear
    rekey=no
    fragmentation=yes
    forceencaps=yes
    mobike=$MOBIKE
'''

ASSETS['/etc/strongswan.d/charon/eap-radius.conf'] = r'''eap-radius {
    load = yes
    accounting = yes
    accounting_interval = ${IKE_INTERVAL}s
    accounting_close_on_timeout = no
    accounting_requires_vip = yes
    servers {
        opengate {
            address = $IKE_HOST
            auth_port = $IKE_AUTH
            acct_port = $IKE_ACCT
            secret = $IKE_SECRET
            nas_identifier = $IKE_NAS_ID
        }
    }
}
'''

ASSETS['/etc/xl2tpd/xl2tpd.conf'] = r'''[global]
; OVL generated; contract $CONTRACT_VERSION
port = $L2TP_PORT
[lns default]
ip range = $L2TP_RANGE
local ip = $L2TP_LOCAL
require authentication = yes
name = $L2TP_NAS_ID
ppp debug = no
pppoptfile = /etc/ppp/options.xl2tpd
length bit = yes
require chap = no
refuse pap = no
refuse chap = no
'''

ASSETS['/etc/ppp/options.xl2tpd'] = r'''# OVL generated; contract $CONTRACT_VERSION
name l2tpd
plugin radius.so
plugin radattr.so
radius-config-file /etc/radiusclient/radiusclient.conf
map-to-ifname
avpair NAS-Identifier=$L2TP_NAS_ID
auth
refuse-eap
refuse-pap
refuse-chap
refuse-mschap
require-mschap-v2
ipcp-accept-local
ipcp-accept-remote
ms-dns $L2TP_DNS1
ms-dns $L2TP_DNS2
connect-delay 5000
nodefaultroute
mtu $L2TP_MTU
mru $L2TP_MTU
'''

ASSETS['/etc/radiusclient/dictionary.ovl'] = r'''# OVL L2TP RADIUS dictionary
ATTRIBUTE User-Name 1 string
ATTRIBUTE User-Password 2 string
ATTRIBUTE CHAP-Password 3 string
ATTRIBUTE NAS-IP-Address 4 ipaddr
ATTRIBUTE NAS-Port 5 integer
ATTRIBUTE Service-Type 6 integer
ATTRIBUTE Framed-Protocol 7 integer
ATTRIBUTE Framed-IP-Address 8 ipaddr
ATTRIBUTE Framed-MTU 12 integer
ATTRIBUTE Framed-Compression 13 integer
ATTRIBUTE Reply-Message 18 string
ATTRIBUTE Class 25 string
ATTRIBUTE Session-Timeout 27 integer
ATTRIBUTE Idle-Timeout 28 integer
ATTRIBUTE NAS-Identifier 32 string
ATTRIBUTE Acct-Status-Type 40 integer
ATTRIBUTE Acct-Delay-Time 41 integer
ATTRIBUTE Acct-Input-Octets 42 integer
ATTRIBUTE Acct-Output-Octets 43 integer
ATTRIBUTE Acct-Session-Id 44 string
ATTRIBUTE Acct-Authentic 45 integer
ATTRIBUTE Acct-Session-Time 46 integer
ATTRIBUTE Acct-Input-Packets 47 integer
ATTRIBUTE Acct-Output-Packets 48 integer
ATTRIBUTE Acct-Terminate-Cause 49 integer
ATTRIBUTE Acct-Input-Gigawords 52 integer
ATTRIBUTE Acct-Output-Gigawords 53 integer
ATTRIBUTE CHAP-Challenge 60 string
ATTRIBUTE NAS-Port-Type 61 integer
ATTRIBUTE Acct-Interim-Interval 85 integer
VENDOR Microsoft 311
ATTRIBUTE MS-CHAP-Response 1 string Microsoft
ATTRIBUTE MS-CHAP-Error 2 string Microsoft
ATTRIBUTE MS-CHAP-CPW-1 3 string Microsoft
ATTRIBUTE MS-CHAP-CPW-2 4 string Microsoft
ATTRIBUTE MS-CHAP-LM-Enc-PW 5 string Microsoft
ATTRIBUTE MS-CHAP-NT-Enc-PW 6 string Microsoft
ATTRIBUTE MS-MPPE-Encryption-Policy 7 integer Microsoft
ATTRIBUTE MS-MPPE-Encryption-Types 8 integer Microsoft
ATTRIBUTE MS-CHAP-Domain 10 string Microsoft
ATTRIBUTE MS-CHAP-Challenge 11 string Microsoft
ATTRIBUTE MS-CHAP-MPPE-Keys 12 string Microsoft
ATTRIBUTE MS-MPPE-Recv-Key 17 string Microsoft
ATTRIBUTE MS-CHAP2-Response 25 string Microsoft
ATTRIBUTE MS-CHAP2-Success 26 string Microsoft
ATTRIBUTE Message-Authenticator 80 string
VALUE Service-Type Framed-User 2
VALUE Service-Type Login-User 1
VALUE Service-Type Authenticate-Only 8
'''

ASSETS['/etc/radiusclient/radiusclient.conf'] = r'''authserver 127.0.0.1:1814
acctserver 127.0.0.1:1815
servers /etc/radiusclient/servers
dictionary /etc/radiusclient/dictionary.ovl
login_tries 4
login_timeout 60
nologin /etc/nologin
issue /etc/issue
seqfile /var/run/radius.seq
radius_timeout $RADIUS_TIMEOUT
radius_retries $RADIUS_RETRIES
mapfile /etc/radiusclient/port-id-map
bindaddr 127.0.0.1
'''

ASSETS['/etc/radiusclient/servers'] = r'''$L2TP_HOST $L2TP_SECRET
127.0.0.1 $L2TP_SECRET
'''

ASSETS['/usr/local/lib/ovl/l2tp-radius-ma-proxy.py'] = r'''#!/usr/bin/python3
import hashlib, hmac, os, socket, struct, threading
LISTEN_IP = '127.0.0.1'
UPSTREAM_IP = os.environ['UPSTREAM_IP']
AUTH_PORT = int(os.environ.get('AUTH_PORT', '1814'))
ACCT_PORT = int(os.environ.get('ACCT_PORT', '1815'))
SERVERS = '/etc/radiusclient/servers'

def get_secret():
    with open(SERVERS, encoding='ascii') as f:
        for line in f:
            fields = line.split('#', 1)[0].split()
            if len(fields) >= 2 and fields[0] == UPSTREAM_IP:
                return fields[1].encode('ascii')
    raise RuntimeError('dedicated RADIUS secret not found')

SECRET = get_secret()

def add_message_authenticator(packet):
    if len(packet) < 20:
        raise ValueError('short RADIUS packet')
    code, ident, length = struct.unpack('!BBH', packet[:4])
    if length != len(packet) or length > 4096:
        raise ValueError('invalid RADIUS length')
    if code != 1:
        return packet
    pos, found = 20, False
    while pos < length:
        if pos + 2 > length:
            raise ValueError('truncated attribute')
        at, al = packet[pos], packet[pos + 1]
        if al < 2 or pos + al > length:
            raise ValueError('invalid attribute length')
        if at == 80:
            if al != 18:
                raise ValueError('invalid Message-Authenticator length')
            found = True
        pos += al
    if found:
        return packet
    p = bytearray(packet + bytes((80, 18)) + bytes(16))
    p[2:4] = struct.pack('!H', len(p))
    p[-16:] = hmac.new(SECRET, bytes(p), hashlib.md5).digest()
    return bytes(p)

def handle(data, peer, upstream_port, is_auth, listener_socket):
    if peer[0] not in ('127.0.0.1', '::1'):
        return
    try:
        outgoing = add_message_authenticator(data) if is_auth else data
        if len(outgoing) < 20 or struct.unpack('!H', outgoing[2:4])[0] != len(outgoing):
            return
    except Exception:
        return
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as up:
        up.settimeout(8)
        try:
            up.bind((os.environ['UPSTREAM_SOURCE'], 0))
            up.connect((UPSTREAM_IP, upstream_port))
            up.send(outgoing)
            response, _ = up.recvfrom(4096)
            if len(response) >= 20 and response[1] == data[1]:
                listener_socket.sendto(response, peer)
        except (OSError, socket.timeout):
            pass

from concurrent.futures import ThreadPoolExecutor
pool = ThreadPoolExecutor(max_workers=32)
slots = threading.BoundedSemaphore(128)
def process(*args):
    try:
        handle(*args)
    finally:
        slots.release()

def listener(port, upstream_port, is_auth):
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.bind((LISTEN_IP, port))
    while True:
        data, peer = s.recvfrom(4096)
        if slots.acquire(False):
            pool.submit(process, data, peer, upstream_port, is_auth, s)

def main():
    threading.Thread(target=listener, args=(1814, AUTH_PORT, True), daemon=True).start()
    listener(1815, ACCT_PORT, False)

if __name__ == '__main__':
    main()
'''

ASSETS['/etc/systemd/system/ovl-l2tp-radius-ma-proxy.service'] = r'''[Unit]
Description=OVL L2TP RADIUS authentication and accounting compatibility proxy
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
EnvironmentFile=/etc/ovl/l2tp-radius-proxy.env
ExecStart=/usr/bin/python3 /usr/local/lib/ovl/l2tp-radius-ma-proxy.py
Restart=always
RestartSec=2
User=root
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadOnlyPaths=/etc/radiusclient/servers /etc/ovl/l2tp-radius-proxy.env /usr/local/lib/ovl/l2tp-radius-ma-proxy.py
RestrictAddressFamilies=AF_INET AF_UNIX

[Install]
WantedBy=multi-user.target
'''

ASSETS['/etc/systemd/system/ovl-vpn-internet-nat.service'] = r'''[Unit]
Description=OVL VPN protocol internet NAT rules
After=network-online.target
Wants=network-online.target
[Service]
Type=oneshot
ExecStart=/usr/local/sbin/ovl-vpn-internet-nat.sh
RemainAfterExit=yes
[Install]
WantedBy=multi-user.target
'''

ASSETS['/usr/local/sbin/ovl-ocserv-control.py'] = r'''#!/usr/bin/env python3
import hashlib,hmac,json,re,subprocess,time
from http.server import BaseHTTPRequestHandler,HTTPServer
KEY_PATH="/etc/ovl/ocserv-control.key"
ALLOWED_SOURCE="$CONTROL_IP"
HOST="$OC_SOURCE"
PORT=$CONTROL_PORT
NONCES={}
with open(KEY_PATH,"r",encoding="ascii") as f: SECRET=f.read().strip().encode("ascii")
class Handler(BaseHTTPRequestHandler):
 def respond(self,code,payload):
  data=json.dumps(payload,separators=(",",":")).encode()
  self.send_response(code); self.send_header("Content-Type","application/json")
  self.send_header("Content-Length",str(len(data))); self.end_headers(); self.wfile.write(data)
 def do_POST(self):
  if self.client_address[0]!=ALLOWED_SOURCE or self.path!="/v1/disconnect":
   return self.respond(403,{"ok":False})
  try:
   length=int(self.headers.get("Content-Length","0"))
   if length<2 or length>2048: return self.respond(400,{"ok":False})
   body=self.rfile.read(length); ts=self.headers.get("X-OVL-Timestamp",""); sig=self.headers.get("X-OVL-Signature","")
   if not ts.isdigit() or abs(int(time.time())-int(ts))>60: return self.respond(401,{"ok":False})
   nonce=ts+":"+sig
   if nonce in NONCES: return self.respond(409,{"ok":False})
   expected=hmac.new(SECRET,(ts+"."+body.decode("utf-8")).encode(),hashlib.sha256).hexdigest()
   if not hmac.compare_digest(expected,sig): return self.respond(401,{"ok":False})
   for old in list(NONCES):
    if NONCES[old] < time.time()-60: del NONCES[old]
   if len(NONCES)>=4096: return self.respond(429,{"ok":False})
   NONCES[nonce]=int(ts)
   data=json.loads(body.decode("utf-8")); user=data.get("username","")
   if data.get("reason")!="quota" or not re.fullmatch(r"[A-Za-z0-9_][A-Za-z0-9_.@+-]{0,127}",user):
    return self.respond(400,{"ok":False})
   result=subprocess.run(["/usr/bin/occtl","disconnect","user",user],capture_output=True,text=True,timeout=12)
   return self.respond(200 if result.returncode==0 else 409,{"ok":result.returncode==0,"result":(result.stdout+result.stderr)[-500:]})
  except Exception: return self.respond(500,{"ok":False})
 def log_message(self,fmt,*args): pass
class Control(HTTPServer):
 def get_request(self):
  sock,addr=super().get_request()
  sock.settimeout(4)
  return sock,addr
Control((HOST,PORT),Handler).serve_forever()
'''

ASSETS['/etc/systemd/system/ovl-ocserv-control.service'] = r'''[Unit]
Description=OVL restricted OCserv control API
After=network-online.target ocserv.service
Wants=network-online.target
[Service]
Type=simple
User=root
ExecStart=/usr/bin/python3 /usr/local/sbin/ovl-ocserv-control.py
Restart=always
RestartSec=2
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadOnlyPaths=/etc/ovl/ocserv-control.key /usr/local/sbin/ovl-ocserv-control.py
RestrictAddressFamilies=AF_INET AF_UNIX
[Install]
WantedBy=multi-user.target
'''

ASSETS['/etc/ppp/ip-up.d/ovl-l2tp-session'] = r'''#!/bin/sh
set -eu
IFACE="${PPP_IFACE:-${1:-}}"
case "$IFACE" in ppp[0-9]*) ;; *) exit 0 ;; esac
ATTR="/var/run/radattr.$IFACE"
[ -r "$ATTR" ] || exit 0
USER_NAME="$(awk '$1 == "Class" { print $2; exit }' "$ATTR" | tr -d '\r\n')"
case "$USER_NAME" in ''|*[!A-Za-z0-9_.@+-]*) exit 0 ;; esac
PID="${PPPD_PID:-}"
case "$PID" in ''|*[!0-9]*) exit 0 ;; esac
[ -r "/proc/$PID/comm" ] || exit 0
[ "$(cat "/proc/$PID/comm")" = "pppd" ] || exit 0
umask 077
printf '%s\n' "$PID" > "/run/ovl-l2tp-$IFACE.pid"
printf '%s\n' "$USER_NAME" > "/run/ovl-l2tp-$IFACE.user"
'''

ASSETS['/etc/ppp/ip-down.d/ovl-l2tp-session'] = r'''#!/bin/sh
set -eu
IFACE="${PPP_IFACE:-${1:-}}"
case "$IFACE" in ppp[0-9]*) ;; *) exit 0 ;; esac
rm -f "/run/ovl-l2tp-$IFACE.pid" "/run/ovl-l2tp-$IFACE.user"
'''

ASSETS['/usr/local/sbin/ovl-ikev2-enforce.py'] = r'''#!/usr/bin/env python3
import json,ssl,subprocess,sys,urllib.request
class NoRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,*a): return None
C={}
for line in open("/etc/ovl/5vpl.conf",encoding="utf-8"):
 if "=" in line:
  k,v=line.rstrip().split("=",1); C[k]=v.strip("'")
def post():
 token=open("/etc/ovl/wg-api.token",encoding="ascii").read().strip()
 req=urllib.request.Request(C["WG_API"],data=json.dumps({"action":"ikev2-enforce"}).encode(),
  headers={"Content-Type":"application/json","Authorization":"Bearer "+token},method="POST")
 ctx=ssl.create_default_context(cafile=C.get("WG_CA_FILE") or None)
 with urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),NoRedirect()).open(req,timeout=15) as r: return json.loads(r.read())
def main():
 payload=post()
 blocked=set(payload.get("profiles",[]))
 if not blocked: return
 out=subprocess.check_output(["/usr/sbin/ipsec","statusall","ovl-ikev2-eap"],text=True,timeout=15)
 import re
 sas=[]; cur=None
 for line in out.splitlines():
  m=re.match(r"^\s*ovl-ikev2-eap\[(\d+)\]:\s+ESTABLISHED\b",line)
  if m:
   if cur: sas.append(cur)
   cur={"id":m.group(1),"user":None}; continue
  m=re.match(r"^\s*(?:ovl-ikev2-eap\[\d+\]:\s*)?remote EAP identity:\s*(.*?)\s*$",line)
  if m and cur: cur["user"]=m.group(1).strip().strip('"')
 if cur: sas.append(cur)
 for sa in sas:
  if sa["user"] in blocked:
   subprocess.run(["/usr/sbin/ipsec","down","ovl-ikev2-eap["+sa["id"]+"]"],check=False,timeout=15)
 print("ikev2_active_sas=%d blocked=%d"%(len(sas),len(blocked)))
if __name__=="__main__":
 try: main()
 except Exception as e: print("IKEv2 enforcement error: "+type(e).__name__,file=sys.stderr); sys.exit(1)
'''

ASSETS['/usr/local/sbin/ovl-l2tp-enforce.py'] = r'''#!/usr/bin/env python3
import glob,json,os,signal,ssl,sys,urllib.request
class NoRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,*a): return None
C={}
for line in open("/etc/ovl/5vpl.conf",encoding="utf-8"):
 if "=" in line:
  k,v=line.rstrip().split("=",1); C[k]=v.strip("'")
def main():
 token=open("/etc/ovl/wg-api.token",encoding="ascii").read().strip()
 req=urllib.request.Request(C["WG_API"],data=json.dumps({"action":"l2tp-enforce"}).encode(),
  headers={"Content-Type":"application/json","Authorization":"Bearer "+token},method="POST")
 ctx=ssl.create_default_context(cafile=C.get("WG_CA_FILE") or None)
 with urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),NoRedirect()).open(req,timeout=15) as r: profiles=set(json.loads(r.read()).get("profiles",[]))
 count=0
 for path in glob.glob("/run/ovl-l2tp-ppp*.user"):
  iface=os.path.basename(path)[len("ovl-l2tp-"):-len(".user")]
  try:
   user=open(path,encoding="utf-8").read().strip()
   if user not in profiles: continue
   pid=int(open("/run/ovl-l2tp-"+iface+".pid").read().strip())
   if open("/proc/"+str(pid)+"/comm").read().strip()!="pppd": continue
   os.kill(pid,signal.SIGTERM); count+=1
  except (OSError,ValueError): pass
 print("l2tp_blocked=%d disconnect_requests=%d"%(len(profiles),count))
if __name__=="__main__":
 try: main()
 except Exception as e: print("L2TP enforcement error: "+type(e).__name__,file=sys.stderr); sys.exit(1)
'''

ASSETS['/etc/systemd/system/ovl-$name-enforce.service'] = r'''[Unit]
Description=OVL ${name} expiry and quota enforcement
After=network-online.target
Wants=network-online.target
[Service]
Type=oneshot
User=root
ExecStart=/usr/bin/python3 /usr/local/sbin/ovl-${name}-enforce.py
'''

ASSETS['/etc/systemd/system/ovl-$name-enforce.timer'] = r'''[Unit]
Description=Run OVL ${name} enforcement periodically
[Timer]
OnBootSec=90s
OnUnitActiveSec=30s
AccuracySec=5
Persistent=true
[Install]
WantedBy=timers.target
'''

ASSETS['/etc/systemd/system/ovl-wg-sync.service'] = r'''[Unit]
Description=OVL WireGuard peer and accounting sync
After=network-online.target wg-quick@wg0.service
Wants=network-online.target
[Service]
Type=oneshot
ExecStart=/usr/bin/python3 /usr/local/sbin/ovl-wg-sync.py
User=root
'''

ASSETS['/etc/systemd/system/ovl-wg-sync.timer'] = r'''[Unit]
Description=Run OVL WireGuard sync periodically
[Timer]
OnBootSec=45s
OnUnitActiveSec=${WG_SYNC}s
Persistent=true
[Install]
WantedBy=timers.target
'''

ASSETS['/usr/local/sbin/ovl-dashboard-probe'] = r'''#!/usr/bin/python3
import time,os,json,glob,re,subprocess as sp
from pathlib import Path
def run(*a):
    return sp.check_output(a,text=True,timeout=3,stderr=sp.DEVNULL)
def active(unit):
    return sp.run(['systemctl','is-active','--quiet',unit],timeout=3).returncode==0
def ovpn():
    if not (active('openvpn@server') or active('openvpn-server@server')):return False
    path=Path('/var/log/openvpn/status.log')
    rows=path.read_text().splitlines()
    if time.time()-path.stat().st_mtime>95 or rows[-1]!='END':raise ValueError()
    sep='\t' if '\t' in rows[0] else ','
    if not any(x.startswith('HEADER'+sep+'CLIENT_LIST') for x in rows):raise ValueError()
    return [[f[9] if f[9] not in ('','UNDEF') else f[1],f[3],int(f[8]),int(f[5])+int(f[6])] for f in (x.split(sep) for x in rows) if f[0]=='CLIENT_LIST' and not (f[1].upper() in ('','UNDEF') and f[9].upper() in ('','UNDEF') and not f[3] and not f[4])]
def wg():
    devs=run('wg','show','interfaces').split()
    if not devs:return False
    return [[key,-30<=time.time()-int(t)<=180] for dev,key,t in (x.split() for x in run('wg','show','all','latest-handshakes').splitlines())]
def cisco():
    if not active('ocserv'):return False
    return [[x['Username'],x.get('VPN IP','')] for x in json.loads(run('occtl','-j','show','users')) if str(x.get('State','connected')).lower()=='connected']
def l2():
    if not active('xl2tpd') or 'IKEv1' not in status:return False
    result=[]
    for p in glob.glob('/run/ovl-l2tp-ppp*.user'):
        iface=Path(p).stem[9:]
        if not re.fullmatch('ppp[0-9]+',iface) or not Path('/sys/class/net',iface).exists():continue
        pid=int(Path(p).with_suffix('.pid').read_text())
        if Path('/proc',str(pid),'comm').read_text().strip()=='pppd':
            result.append([Path(p).read_text().strip(),iface])
    return result
def ike():
    if status is None: raise ValueError()
    result=[]
    current=False
    seen=False
    for line in status.splitlines():
        m=re.match(r"^\s*ovl-ikev2-eap\[\d+\]:\s+ESTABLISHED\b",line)
        if m:
            if current: raise ValueError()
            current=True
            seen=True
            continue
        if current:
            m=re.match(r"^\s*(?:ovl-ikev2-eap\[\d+\]:\s*)?remote EAP identity:\s*(.*?)\s*$",line,re.I)
            if m:
                user=m.group(1).strip().strip("\"'")
                if not user: raise ValueError()
                result.append([user,''])
                current=False
    if current: raise ValueError()
    if not seen and not re.search(r"(?m)^\s*ovl-ikev2-eap:\s+.*\bIKEv2\b",status): return False
    return result
try:status=run('ipsec','statusall')
except Exception:status=None
out={}
for name,fn in zip(['OpenVPN','WireGuard','Cisco','L2TP','IKEv2'],[ovpn,wg,cisco,l2,ike]):
    try:out[name]=fn()
    except Exception:out[name]=None
print(json.dumps(out))
'''

ASSETS['rollout'] = r'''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'''

ASSETS['cron'] = r'''* * * * * root /usr/bin/flock -n -E 0 /run/ovl-rollout-extra.lock /usr/bin/timeout 110 /usr/bin/python3 -I /etc/ovl/rollout/agent.py
* * * * * root /usr/bin/sleep 15 && /usr/bin/flock -n -E 0 /run/ovl-rollout-extra.lock /usr/bin/timeout 110 /usr/bin/python3 -I /etc/ovl/rollout/agent.py
* * * * * root /usr/bin/sleep 30 && /usr/bin/flock -n -E 0 /run/ovl-rollout-extra.lock /usr/bin/timeout 110 /usr/bin/python3 -I /etc/ovl/rollout/agent.py
* * * * * root /usr/bin/sleep 45 && /usr/bin/flock -n -E 0 /run/ovl-rollout-extra.lock /usr/bin/timeout 110 /usr/bin/python3 -I /etc/ovl/rollout/agent.py
'''


if __name__=="__main__":
    sys.stdin=os.fdopen(3,'r',encoding='utf-8')
    try:
        main()
    except (KeyboardInterrupt,EOFError):
        sys.exit("Cancelled.")
    except (Stop,ValueError,OSError,sp.SubprocessError,KeyError,tarfile.TarError) as err:
        print("Stopped:",str(err) if isinstance(err,Stop) else type(err).__name__,file=sys.stderr)
        sys.exit(1)
OVL_PYTHON
