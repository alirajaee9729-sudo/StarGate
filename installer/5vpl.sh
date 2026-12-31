#!/usr/bin/env bash
# OVL 5-Protocol VPN installer
# Target: fresh Ubuntu 22.04/24.04. Run as root.
# This script does not modify GER2 or OpenGate; run it only on the new VPN node.
set -Eeuo pipefail
umask 077

SCRIPT_VERSION="1.0.15"
CONTRACT_VERSION="ovl-vpn-node-v2"
LOG="/var/log/5vpl-install.log"
STATE_DIR="/etc/ovl"
BACKUP_DIR="/var/backups/ovl-5vpl/$(date -u +%Y%m%dT%H%M%SZ)"
WORK_DIR="$(mktemp -d /tmp/5vpl.XXXXXX)"
trap 'rm -rf "$WORK_DIR"' EXIT
exec > >(tee -a "$LOG") 2>&1

RED=$'\033[0;31m'; GRN=$'\033[0;32m'; YLW=$'\033[1;33m'; CYN=$'\033[0;36m'; NC=$'\033[0m'
say(){ printf '%s\n' "$*"; }
die(){ printf '%sERROR:%s %s\n' "$RED" "$NC" "$*" >&2; exit 1; }
ok(){ printf '%sOK:%s %s\n' "$GRN" "$NC" "$*"; }
warn(){ printf '%sWARNING:%s %s\n' "$YLW" "$NC" "$*"; }
need(){ command -v "$1" >/dev/null 2>&1 || die "Required command not found: $1"; }
ask(){ local __v="$1" prompt="$2" def="${3:-}" val; if [[ -n "$def" ]]; then read -r -p "$prompt [$def]: " val; val="${val:-$def}"; else read -r -p "$prompt: " val; fi; printf -v "$__v" '%s' "$val"; }
ask_secret(){ local __v="$1" prompt="$2" val; read -r -s -p "$prompt: " val; echo; [[ -n "$val" ]] || die "An empty value is not allowed."; printf -v "$__v" '%s' "$val"; }
valid_ip(){ python3 - "$1" <<'PY'
import ipaddress,sys
try: ipaddress.ip_address(sys.argv[1]); print("yes")
except Exception: print("no")
PY
}
valid_cidr(){ python3 - "$1" <<'PY'
import ipaddress,sys
try:
 n=ipaddress.ip_network(sys.argv[1],strict=True)
 print("yes" if n.version==4 else "no")
except Exception: print("no")
PY
}
valid_port(){ [[ "$1" =~ ^[0-9]+$ ]] && ((10#$1>=1 && 10#$1<=65535)); }
first_host(){ python3 - "$1" <<'PYIP'
import ipaddress,sys
n=ipaddress.ip_network(sys.argv[1],strict=True)
print(n.network_address+1)
PYIP
}
backup_file(){
  local f="$1"
  [[ -e "$f" ]] || return 0
  mkdir -p "$BACKUP_DIR$(dirname "$f")"
  cp -a --parents "$f" "$BACKUP_DIR"
}
write_file(){
  local f="$1" mode="${2:-0644}" tmp
  mkdir -p "$(dirname "$f")"
  backup_file "$f"
  tmp="$(mktemp "$(dirname "$f")/.5vpl.XXXXXX")"
  cat >"$tmp"
  chmod "$mode" "$tmp"
  chown root:root "$tmp"
  mv -f "$tmp" "$f"
}
confirm(){ local x; read -r -p "$1 [y/N]: " x; [[ "$x" == y || "$x" == Y || "$x" == yes || "$x" == YES ]]; }

[[ $EUID -eq 0 ]] || die "This script must be run as root."
[[ -r /etc/os-release ]] || die "Unable to identify the operating system."
. /etc/os-release
[[ "${ID:-}" == ubuntu ]] || die "Only Ubuntu is supported."
case "${VERSION_ID:-}" in 22.04|24.04) ;; *) die "Supported Ubuntu versions are Ubuntu 22.04 and 24.04.";; esac
for c in bash python3 systemctl ip ss awk sed grep; do need "$c"; done

cat <<'BANNER'
=========================================================
 OVL | 5VPL VPN NODE INSTALLER
 OpenVPN | WireGuard | Cisco AnyConnect (ocserv)
 L2TP/IPsec | IKEv2
=========================================================
This script configures an OVL VPN node and can preserve a pre-existing OpenVPN instance.
It never configures GER2 or OpenGate. Existing VPN keys, certificates and hooks are preserved.
System settings and network routes are checked before making changes.
BANNER
say "Script version: $SCRIPT_VERSION | Contract: $CONTRACT_VERSION"
say "Log: $LOG"

# Inputs
ask NODE_HOSTNAME "Server hostname" "$(hostname -s)"
[[ "$NODE_HOSTNAME" =~ ^[A-Za-z0-9][A-Za-z0-9.-]{0,62}$ ]] || die "Invalid hostname."
ask SERVER_ID "Server ID registered in OpenGate" "$NODE_HOSTNAME"
[[ "$SERVER_ID" =~ ^[A-Za-z0-9_.-]{1,64}$ ]] || die "Invalid server ID."
ask PUBLIC_IP "Public IPv4 address of this server" "$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src"){print $(i+1);exit}}')"
[[ "$(valid_ip "$PUBLIC_IP")" == yes ]] || die "Enter a valid public IPv4 address."
ask DOMAIN "Public VPN domain for OCserv and IKEv2 certificates"
[[ "$DOMAIN" =~ ^[A-Za-z0-9][A-Za-z0-9.-]{1,252}[A-Za-z0-9]$ ]] || die "Invalid domain name."
ask LE_EMAIL "Let's Encrypt contact email (optional)" ""
ask RADIUS_IP "RADIUS/OpenGate server IPv4 address"
[[ "$(valid_ip "$RADIUS_IP")" == yes ]] || die "Enter a valid OpenGate IPv4 address."
ask RADIUS_AUTH_PORT "RADIUS authentication port" "1817"
ask RADIUS_ACCT_PORT "OCserv RADIUS accounting port" "1818"
ask L2TP_RADIUS_AUTH_PORT "L2TP RADIUS authentication port" "1814"
ask L2TP_RADIUS_ACCT_PORT "L2TP RADIUS accounting port" "1815"
ask IKE_RADIUS_AUTH_PORT "IKEv2 RADIUS authentication port" "1816"
ask IKE_RADIUS_ACCT_PORT "IKEv2 RADIUS accounting port" "1813"
for rp in "$RADIUS_AUTH_PORT" "$RADIUS_ACCT_PORT" "$L2TP_RADIUS_AUTH_PORT" "$L2TP_RADIUS_ACCT_PORT" "$IKE_RADIUS_AUTH_PORT" "$IKE_RADIUS_ACCT_PORT"; do
  valid_port "$rp" || die "Invalid RADIUS port: $rp"
done
if [[ -s /etc/ovl/radius.secret ]]; then
  RADIUS_SECRET="$(< /etc/ovl/radius.secret)"
  [[ "$RADIUS_SECRET" =~ ^[A-Za-z0-9._-]{16,128}$ ]] || die "Existing /etc/ovl/radius.secret has an invalid format."
else
  ask_secret RADIUS_SECRET "RADIUS shared secret (the same value registered for this NAS in OpenGate)"
fi
[[ "$RADIUS_SECRET" =~ ^[A-Za-z0-9._-]{16,128}$ ]] || die "RADIUS shared secret must be 16-128 safe characters."
ask OC_NAS_ID "OCserv NAS-Identifier registered in OpenGate" "ovl-${NODE_HOSTNAME}-ocserv"
ask L2TP_NAS_ID "L2TP NAS-Identifier registered in OpenGate" "${NODE_HOSTNAME}-l2tp"
ask IKE_NAS_ID "IKEv2 NAS-Identifier registered in OpenGate" "ovl-${NODE_HOSTNAME}-ikev2"
for nas in "$OC_NAS_ID" "$L2TP_NAS_ID" "$IKE_NAS_ID"; do
  [[ "$nas" =~ ^[A-Za-z0-9_.:-]{1,64}$ ]] || die "Invalid protocol NAS-Identifier."
done
if [[ -s /etc/ovl/ocserv-control.key ]]; then
  OC_CONTROL_KEY="$(< /etc/ovl/ocserv-control.key)"
else
  ask_secret OC_CONTROL_KEY "OCserv control HMAC key (must match the OpenGate key)"
fi
[[ "$OC_CONTROL_KEY" =~ ^[[:graph:]]{32,128}$ ]] || die "OCserv control key format is invalid."

ask AUTH_API "Full Auth API URL (for example: http://IP:7081/authapi)"
ask STATUS_API "Full Status API URL (for example: http://IP:7080/getstatusapi)"
ask WG_API "Full WireGuard API URL (for example: https://IP:7443/)"
if [[ -s /etc/ovl/wg-api.token ]]; then
  WG_API_TOKEN="$(< /etc/ovl/wg-api.token)"
else
  ask_secret WG_API_TOKEN "Bearer token for the WireGuard API"
fi
ask WG_CA_FILE "CA file path for WireGuard API TLS (empty = system CA store)" "/etc/ovl/wg-api-ca.crt"
[[ "$WG_API_TOKEN" =~ ^[[:graph:]]{32,256}$ ]] || die "WireGuard API token format is invalid."
[[ "$WG_API" =~ ^https://[^[:space:]]+$ ]] || die "WireGuard API URL must use HTTPS."
if [[ -n "$WG_CA_FILE" && ! -s "$WG_CA_FILE" ]]; then die "WireGuard API CA file does not exist: $WG_CA_FILE"; fi

# Protocol pools: independent /24 networks, editable by operator.
OPENVPN_NET="10.1.0.0/24"
WG_NET="10.2.0.0/24"
OC_NET="10.3.0.0/24"
L2TP_NET="10.4.0.0/24"
IKE_NET="10.5.0.0/24"
ask OPENVPN_NET "OpenVPN subnet" "$OPENVPN_NET"
ask WG_NET "WireGuard subnet" "$WG_NET"
ask OC_NET "OCserv subnet" "$OC_NET"
ask L2TP_NET "L2TP subnet" "$L2TP_NET"
ask IKE_NET "IKEv2 subnet" "$IKE_NET"
for n in "$OPENVPN_NET" "$WG_NET" "$OC_NET" "$L2TP_NET" "$IKE_NET"; do
  [[ "$(valid_cidr "$n")" == yes ]] || die "Invalid IPv4 subnet: $n"
  [[ "${n##*/}" == "24" ]] || die "All five protocol pools must use /24 in this installer: $n"
done
python3 - "$OPENVPN_NET" "$WG_NET" "$OC_NET" "$L2TP_NET" "$IKE_NET" <<'PY'
import ipaddress,sys
nets=[ipaddress.ip_network(x) for x in sys.argv[1:]]
for i,a in enumerate(nets):
 for b in nets[i+1:]:
  if a.overlaps(b): raise SystemExit(f"Overlapping subnets: {a} and {b}")
PY

ask OVPN_PORT "OpenVPN UDP port" "1194"
ask WG_PORT "WireGuard UDP port" "51820"
ask OC_TCP_PORT "OCserv TCP port" "80"
ask L2TP_PORT "L2TP UDP port" "1701"
for pnum in "$OVPN_PORT" "$WG_PORT" "$OC_TCP_PORT" "$L2TP_PORT"; do valid_port "$pnum" || die "Invalid port: $pnum"; done

say ""
say "Checking network route to RADIUS..."
if [[ "$RADIUS_IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  ip route get "$RADIUS_IP" || die "No network route to RADIUS; installation aborted."
  RADIUS_SOURCE="$(ip -4 route get "$RADIUS_IP" | awk '{for(i=1;i<=NF;i++) if($i=="src"){print $(i+1);exit}}')"
else
  getent ahostsv4 "$RADIUS_IP" >/dev/null || die "RADIUS hostname could not be resolved."
  RADIUS_SOURCE="$(ip -4 route get "$(getent ahostsv4 "$RADIUS_IP" | awk 'NR==1{print $1}')" | awk '{for(i=1;i<=NF;i++) if($i=="src"){print $(i+1);exit}}')"
fi
[[ -n "$RADIUS_SOURCE" ]] || die "Could not determine the RADIUS source address."
say "Actual source IP of outgoing RADIUS packets: $RADIUS_SOURCE"
say "RADIUS packets will originate from $RADIUS_SOURCE; this must match the OpenGate NAS client."
warn "Ping alone does not verify UDP/RADIUS connectivity; an Access-Request test is required after installation."

say ""
say "Proposed subnets:"
printf '  OpenVPN : %s\n  WireGuard: %s\n  OCserv   : %s\n  L2TP     : %s\n  IKEv2    : %s\n' "$OPENVPN_NET" "$WG_NET" "$OC_NET" "$L2TP_NET" "$IKE_NET"
warn "The five /24 networks must be unique; resolve any overlap with existing routes or LANs before installation."
for n in "$OPENVPN_NET" "$WG_NET" "$OC_NET" "$L2TP_NET" "$IKE_NET"; do
  if ip route show | grep -Fq "${n%/*}"; then
    if [[ "$n" == "$OPENVPN_NET" ]] && { systemctl cat openvpn@server.service >/dev/null 2>&1 || systemctl cat openvpn-server@server.service >/dev/null 2>&1; }; then
      say "Existing OpenVPN route for $n detected; it will be preserved."
    elif [[ "$n" == "$WG_NET" ]] && ip route show "$n" 2>/dev/null | grep -q 'dev wg0'; then
      say "Existing WireGuard route for $n detected; it will be preserved."
    else
      warn "Possible route overlap for $n; manual review is required."
    fi
  fi
done

cat <<'NOTE'
OpenGate prerequisites (the node installer does not modify OpenGate):
- Register the node's actual RADIUS source IP with the same shared secret.
- Provide L2TP auth/accounting on 1814/1815, IKEv2 auth/accounting on 1816/1813,
  and OCserv auth/accounting on 1817/1818.
- Route the protocol NAS-Identifier values to the matching server record.
- Authorize the node public IP for the WireGuard API and map its source IP to its server ID.
- The OpenGate accounting backend must support per-server NAS-Identifier routing.
Existing OpenVPN configurations are detected and preserved; the active pool must match.
NOTE
confirm "Do you confirm these values and want to begin package installation and service configuration?" || die "Cancelled; no changes were made."

# Store private configuration.
install -d -m 0700 "$STATE_DIR"
backup_file "$STATE_DIR/5vpl.conf"
backup_file "$STATE_DIR/runtime.env"
backup_file "$STATE_DIR/install-manifest.txt"
backup_file /etc/ovl/radius.secret
backup_file /etc/ovl/ocserv-control.key
backup_file /etc/ovl/wg-api.token
{
  printf 'CONTRACT_VERSION=%q\n' "$CONTRACT_VERSION"
  printf 'NODE_HOSTNAME=%q\nSERVER_ID=%q\nPUBLIC_IP=%q\nDOMAIN=%q\nLE_EMAIL=%q\n' "$NODE_HOSTNAME" "$SERVER_ID" "$PUBLIC_IP" "$DOMAIN" "$LE_EMAIL"
  printf 'RADIUS_IP=%q\nRADIUS_AUTH_PORT=%q\nRADIUS_ACCT_PORT=%q\nL2TP_RADIUS_AUTH_PORT=%q\nL2TP_RADIUS_ACCT_PORT=%q\nIKE_RADIUS_AUTH_PORT=%q\nIKE_RADIUS_ACCT_PORT=%q\nRADIUS_SECRET=%q\nOC_NAS_ID=%q\nL2TP_NAS_ID=%q\nIKE_NAS_ID=%q\nRADIUS_SOURCE=%q\n' "$RADIUS_IP" "$RADIUS_AUTH_PORT" "$RADIUS_ACCT_PORT" "$L2TP_RADIUS_AUTH_PORT" "$L2TP_RADIUS_ACCT_PORT" "$IKE_RADIUS_AUTH_PORT" "$IKE_RADIUS_ACCT_PORT" "$RADIUS_SECRET" "$OC_NAS_ID" "$L2TP_NAS_ID" "$IKE_NAS_ID" "$RADIUS_SOURCE" 
  printf 'AUTH_API=%q\nSTATUS_API=%q\nWG_API=%q\nWG_API_TOKEN=%q\nWG_CA_FILE=%q\n' "$AUTH_API" "$STATUS_API" "$WG_API" "$WG_API_TOKEN" "$WG_CA_FILE"
  printf 'OPENVPN_NET=%q\nWG_NET=%q\nOC_NET=%q\nL2TP_NET=%q\nIKE_NET=%q\n' "$OPENVPN_NET" "$WG_NET" "$OC_NET" "$L2TP_NET" "$IKE_NET"
  printf 'OVPN_PORT=%q\nWG_PORT=%q\nOC_TCP_PORT=%q\nL2TP_PORT=%q\n' "$OVPN_PORT" "$WG_PORT" "$OC_TCP_PORT" "$L2TP_PORT"
} > "$STATE_DIR/5vpl.conf"
chmod 0600 "$STATE_DIR/5vpl.conf"
printf '%s' "$RADIUS_SECRET" > /etc/ovl/radius.secret
chmod 0600 /etc/ovl/radius.secret
printf '%s' "$OC_CONTROL_KEY" > "$STATE_DIR/ocserv-control.key"
chmod 0600 "$STATE_DIR/ocserv-control.key"
chmod 0600 /etc/ovl/ocserv-control.key
unset OC_CONTROL_KEY

# Prevent apt from prompting.
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends \
  ca-certificates curl jq python3 iproute2 iptables nftables \
  openvpn easy-rsa wireguard wireguard-tools \
  ocserv libradcli4 freeradius-utils certbot \
  strongswan strongswan-pki libcharon-extra-plugins \
  libcharon-extauth-plugins libstrongswan-standard-plugins \
  xl2tpd ppp

# Obtain one domain certificate for OCserv and IKEv2. Port 80 must be externally reachable.
if [[ ! -s "/etc/letsencrypt/live/$DOMAIN/fullchain.pem" || ! -s "/etc/letsencrypt/live/$DOMAIN/privkey.pem" ]]; then
  if ss -lntH '( sport = :80 )' | grep -q .; then
    die "TCP/80 is occupied; stop the current listener before requesting the OCserv TLS certificate."
  fi
  if [[ -n "$LE_EMAIL" ]]; then
    certbot certonly --standalone --non-interactive --agree-tos --key-type rsa -m "$LE_EMAIL" -d "$DOMAIN"
  else
    certbot certonly --standalone --non-interactive --agree-tos --key-type rsa --register-unsafely-without-email -d "$DOMAIN"
  fi
fi
[[ -s "/etc/letsencrypt/live/$DOMAIN/fullchain.pem" && -s "/etc/letsencrypt/live/$DOMAIN/privkey.pem" ]] || die "TLS certificate issuance failed; OCserv and IKEv2 setup aborted."
install -d -m 0755 /etc/letsencrypt/renewal-hooks/pre /etc/letsencrypt/renewal-hooks/post
cat > /etc/letsencrypt/renewal-hooks/pre/ovl-stop-ocserv <<'HOOK'
#!/bin/sh
systemctl stop ocserv.service 2>/dev/null || true
HOOK
cat > /etc/letsencrypt/renewal-hooks/post/ovl-start-ocserv <<'HOOK'
#!/bin/sh
systemctl start ocserv.service 2>/dev/null || true
ipsec rereadall 2>/dev/null || true
HOOK
chmod 0750 /etc/letsencrypt/renewal-hooks/pre/ovl-stop-ocserv /etc/letsencrypt/renewal-hooks/post/ovl-start-ocserv

# RADIUS client configuration for radcli (OCserv).
install -d -m 0755 /etc/radcli
backup_file /etc/radcli/ocserv.conf
backup_file /etc/radcli/servers
# Keep the secret only in root-readable file.
cat > /etc/radcli/ocserv.conf <<EOF
# OVL generated; contract $CONTRACT_VERSION
authserver $RADIUS_IP:$RADIUS_AUTH_PORT
acctserver $RADIUS_IP:$RADIUS_ACCT_PORT
servers /etc/radcli/servers
dictionary /etc/radcli/dictionary
nas-identifier $OC_NAS_ID
bindaddr $RADIUS_SOURCE
radius_timeout 5
radius_retries 3
EOF
chmod 0600 /etc/radcli/ocserv.conf
cat > /etc/radcli/servers <<EOF
$RADIUS_IP $RADIUS_SECRET
EOF
chmod 0600 /etc/radcli/servers

# Common environment consumed by generated hooks.
backup_file "$STATE_DIR/runtime.env"
cat > "$STATE_DIR/runtime.env" <<EOF
OVL_NODE_HOSTNAME=$NODE_HOSTNAME
OVL_SERVER_ID=$SERVER_ID
OVL_PUBLIC_IP=$PUBLIC_IP
OVL_RADIUS_IP=$RADIUS_IP
OVL_RADIUS_AUTH_PORT=$RADIUS_AUTH_PORT
OVL_RADIUS_ACCT_PORT=$RADIUS_ACCT_PORT
OVL_RADIUS_SOURCE=$RADIUS_SOURCE
OVL_AUTH_API=$AUTH_API
OVL_STATUS_API=$STATUS_API
OVL_WG_API=$WG_API
OVL_WG_CA_FILE=$WG_CA_FILE
OVL_OPENVPN_NET=$OPENVPN_NET
OVL_WG_NET=$WG_NET
OVL_OC_NET=$OC_NET
OVL_L2TP_NET=$L2TP_NET
OVL_IKE_NET=$IKE_NET
OVL_OVPN_PORT=$OVPN_PORT
OVL_WG_PORT=$WG_PORT
OVL_OC_TCP_PORT=$OC_TCP_PORT
OVL_L2TP_PORT=$L2TP_PORT
EOF
chmod 0600 "$STATE_DIR/runtime.env"

# Helper for OpenVPN API hooks. Uses Python JSON encoding, no shell JSON interpolation.
install -d -m 0755 /etc/openvpn/server
backup_file /usr/local/sbin/ovl-openvpn-auth
backup_file /usr/local/sbin/ovl-openvpn-status
cat > /usr/local/sbin/ovl-openvpn-auth <<'PY'
#!/usr/bin/env python3
import json,os,sys,urllib.request,urllib.error
sys.path.insert(0,"/etc/ovl")
from ovl_runtime import load
c=load()
u=os.environ.get("username",""); p=os.environ.get("password","")
if not u or not p: sys.exit(1)
body=json.dumps({"username":u,"password":p,"rule":"ovs_auth_user_pass"}).encode()
req=urllib.request.Request(c["AUTH_API"],data=body,headers={"Content-Type":"application/json"},method="POST")
try:
 with urllib.request.urlopen(req,timeout=12) as r:
  data=r.read(4096).decode("utf-8","replace")
 if "success" in data.lower(): sys.exit(0)
except Exception: pass
sys.exit(1)
PY
cat > /usr/local/sbin/ovl-openvpn-status <<'PY'
#!/usr/bin/env python3
import json,os,sys,urllib.request
sys.path.insert(0,"/etc/ovl")
from ovl_runtime import load
c=load()
event=sys.argv[1] if len(sys.argv)>1 else ""
env=os.environ
if event=="up":
 payload={"profile_name":env.get("common_name",""),"server":c["SERVER_ID"],"ip":env.get("ifconfig_pool_remote_ip",""),"rule":"up_client_radius"}
elif event=="down":
 payload={"profile_name":env.get("common_name",""),"server":c["SERVER_ID"],"ip":env.get("ifconfig_pool_remote_ip",""),"br":int(env.get("bytes_received","0") or 0),"bs":int(env.get("bytes_sent","0") or 0),"rule":"down_client"}
else: sys.exit(2)
req=urllib.request.Request(c["STATUS_API"],data=json.dumps(payload).encode(),headers={"Content-Type":"application/json"},method="POST")
try:
 with urllib.request.urlopen(req,timeout=10) as r:
  if "success" not in r.read(4096).decode("utf-8","replace").lower(): sys.exit(1)
except Exception: sys.exit(1)
PY
cat > /etc/ovl/ovl_runtime.py <<'PY'
import shlex
def load():
 d={}
 with open("/etc/ovl/5vpl.conf") as f:
  for line in f:
   if "=" in line:
    k,v=line.rstrip("\n").split("=",1)
    d[k]=shlex.split(v)[0] if shlex.split(v) else ""
 return d
PY
chmod 0755 /usr/local/sbin/ovl-openvpn-auth /usr/local/sbin/ovl-openvpn-status
chmod 0644 /etc/ovl/ovl_runtime.py

# OpenVPN: preserve an existing PKI and config; generate only on a fresh node.
OPENVPN_EXISTING=0
if [[ -s /etc/openvpn/server.conf ]] && systemctl cat openvpn@server.service >/dev/null 2>&1; then
  OPENVPN_EXISTING=1
  say "Detected legacy OpenVPN instance: /etc/openvpn/server.conf (openvpn@server.service)."
  say "Its PKI, certificates, hooks, port and service will be preserved."
elif [[ -s /etc/openvpn/server/server.conf ]] && systemctl cat openvpn-server@server.service >/dev/null 2>&1; then
  OPENVPN_EXISTING=1
  say "Detected modern OpenVPN instance; its configuration and PKI will be preserved."
fi
if [[ "$OPENVPN_EXISTING" -eq 1 ]]; then
  OVPN_ACTIVE_CONFIG="/etc/openvpn/server.conf"
  [[ -s "$OVPN_ACTIVE_CONFIG" ]] || OVPN_ACTIVE_CONFIG="/etc/openvpn/server/server.conf"
  python3 - "$OPENVPN_NET" "$OVPN_ACTIVE_CONFIG" <<'PYPOOL'
import ipaddress,re,sys
expected=ipaddress.ip_network(sys.argv[1],strict=True)
text=open(sys.argv[2],encoding="utf-8").read()
match=re.search(r"^server\s+(\S+)\s+(\S+)",text,re.M)
if not match:
    raise SystemExit("Existing OpenVPN server directive not found; refusing to alter active OpenVPN.")
actual=ipaddress.ip_network(match.group(1)+"/"+str(ipaddress.IPv4Network("0.0.0.0/"+match.group(2)).prefixlen),strict=True)
if actual != expected:
    raise SystemExit("Existing OpenVPN pool differs from requested pool; refusing automatic change.")
print("Existing OpenVPN pool matches requested network:",actual)
PYPOOL
fi
if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
  install -d -m 0755 /etc/openvpn/server
  install -d -m 0700 /etc/openvpn/server/pki
  if [[ ! -x /usr/share/easy-rsa/easyrsa ]]; then
    [[ -x /usr/share/easy-rsa/easyrsa ]] || die "easy-rsa binary missing."
  fi
  cp -a /usr/share/easy-rsa/* /etc/openvpn/server/pki/
  cd /etc/openvpn/server/pki
  ./easyrsa --batch init-pki
  ./easyrsa --batch build-ca nopass
  ./easyrsa --batch build-server-full server nopass
  ./easyrsa gen-crl
  cp pki/ca.crt /etc/openvpn/server/ca.crt
  cp pki/issued/server.crt /etc/openvpn/server/server.crt
  cp pki/private/server.key /etc/openvpn/server/server.key
  cp pki/crl.pem /etc/openvpn/server/crl.pem
  chmod 0600 /etc/openvpn/server/server.key
  cat > /etc/openvpn/server/server.conf <<EOF
port $OVPN_PORT
proto udp
dev tun
topology subnet
server ${OPENVPN_NET%/*} 255.255.255.0
keepalive 10 60
persist-key
persist-tun
user nobody
group nogroup
verb 3
status /var/log/openvpn/status.log 10
log-append /var/log/openvpn/openvpn.log
ca /etc/openvpn/server/ca.crt
cert /etc/openvpn/server/server.crt
key /etc/openvpn/server/server.key
crl-verify /etc/openvpn/server/crl.pem
dh none
tls-crypt /etc/openvpn/server/tls-crypt.key
auth-user-pass-verify /usr/local/sbin/ovl-openvpn-auth via-env
script-security 2
client-cert-not-required
username-as-common-name
verify-client-cert none
duplicate-cn
max-clients 500
status-version 3
client-connect "/usr/local/sbin/ovl-openvpn-status up"
client-disconnect "/usr/local/sbin/ovl-openvpn-status down"
EOF
  openvpn --genkey secret /etc/openvpn/server/tls-crypt.key
  chmod 0600 /etc/openvpn/server/tls-crypt.key
else
  warn "An OpenVPN configuration already exists; it was not overwritten to avoid breaking existing clients."
fi

# WireGuard: key generation and interface. Central peer synchronization is a separate API contract.
install -d -m 0700 /etc/wireguard
if [[ ! -s /etc/wireguard/server.key ]]; then
  wg genkey > /etc/wireguard/server.key
  chmod 0600 /etc/wireguard/server.key
  wg pubkey < /etc/wireguard/server.key > /etc/wireguard/server.pub
fi
if [[ ! -s /etc/wireguard/wg0.conf ]] || grep -q '^# OVL generated' /etc/wireguard/wg0.conf 2>/dev/null; then
  backup_file /etc/wireguard/wg0.conf
  WG_PRIV="$(cat /etc/wireguard/server.key)"
  cat > /etc/wireguard/wg0.conf <<EOF
# OVL generated; contract $CONTRACT_VERSION
[Interface]
Address = $(first_host "$WG_NET")/24
ListenPort = $WG_PORT
PrivateKey = $WG_PRIV
SaveConfig = false
EOF
  unset WG_PRIV
  chmod 0600 /etc/wireguard/wg0.conf
else
  warn "wg0.conf already exists; it was not overwritten."
fi

# OCserv: RADIUS auth/accounting.
if [[ ! -s /etc/ocserv/ocserv.conf ]] || grep -q '^# OVL generated' /etc/ocserv/ocserv.conf 2>/dev/null || grep -q '^auth = "plain\[passwd=/etc/ocserv/passwd\]"' /etc/ocserv/ocserv.conf 2>/dev/null; then
  backup_file /etc/ocserv/ocserv.conf
  install -d -m 0755 /etc/ocserv
  cat > /etc/ocserv/ocserv.conf <<EOF
# OVL generated; contract $CONTRACT_VERSION
auth = "radius[config=/etc/radcli/ocserv.conf,groupconfig=true,nas-identifier=$OC_NAS_ID]"
acct = "radius[config=/etc/radcli/ocserv.conf]"
tcp-port = $OC_TCP_PORT
udp-port = 0
listen-host = $PUBLIC_IP
server-cert = /etc/letsencrypt/live/$DOMAIN/fullchain.pem
server-key = /etc/letsencrypt/live/$DOMAIN/privkey.pem
device = vpns
ipv4-network = ${OC_NET%/*}
ipv4-netmask = 255.255.255.0
isolate-workers = true
max-clients = 256
max-same-clients = 16
rate-limit-ms = 100
stats-report-time = 30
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
dns = 1.0.0.1
dns = 1.1.1.1
route = default
tunnel-all-dns = true
ping-leases = false
predictable-ips = true
log-level = 2
EOF
else
  warn "ocserv.conf already exists; it was not overwritten."
fi

# strongSwan: preserve separate IKEv1/L2TP and IKEv2 profiles.
if [[ ! -s /etc/ipsec.conf ]] || grep -q '^# OVL generated' /etc/ipsec.conf 2>/dev/null || ! grep -q '^conn[[:space:]]' /etc/ipsec.conf 2>/dev/null; then
backup_file /etc/ipsec.conf
cat > /etc/ipsec.conf <<EOF
# OVL generated; contract $CONTRACT_VERSION
config setup
    uniqueids=no

conn ovl-l2tp-psk
    keyexchange=ikev1
    authby=secret
    type=transport
    left=%defaultroute
    leftid=$PUBLIC_IP
    leftprotoport=17/1701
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
    leftcert=/etc/letsencrypt/live/$DOMAIN/fullchain.pem
    leftsendcert=always
    leftsubnet=0.0.0.0/0
    right=%any
    rightauth=eap-radius
    eap_identity=%identity
    rightsourceip=${IKE_NET%/*}/24
    rightdns=1.1.1.1,8.8.8.8
    ike=aes256gcm16-prfsha384-ecp384,aes128gcm16-prfsha256-ecp256!
    esp=aes256gcm16-ecp384,aes128gcm16-ecp256!
    dpddelay=30s
    dpdaction=clear
    rekey=no
    fragmentation=yes
    forceencaps=yes
    mobike=yes
EOF
fi
# Keep existing secrets; add the certificate key and the L2TP PSK without replacing other entries.
backup_file /etc/ipsec.secrets
touch /etc/ipsec.secrets
chmod 0600 /etc/ipsec.secrets
if ! grep -Fq "/etc/letsencrypt/live/$DOMAIN/privkey.pem" /etc/ipsec.secrets; then
  printf ': RSA /etc/letsencrypt/live/%s/privkey.pem\n' "$DOMAIN" >> /etc/ipsec.secrets
fi
if [[ -s /etc/ovl/l2tp.psk ]]; then
  L2TP_PSK="$(tr -d '\r\n' < /etc/ovl/l2tp.psk)"
  [[ "$L2TP_PSK" =~ ^[A-Za-z0-9._-]{5,128}$ ]] || die "L2TP PSK must be 5-128 characters (letters, digits, dot, underscore or hyphen)."
  TMP_IPSEC_SECRETS="$(mktemp)"
  awk '!/^:[[:space:]]+PSK[[:space:]]/' /etc/ipsec.secrets > "$TMP_IPSEC_SECRETS"
  printf ': PSK "%s"\n' "$L2TP_PSK" >> "$TMP_IPSEC_SECRETS"
  install -m 0600 "$TMP_IPSEC_SECRETS" /etc/ipsec.secrets
  rm -f "$TMP_IPSEC_SECRETS"
elif ! grep -q '^: PSK ' /etc/ipsec.secrets; then
  ask_secret L2TP_PSK "IPsec pre-shared key for L2TP (PSK)"
  [[ "$L2TP_PSK" =~ ^[A-Za-z0-9._-]{5,128}$ ]] || die "L2TP PSK must be 5-128 characters (letters, digits, dot, underscore or hyphen)."
  install -d -m 0700 /etc/ovl
  printf '%s' "$L2TP_PSK" > /etc/ovl/l2tp.psk
  chmod 0600 /etc/ovl/l2tp.psk
  printf ': PSK "%s"\n' "$L2TP_PSK" >> /etc/ipsec.secrets
fi
unset L2TP_PSK

# Allow strongSwan's AppArmor profile to read this node's Let's Encrypt private key.
APPARMOR_LOCAL="/etc/apparmor.d/local/usr.lib.ipsec.charon"
install -d -m 0755 /etc/apparmor.d/local
backup_file "$APPARMOR_LOCAL"
touch "$APPARMOR_LOCAL"
APPARMOR_RULE="/etc/letsencrypt/archive/$DOMAIN/privkey*.pem r,"
grep -Fqx "$APPARMOR_RULE" "$APPARMOR_LOCAL" || printf '%s\n' "$APPARMOR_RULE" >> "$APPARMOR_LOCAL"
if command -v apparmor_parser >/dev/null 2>&1; then
  apparmor_parser -r /etc/apparmor.d/usr.lib.ipsec.charon
fi

# strongSwan EAP-RADIUS authentication and interim accounting.
install -d -m 0755 /etc/strongswan.d/charon
backup_file /etc/strongswan.d/charon/eap-radius.conf
cat > /etc/strongswan.d/charon/eap-radius.conf <<EOF
eap-radius {
    load = yes
    accounting = yes
    accounting_interval = 30s
    accounting_close_on_timeout = no
    accounting_requires_vip = yes
    servers {
        opengate {
            address = $RADIUS_IP
            auth_port = $IKE_RADIUS_AUTH_PORT
            acct_port = $IKE_RADIUS_ACCT_PORT
            secret = $RADIUS_SECRET
            nas_identifier = $IKE_NAS_ID
        }
    }
}
EOF
chmod 0600 /etc/strongswan.d/charon/eap-radius.conf

install -d -m 0755 /etc/ppp
if [[ ! -s /etc/xl2tpd/xl2tpd.conf ]] || grep -Eq '^(#|;) OVL generated' /etc/xl2tpd/xl2tpd.conf 2>/dev/null || ! grep -Eq '^[[:space:]]*\[lns[[:space:]]+default\]' /etc/xl2tpd/xl2tpd.conf 2>/dev/null; then
  backup_file /etc/xl2tpd/xl2tpd.conf
  cat > /etc/xl2tpd/xl2tpd.conf <<EOF
[global]
; OVL generated; contract $CONTRACT_VERSION
port = $L2TP_PORT
[lns default]
ip range = $(python3 - "$L2TP_NET" <<'PYNET'
import ipaddress,sys
n=ipaddress.ip_network(sys.argv[1])
print(f"{n.network_address+10}-{n.broadcast_address-1}")
PYNET
)
local ip = $(first_host "$L2TP_NET")
require authentication = yes
name = $L2TP_NAS_ID
ppp debug = no
pppoptfile = /etc/ppp/options.xl2tpd
length bit = yes
require chap = no
refuse pap = no
refuse chap = no
EOF
fi
if [[ ! -s /etc/ppp/options.xl2tpd ]] || grep -q '^# OVL generated' /etc/ppp/options.xl2tpd 2>/dev/null; then
  backup_file /etc/ppp/options.xl2tpd
  cat > /etc/ppp/options.xl2tpd <<EOF
# OVL generated; contract $CONTRACT_VERSION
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
ms-dns 1.1.1.1
ms-dns 9.9.9.9
connect-delay 5000
nodefaultroute
mtu 1450
mru 1450
EOF
fi
# PPP radius client (radiusclient-ng compatible layout)
install -d -m 0755 /etc/radiusclient
backup_file /etc/radiusclient/port-id-map
touch /etc/radiusclient/port-id-map
chmod 0644 /etc/radiusclient/port-id-map
backup_file /etc/radiusclient/dictionary.ovl
cat > /etc/radiusclient/dictionary.ovl <<'DICT'
# OVL L2TP RADIUS dictionary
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
DICT
backup_file /etc/radiusclient/radiusclient.conf
cat > /etc/radiusclient/radiusclient.conf <<EOF
authserver 127.0.0.1:1814
acctserver 127.0.0.1:1815
servers /etc/radiusclient/servers
dictionary /etc/radiusclient/dictionary.ovl
login_tries 4
login_timeout 60
nologin /etc/nologin
issue /etc/issue
seqfile /var/run/radius.seq
radius_timeout 5
radius_retries 3
mapfile /etc/radiusclient/port-id-map
bindaddr 127.0.0.1
EOF
backup_file /etc/radiusclient/servers
cat > /etc/radiusclient/servers <<EOF
$RADIUS_IP $RADIUS_SECRET
127.0.0.1 $RADIUS_SECRET
EOF
chmod 0600 /etc/radiusclient/radiusclient.conf /etc/radiusclient/servers

# Local L2TP RADIUS proxy: auth adds Message-Authenticator; accounting is forwarded unchanged.
backup_file /usr/local/lib/ovl/l2tp-radius-ma-proxy.py
backup_file /etc/ovl/l2tp-radius-proxy.env
backup_file /etc/systemd/system/ovl-l2tp-radius-ma-proxy.service
install -d -m 0755 /usr/local/lib/ovl
cat > /etc/ovl/l2tp-radius-proxy.env <<EOF
UPSTREAM_IP=$RADIUS_IP
AUTH_PORT=$L2TP_RADIUS_AUTH_PORT
ACCT_PORT=$L2TP_RADIUS_ACCT_PORT
EOF
chmod 0600 /etc/ovl/l2tp-radius-proxy.env
cat > /usr/local/lib/ovl/l2tp-radius-ma-proxy.py <<'PYPROXY'
#!/usr/bin/python3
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
            up.sendto(outgoing, (UPSTREAM_IP, upstream_port))
            response, _ = up.recvfrom(4096)
            if len(response) >= 20 and response[1] == data[1]:
                listener_socket.sendto(response, peer)
        except (OSError, socket.timeout):
            pass

def listener(port, upstream_port, is_auth):
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.bind((LISTEN_IP, port))
    while True:
        data, peer = s.recvfrom(4096)
        threading.Thread(target=handle, args=(data, peer, upstream_port, is_auth, s), daemon=True).start()

def main():
    threading.Thread(target=listener, args=(1814, AUTH_PORT, True), daemon=True).start()
    listener(1815, ACCT_PORT, False)

if __name__ == '__main__':
    main()
PYPROXY
chmod 0750 /usr/local/lib/ovl/l2tp-radius-ma-proxy.py
cat > /etc/systemd/system/ovl-l2tp-radius-ma-proxy.service <<'UNIT'
[Unit]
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
UNIT
chmod 0644 /etc/systemd/system/ovl-l2tp-radius-ma-proxy.service
systemctl daemon-reload
systemctl enable --now ovl-l2tp-radius-ma-proxy.service

# Firewall: add only protocol ports and enable forwarding; never flush existing rules.
sysctl_file="/etc/sysctl.d/90-ovl-vpn.conf"
backup_file "$sysctl_file"
cat > "$sysctl_file" <<'EOF'
net.ipv4.ip_forward=1
EOF
sysctl --system >/dev/null
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q '^Status: active'; then
  if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
    ufw allow "$OVPN_PORT/udp" || true
  else
    ufw allow 443/tcp || true
  fi
  ufw allow "$WG_PORT/udp" || true
  ufw allow "$OC_TCP_PORT/tcp" || true
  ufw allow "$L2TP_PORT/udp" || true
  ufw allow 500/udp || true
  ufw allow 4500/udp || true
fi

# Add isolated internet egress for WireGuard, OCserv, L2TP and IKEv2.
# Existing OpenVPN forwarding over GRE/TUN is deliberately untouched.
backup_file /usr/local/sbin/ovl-vpn-internet-nat.sh
backup_file /etc/systemd/system/ovl-vpn-internet-nat.service
cat > /usr/local/sbin/ovl-vpn-internet-nat.sh <<NAT
#!/bin/sh
set -eu
IPT=/usr/sbin/iptables
WAN="\$(ip -4 route show default | awk 'NR==1 {print \$5}')"
[ -n "\$WAN" ] || exit 1
for spec in "$WG_NET:OVL-WG" "$OC_NET:OVL-OCSERV" "$L2TP_NET:OVL-L2TP" "$IKE_NET:OVL-IKEV2"; do
  NET="\${spec%%:*}"
  TAG="\${spec#*:}"
  \$IPT -t nat -C POSTROUTING -s "\$NET" -o "\$WAN" -m comment --comment "\$TAG-internet" -j MASQUERADE 2>/dev/null || \\
    \$IPT -t nat -A POSTROUTING -s "\$NET" -o "\$WAN" -m comment --comment "\$TAG-internet" -j MASQUERADE
  \$IPT -C FORWARD -s "\$NET" -o "\$WAN" -m comment --comment "\$TAG-forward" -j ACCEPT 2>/dev/null || \\
    \$IPT -I FORWARD 1 -s "\$NET" -o "\$WAN" -m comment --comment "\$TAG-forward" -j ACCEPT
  \$IPT -C FORWARD -d "\$NET" -i "\$WAN" -m conntrack --ctstate RELATED,ESTABLISHED -m comment --comment "\$TAG-return" -j ACCEPT 2>/dev/null || \\
    \$IPT -I FORWARD 1 -d "\$NET" -i "\$WAN" -m conntrack --ctstate RELATED,ESTABLISHED -m comment --comment "\$TAG-return" -j ACCEPT
done
NAT
chmod 0750 /usr/local/sbin/ovl-vpn-internet-nat.sh
cat > /etc/systemd/system/ovl-vpn-internet-nat.service <<'EOF'
[Unit]
Description=OVL VPN protocol internet NAT rules
After=network-online.target
Wants=network-online.target
[Service]
Type=oneshot
ExecStart=/usr/local/sbin/ovl-vpn-internet-nat.sh
RemainAfterExit=yes
[Install]
WantedBy=multi-user.target
EOF

# Restricted OCserv disconnect API used by OpenGate quota enforcement.
backup_file /usr/local/sbin/ovl-ocserv-control.py
backup_file /etc/systemd/system/ovl-ocserv-control.service
cat > /usr/local/sbin/ovl-ocserv-control.py <<PY
#!/usr/bin/env python3
import hashlib,hmac,json,re,subprocess,time
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
KEY_PATH="/etc/ovl/ocserv-control.key"
ALLOWED_SOURCE="$RADIUS_IP"
HOST="$RADIUS_SOURCE"
PORT=1819
NONCES=set()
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
   NONCES.add(nonce)
   if len(NONCES)>2048: NONCES.clear()
   data=json.loads(body.decode("utf-8")); user=data.get("username","")
   if data.get("reason")!="quota" or not re.fullmatch(r"[A-Za-z0-9_.@+-]{1,128}",user):
    return self.respond(400,{"ok":False})
   result=subprocess.run(["/usr/bin/occtl","disconnect","user",user],capture_output=True,text=True,timeout=12)
   return self.respond(200 if result.returncode==0 else 409,{"ok":result.returncode==0,"result":(result.stdout+result.stderr)[-500:]})
  except Exception: return self.respond(500,{"ok":False})
 def log_message(self,fmt,*args): pass
ThreadingHTTPServer((HOST,PORT),Handler).serve_forever()
PY
chmod 0750 /usr/local/sbin/ovl-ocserv-control.py
cat > /etc/systemd/system/ovl-ocserv-control.service <<'EOF'
[Unit]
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
EOF

# systemd enablement: only enable services whose configs exist.
# L2TP session markers used by expiry/quota enforcement.
install -d -m 0755 /etc/ppp/ip-up.d /etc/ppp/ip-down.d
backup_file /etc/ppp/ip-up.d/ovl-l2tp-session
backup_file /etc/ppp/ip-down.d/ovl-l2tp-session
cat > /etc/ppp/ip-up.d/ovl-l2tp-session <<'HOOK'
#!/bin/sh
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
HOOK
cat > /etc/ppp/ip-down.d/ovl-l2tp-session <<'HOOK'
#!/bin/sh
set -eu
IFACE="${PPP_IFACE:-${1:-}}"
case "$IFACE" in ppp[0-9]*) ;; *) exit 0 ;; esac
rm -f "/run/ovl-l2tp-$IFACE.pid" "/run/ovl-l2tp-$IFACE.user"
HOOK
chmod 0750 /etc/ppp/ip-up.d/ovl-l2tp-session /etc/ppp/ip-down.d/ovl-l2tp-session

# IKEv2 and L2TP expiry/quota enforcement via the same OpenGate API contract as GER2.
backup_file /usr/local/sbin/ovl-ikev2-enforce.py
backup_file /usr/local/sbin/ovl-l2tp-enforce.py
for name in ikev2 l2tp; do
  backup_file "/etc/systemd/system/ovl-$name-enforce.service"
  backup_file "/etc/systemd/system/ovl-$name-enforce.timer"
done
cat > /usr/local/sbin/ovl-ikev2-enforce.py <<'PY'
#!/usr/bin/env python3
import json,ssl,subprocess,sys,urllib.request
C={}
for line in open("/etc/ovl/5vpl.conf",encoding="utf-8"):
 if "=" in line:
  k,v=line.rstrip().split("=",1); C[k]=v.strip("'")
def post():
 token=open("/etc/ovl/wg-api.token",encoding="ascii").read().strip()
 req=urllib.request.Request(C["WG_API"],data=json.dumps({"action":"ikev2-enforce"}).encode(),
  headers={"Content-Type":"application/json","Authorization":"Bearer "+token},method="POST")
 ctx=ssl.create_default_context(cafile=C.get("WG_CA_FILE") or None)
 with urllib.request.urlopen(req,context=ctx,timeout=15) as r: return json.loads(r.read())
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
  m=re.match(r"^\s*remote EAP identity:\s*(.*?)\s*$",line)
  if m and cur: cur["user"]=m.group(1).strip().strip('"')
 if cur: sas.append(cur)
 for sa in sas:
  if sa["user"] in blocked:
   subprocess.run(["/usr/sbin/ipsec","down","ovl-ikev2-eap["+sa["id"]+"]"],check=False,timeout=15)
 print("ikev2_active_sas=%d blocked=%d"%(len(sas),len(blocked)))
if __name__=="__main__":
 try: main()
 except Exception as e: print("IKEv2 enforcement error: "+type(e).__name__,file=sys.stderr); sys.exit(1)
PY
cat > /usr/local/sbin/ovl-l2tp-enforce.py <<'PY'
#!/usr/bin/env python3
import glob,json,os,signal,ssl,sys,urllib.request
C={}
for line in open("/etc/ovl/5vpl.conf",encoding="utf-8"):
 if "=" in line:
  k,v=line.rstrip().split("=",1); C[k]=v.strip("'")
def main():
 token=open("/etc/ovl/wg-api.token",encoding="ascii").read().strip()
 req=urllib.request.Request(C["WG_API"],data=json.dumps({"action":"l2tp-enforce"}).encode(),
  headers={"Content-Type":"application/json","Authorization":"Bearer "+token},method="POST")
 ctx=ssl.create_default_context(cafile=C.get("WG_CA_FILE") or None)
 with urllib.request.urlopen(req,context=ctx,timeout=15) as r: profiles=set(json.loads(r.read()).get("profiles",[]))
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
PY
chmod 0750 /usr/local/sbin/ovl-ikev2-enforce.py /usr/local/sbin/ovl-l2tp-enforce.py

for name in ikev2 l2tp; do
  cat > "/etc/systemd/system/ovl-$name-enforce.service" <<EOF
[Unit]
Description=OVL $name expiry and quota enforcement
After=network-online.target
Wants=network-online.target
[Service]
Type=oneshot
User=root
ExecStart=/usr/bin/python3 /usr/local/sbin/ovl-$name-enforce.py
EOF
  cat > "/etc/systemd/system/ovl-$name-enforce.timer" <<EOF
[Unit]
Description=Run OVL $name enforcement periodically
[Timer]
OnBootSec=90s
OnUnitActiveSec=30s
AccuracySec=5
Persistent=true
[Install]
WantedBy=timers.target
EOF
done
systemctl daemon-reload
systemctl enable --now ovl-ikev2-enforce.timer ovl-l2tp-enforce.timer
if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
  systemctl enable openvpn-server@server.service
fi
systemctl enable wg-quick@wg0.service
systemctl enable ocserv.service
systemctl enable ovl-ocserv-control.service
systemctl enable strongswan-starter.service
systemctl enable xl2tpd.service
systemctl enable ovl-vpn-internet-nat.service
systemctl enable --now certbot.timer

# Start only services with syntactically valid configs.
if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
  openvpn --config /etc/openvpn/server/server.conf --test-crypto >/dev/null 2>&1 || warn "OpenVPN crypto validation was incomplete; the service will not be started automatically."
fi
if ocserv --test-config --config=/etc/ocserv/ocserv.conf >/dev/null 2>&1; then
  systemctl restart ocserv
  systemctl restart ovl-ocserv-control.service || warn "OCserv control API failed to start."
else
  warn "OCserv validation failed; the service was not started."
fi
if ipsec restart >/dev/null 2>&1; then
  ipsec rereadall >/dev/null 2>&1 || true
else
  warn "StrongSwan did not restart cleanly; review the configuration."
fi
systemctl restart xl2tpd || true
systemctl restart ovl-vpn-internet-nat.service || warn "VPN NAT rules could not be applied."
# WG start only if its config passes wg-quick parser.
if wg-quick strip wg0 >/dev/null 2>&1; then systemctl restart wg-quick@wg0; else warn "WireGuard config validation failed; not started."; fi
if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
  systemctl restart openvpn-server@server || warn "New OpenVPN instance did not start; review the service logs."
else
  ok "Existing OpenVPN instance left untouched."
fi

# Install API token file for WG sync adapter.
backup_file "$STATE_DIR/wg-api.token"
backup_file /etc/ovl/wg-api.token
printf '%s' "$WG_API_TOKEN" > "$STATE_DIR/wg-api.token"
chmod 0600 "$STATE_DIR/wg-api.token"
chmod 0600 /etc/ovl/wg-api.token
# Verify all three RADIUS consumers and the persistent state use the same secret.
python3 - "$RADIUS_IP" <<'PYRADIUSCHECK'
import pathlib, re, sys
upstream = sys.argv[1]
expected = pathlib.Path('/etc/ovl/radius.secret').read_text().strip()
def server_secret(path, address):
    for line in pathlib.Path(path).read_text().splitlines():
        fields = line.split('#', 1)[0].split()
        if len(fields) >= 2 and fields[0] == address:
            return fields[1]
    raise SystemExit('Missing RADIUS server entry: ' + path + ' / ' + address)
def config_secret(path):
    match = re.search(r'(?m)^\s*secret\s*=\s*(\S+)', pathlib.Path(path).read_text())
    if not match:
        raise SystemExit('Missing RADIUS secret directive: ' + path)
    return match.group(1).strip('"')
checks = [
    server_secret('/etc/radiusclient/servers', upstream),
    server_secret('/etc/radiusclient/servers', '127.0.0.1'),
    server_secret('/etc/radcli/servers', upstream),
    config_secret('/etc/strongswan.d/charon/eap-radius.conf'),
]
state = pathlib.Path('/etc/ovl/5vpl.conf').read_text()
state_match = re.search(r'(?m)^RADIUS_SECRET=(.*)$', state)
if not state_match or state_match.group(1).strip().strip('"') != expected:
    raise SystemExit('Persistent RADIUS state does not match /etc/ovl/radius.secret.')
if any(value != expected for value in checks):
    raise SystemExit('RADIUS secret mismatch between protocol clients; refusing to continue.')
PYRADIUSCHECK
unset RADIUS_SECRET WG_API_TOKEN
if [[ -n "$WG_CA_FILE" && -f "$WG_CA_FILE" ]]; then chmod 0644 "$WG_CA_FILE"; fi

backup_file /usr/local/sbin/ovl-wg-sync.py
backup_file /etc/systemd/system/ovl-wg-sync.service
backup_file /etc/systemd/system/ovl-wg-sync.timer
cat > /usr/local/sbin/ovl-wg-sync.py <<'PY'
#!/usr/bin/env python3
import json,os,ssl,subprocess,urllib.request,tempfile
C={}
PRIVATE_KEY_FILE="/etc/wireguard/server.key"
WG_CONFIG_FILE="/etc/wireguard/wg0.conf"
PEERS_FILE="/etc/wireguard/peers.conf"
for line in open("/etc/ovl/5vpl.conf"):
 if "=" in line:
  k,v=line.rstrip().split("=",1); C[k]=v.strip("'")
def post(data):
 token=open("/etc/ovl/wg-api.token").read().strip()
 req=urllib.request.Request(C["WG_API"],data=json.dumps(data).encode(),headers={"Content-Type":"application/json","Authorization":"Bearer "+token},method="POST")
 ctx=ssl.create_default_context(cafile=C["WG_CA_FILE"] or None)
 with urllib.request.urlopen(req,context=ctx,timeout=15) as r:return json.loads(r.read())
def main():
 raw=subprocess.check_output(["wg","show","wg0","dump"],text=True)
 peers=[]
 for ln in raw.splitlines()[1:]:
  f=ln.split("\t")
  if len(f)>=8: peers.append({"public_key":f[0],"latest_handshake":int(f[4]),"rx_bytes":int(f[5]),"tx_bytes":int(f[6])})
 accounting=post({"action":"accounting","peers":peers})
 sync=post({"action":"sync"})
 # Server-side peer API contract must return peers with public_key and tunnel_ip.
 ps=sync.get("peers")
 if not isinstance(ps,list): raise RuntimeError("API response lacks peers list")
 with open(PRIVATE_KEY_FILE,"r",encoding="ascii") as key_file:
  private_key=key_file.read().strip()
 listen_port=51820
 try:
  with open(WG_CONFIG_FILE,"r",encoding="utf-8") as config_file:
   for line in config_file:
    if line.strip().lower().startswith("listenport"):
     listen_port=int(line.split("=",1)[1].strip()); break
 except (OSError,ValueError,IndexError):
  pass
 lines=["[Interface]","PrivateKey = "+private_key,"ListenPort = "+str(listen_port),""]
 for p in ps:
  if p.get("public_key") and p.get("tunnel_ip"):
   lines += ["[Peer]","PublicKey = "+p["public_key"],"AllowedIPs = "+p["tunnel_ip"]+"/32","PersistentKeepalive = 25",""]
 tmp="/etc/wireguard/.peers.conf.tmp"
 open(tmp,"w").write("\n".join(lines)); os.chmod(tmp,0o600); os.replace(tmp,"/etc/wireguard/peers.conf")
 subprocess.run(["wg","syncconf","wg0",PEERS_FILE],check=True)
 print("processed",accounting.get("processed",0),"peers",len(ps))
if __name__=="__main__": main()
PY
chmod 0750 /usr/local/sbin/ovl-wg-sync.py

cat > /etc/systemd/system/ovl-wg-sync.service <<'EOF'
[Unit]
Description=OVL WireGuard peer and accounting sync
After=network-online.target wg-quick@wg0.service
Wants=network-online.target
[Service]
Type=oneshot
ExecStart=/usr/bin/python3 /usr/local/sbin/ovl-wg-sync.py
User=root
EOF
cat > /etc/systemd/system/ovl-wg-sync.timer <<'EOF'
[Unit]
Description=Run OVL WireGuard sync periodically
[Timer]
OnBootSec=45s
OnUnitActiveSec=30s
Persistent=true
[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --now ovl-wg-sync.timer

# Optional OVL Node Agent health-check client (shadow-only; never auto-activated).
# When the matching Linux binary is shipped beside this installer, install it.
# The service is intentionally not enabled or started by this installer.
NODE_AGENT_BUNDLE="$(dirname -- "${BASH_SOURCE[0]}")/ovl-node-agent-linux-amd64"
if [[ -f "$NODE_AGENT_BUNDLE" ]]; then
  backup_file /usr/local/sbin/ovl-node-agent
  install -o root -g root -m 0755 "$NODE_AGENT_BUNDLE" /usr/local/sbin/ovl-node-agent
  ok "OVL Node Agent health-check client installed (service remains stopped)."
elif [[ -x /usr/local/sbin/ovl-node-agent ]]; then
  ok "Existing OVL Node Agent binary preserved."
else
  warn "OVL Node Agent bundle not present; health-check client installation skipped."
fi
if [[ -x /usr/local/sbin/ovl-node-agent && -s /etc/ovl/unified-node-agent.json ]]; then
  say "Manual pending-only health verification (does not activate this node):"
  say "  /usr/local/sbin/ovl-node-agent health-check --config /etc/ovl/unified-node-agent.json --capabilities openvpn,wireguard,ocserv,l2tp,ikev2"
fi

# Write installation manifest.
cat > "$STATE_DIR/install-manifest.txt" <<EOF
OVL 5VPL
version=$SCRIPT_VERSION
contract=$CONTRACT_VERSION
node=$NODE_HOSTNAME
server_id=$SERVER_ID
public_ip=$PUBLIC_IP
domain=$DOMAIN
radius_source_ip=$RADIUS_SOURCE
ocserv_nas_identifier=$OC_NAS_ID
l2tp_nas_identifier=$L2TP_NAS_ID
ikev2_nas_identifier=$IKE_NAS_ID
openvpn_network=$OPENVPN_NET
wireguard_network=$WG_NET
ocserv_network=$OC_NET
l2tp_network=$L2TP_NET
ikev2_network=$IKE_NET
EOF
chmod 0600 "$STATE_DIR/install-manifest.txt"

echo
ok "Packages and base configurations have been installed."
warn "Do not consider the node production-ready until real-client authentication, accounting, quota enforcement and internet routing tests pass."
ok "IKEv2 EAP-RADIUS plugin configuration and interim accounting are generated from the explicit RADIUS settings."
warn "L2TP/PPP still requires a live authentication and accounting test against the OpenGate virtual server."
if [[ "$OPENVPN_EXISTING" -eq 0 ]]; then
  warn "The OpenVPN Status API may require a source-IP allowlist; authorize this server's outbound IP in OpenGate."
else
  ok "Existing OpenVPN authentication and status hooks were preserved."
fi
ok "Dedicated NAT/forwarding rules are installed for WireGuard, OCserv, L2TP and IKEv2; existing OpenVPN GRE/TUN routing is left unchanged."
say "Backup: $BACKUP_DIR"
say "Config: /etc/ovl/5vpl.conf (root-only)"
say "Next: In OpenGate, verify the NAS-Identifier and RADIUS source IP, then test authentication and accounting for all five protocols."

# Read-only dashboard probe. Uses the existing management SSH channel.
backup_file /usr/local/sbin/ovl-dashboard-probe
cat > /usr/local/sbin/ovl-dashboard-probe <<'OVL_PROBE'
#!/usr/bin/python3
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
OVL_PROBE
chmod 0755 /usr/local/sbin/ovl-dashboard-probe
