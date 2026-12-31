#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $EUID -eq 0 ]] || { echo 'Run as root' >&2; exit 1; }
src=$(cd "$(dirname "$0")/../.." && pwd)
for c in python3 mariadb mariadb-dump php systemctl sudo visudo ip ssh apache2ctl freeradius; do
  command -v "$c" >/dev/null || { echo "Missing: $c" >&2; exit 1; }
done
python3 -c 'from cryptography.hazmat.primitives.ciphers import Cipher' ||
  { echo 'Install python3-cryptography first' >&2; exit 1; }
[[ -f /var/www/ovs/template/adminpanel.tpl ]] || { echo 'Install the raw OVL panel first' >&2; exit 1; }
mariadb --no-defaults --protocol=socket -e 'SELECT 1' opengate >/dev/null
files=(
 'opengate/db-backup/ovl-db-control|/usr/local/sbin/ovl-db-control|0750'
 'opengate/db-backup/ovl-db-restore|/usr/local/sbin/ovl-db-restore|0750'
 'opengate/db-backup/ovl-db-restore.service|/etc/systemd/system/ovl-db-restore.service|0644'
 'opengate/full-backup/ovl-full-backup|/usr/local/sbin/ovl-full-backup|0750'
 'opengate/full-backup/ovl-full-restore.service|/etc/systemd/system/ovl-full-restore.service|0644'
)
for rel in ajax/db-backup.php ajax/full-backup.php asset/js/db-backup.js asset/js/full-backup.js \
 asset/css/db-backup.css asset/css/full-backup.css template/db-backup-section.tpl template/full-backup-section.tpl; do
 files+=("opengate/panel/$rel|/var/www/ovs/$rel|0644")
done
for entry in "${files[@]}"; do
 IFS='|' read -r from to mode <<< "$entry"
 [[ -f "$src/$from" ]] || { echo "Missing source: $from" >&2; exit 1; }
 if [[ -e "$to" ]] && ! cmp -s "$src/$from" "$to"; then
  echo "Existing file differs; review before installing: $to" >&2; exit 1
 fi
done
python3 - <<'PY'
from pathlib import Path
s=Path('/var/www/ovs/template/adminpanel.tpl').read_text()
if 'data-panel="database"' not in s or '</main>' not in s or '{include file="global/footer.tpl"}' not in s:
 raise SystemExit('Unsupported raw panel template')
PY
for entry in "${files[@]}"; do
 IFS='|' read -r from to mode <<< "$entry"
 install -D -o root -g root -m "$mode" "$src/$from" "$to"
done
install -d -o root -g root -m 0700 /var/backups/ovl-db /var/backups/ovl-full /run/ovl-full
install -d -o www-data -g www-data -m 0700 /var/lib/ovl-db-uploads /var/lib/ovl-full-uploads
if [[ ! -e /var/backups/ovl-db/signing.key ]]; then
 python3 - <<'PY'
import secrets,os
p='/var/backups/ovl-db/signing.key'
fd=os.open(p,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
with os.fdopen(fd,'wb') as f:f.write(secrets.token_bytes(32))
PY
fi
tmp=$(mktemp)
trap 'rm -f -- "$tmp"' EXIT
printf '%s\n' \
 'www-data ALL=(root) NOPASSWD: /usr/local/sbin/ovl-db-control ""' \
 'www-data ALL=(root) NOPASSWD: /usr/local/sbin/ovl-full-backup ""' > "$tmp"
visudo -cf "$tmp"
install -o root -g root -m 0440 "$tmp" /etc/sudoers.d/ovl-full-backup
python3 - <<'PY'
from pathlib import Path
import shutil,datetime
p=Path('/var/www/ovs/template/adminpanel.tpl');s=p.read_text()
if 'full-backup-section.tpl' not in s:
 marker='<section class="ovlp" data-panel="database">در حال دریافت اطلاعات…</section>'
 if s.count(marker)!=1:raise SystemExit('Unsupported database section')
 start=marker
 end=marker
 if '{include file="db-backup-section.tpl"}' in s:
  raise SystemExit('Existing partial integration; review template manually')
 replacement='<div class="db-center-grid">\n'+marker+'\n{include file="db-backup-section.tpl"}\n{include file="full-backup-section.tpl"}\n</div>'
 b=Path('/root')/('adminpanel.tpl.pre-full-backup-'+datetime.datetime.now().strftime('%Y%m%d-%H%M%S'))
 shutil.copy2(p,b);s=s.replace(start,replacement)
 assets='''
<link rel="stylesheet" href="asset/css/db-backup.css?v=1">
<script src="asset/js/db-backup.js?v=2" defer></script>
<link rel="stylesheet" href="asset/css/full-backup.css?v=2">
<script src="asset/js/full-backup.js?v=1" defer></script>
'''
 marker='{include file="global/footer.tpl"}'
 s=s.replace(marker,assets+marker);p.write_text(s)
PY
systemctl daemon-reload
php -l /var/www/ovs/ajax/full-backup.php
php -l /var/www/ovs/ajax/db-backup.php
echo 'Full backup extension installed. No restore was performed.'
