"""Build a non-live overlay from an existing OpenGate Smarty template."""
from pathlib import Path
import re
import shutil
import sys

repo = Path(__file__).resolve().parents[1]
src = Path(sys.argv[1]).resolve(strict=True)
dst = Path(sys.argv[2]).resolve()
if dst.exists() or src in dst.parents or Path('/var/www') in dst.parents:
    raise SystemExit('Use a new private staging directory outside the web root')
text = (src/'template/adminpanel.tpl').read_text()
for tab in ('general', 'protocols', 'security', 'database', 'monitoring',
            'maintenance', 'notifications', 'audit'):
    pattern = r'(<div class="tab-pane fade" id="'+tab+r'"[^>]*>\s*)<section class="settings-placeholder-card">.*?</section>'
    text, count = re.subn(pattern, r'\1<section class="ovlp" data-panel="'+tab+
                          '">در حال دریافت اطلاعات…</section>', text, flags=re.S)
    if count != 1:
        raise SystemExit('Unexpected template for '+tab)
anchor = '{include file="global/footer.tpl"}'
if text.count(anchor) != 1:
    raise SystemExit('Missing footer')
text = text.replace(anchor, '<link rel="stylesheet" href="asset/css/ovl-panel.css">\n'
                    '<script defer src="asset/js/ovl-panel.js"></script>\n'+anchor)
dst.mkdir(mode=0o700)
(dst/'template').mkdir()
(dst/'template/adminpanel.tpl').write_text(text)
for target, source in [('lib/PanelSettings.php','php/PanelSettings.php'),
                       ('ajax/panel-settings.ajax.php','php/panel-settings.ajax.php'),
                       ('asset/css/ovl-panel.css','assets/ovl-panel.css'),
                       ('asset/js/ovl-panel.js','assets/ovl-panel.js')]:
    (dst/target).parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(repo/'opengate'/source, dst/target)
