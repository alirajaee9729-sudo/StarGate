# OVL • نصب نود پنج‌پروتکلی | Five-protocol node installation

[فارسی](#fa) · [English](#en) · [تمام پرسش‌ها / All prompts](#questions) · [5vpl.sh](../installer/5vpl.sh)

<a id="fa"></a>
## فارسی | نصب روی یک نود تازه

**نسخهٔ آزمایشی ۲٫۰٫۰** برای Ubuntu Server 22.04 یا 24.04 با systemd، Bash و Python 3 است. اسکریپت را روی یک ماشین تازه با کنسول بازیابی و اسنپ‌شات اجرا کنید. فایل نصب برای ارتقای درجا، اضافه کردن پروتکل به نصب قبلی یا اجرای مجدد روی ger1، ger2 و OpenGate نیست. اسکریپت پنل یا سرور دیگری را از راه دور پیکربندی نمی‌کند.

### قبل از اجرای نصب

1. در OpenGate برای این نود یک شناسهٔ مستقل، نشانی‌های مدیریت و عمومی، رنج‌های آزاد، برچسب سرور و NASها را مشخص کنید. شناسهٔ نود فعلی، کلید خصوصی، کلید TLS یا رمزهای نودهای موجود را کپی نکنید. اگر نود پشت NAT است معادل آدرس‌های واقعی و ترجمه‌شده را مستند کنید.
2. در FreeRADIUS، کلاینت و رمز را بر اساس **آدرس مبدأ مشاهده‌شده در مقصد** تعریف کنید؛ این آدرس لزوماً همان PUBLIC_IP نیست. پورت‌های احراز و حسابداری هر سه پروتکل باید جداگانه تأیید شوند. مسیر برگشت و اجازهٔ فایروال را بررسی کنید. تغییر SOURCE به‌تنهایی مسیر جدیدی ایجاد نمی‌کند.
3. برای OpenVPN دسترسی به دو API ورود و وضعیت را فراهم کنید. HTTP را فقط در مسیر مدیریت محافظت‌شده به کار ببرید. برای WireGuard و کنترل سهمیهٔ L2TP و IKEv2، آدرس مبدأ نود باید در سرویس داخلی پنل مجاز و به هویت درست وصل باشد. **در بررسی این پروژه، نگاشت API فقط برای دو نود مرجع وجود داشت.** افزودن RAS به‌تنهایی تضمین کافی نیست. نصب‌کننده نگاشت PHP یا پایگاه داده را تغییر نمی‌دهد.
4. روی نود جدید، CA عمومی مورد اعتماد پنل را از مسیر مطمئن در مسیر پیشنهادی قرار دهید یا از مخزن اعتماد سیستم استفاده کنید. برای Cisco و IKEv2 یک دامنه با DNS صحیح و گواهی RSA لازم است. گواهی موجود باید در مسیر استاندارد نام دامنه باشد. صدور خودکار از HTTP-01 استفاده می‌کند و تمدید روی TCP/80 ممکن است سیسکو را کوتاه‌مدت قطع کند.
5. نصب فقط VPN است؛ GRE، جدول مسیریابی اختصاصی، فایروال بیرونی، ثبت Agent و ثبت کلیدهای عمومی سمت پنل جدا هستند. اگر از جدول vpn استفاده می‌کنید باید از قبل مسیر پیش‌فرض آن را آماده کرده باشید. در سرور خالی بدون این جدول، خروجی عادی WAN پیشنهاد می‌شود. در صورت داشتن فایروال فعال، سیاست فورواردینگ را پیشاپیش مدیریت کنید.
6. فایل تنظیمات خصوصی سایت اختیاری است. می‌توانید روی **نود جدید** فایل زیر را بسازید، آدرس‌های نمونه را با آدرس‌های خصوصی واقعی تعویض کنید و مالک root و مجوز 600 بگذارید. فایل کامل یا خروجی تنظیمات نود مرجع را کپی نکنید.

<a id="en"></a>
## English | Fresh node deployment

**2.0.0 release candidate.** Target a clean Ubuntu Server 22.04 or 24.04 systemd VM with Bash and Python 3. Take a restorable snapshot and verify console access first. This is not a production upgrade, an add-on run, or a repair command for ger1, ger2 or OpenGate. No remote panel configuration is performed.

1. Reserve a unique server label/ID, management addresses, new /24 pools and per-protocol NAS values in OpenGate. Match the session identity exactly. Never duplicate another node's identity, pools, credentials, PKI or private keys.
2. Authorize the RADIUS client in FreeRADIUS using the **source seen by the receiver**, including any NAT. Confirm each auth/accounting port and shared secret. Local source prompts validate existing routing; they do not configure a tunnel or change source routing.
3. Authorize both OpenVPN APIs. HTTP is for a protected private management link only. Pre-authorize the actual source for WG sync and L2TP/IKEv2 enforcement. The reviewed panel API mapped only the two reference nodes. A new RAS alone may not enroll a new source. This installer does not change PHP or SQL.
4. Place a verified public management CA on the new node; the HTTPS endpoint IP must match the certificate SAN. Cisco and IKEv2 need public DNS and an RSA certificate. HTTP-01 requires inbound TCP 80. Cisco on TCP 80 may pause during renewal. Install a certificate beforehand to avoid this dependency.
5. Provide upstream routing, GRE if required, existing policy routing if chosen, firewall access and enrollment separately. Use the actual egress interface; do not assume there is a vpn table. Use NAT=n for site-managed forwarding. Protect the management and Cisco control listeners. Keep all private files out of this public repository.
6. Optional private site defaults: on the **new node** create a root-owned 0600 JSON file. Replace the documentation addresses below. Never store secrets in this file. Bare execution also works: provide the management IP manually if local name resolution fails.

```bash
sudo install -m 0600 /dev/null /root/ovl-site.json
sudoedit /root/ovl-site.json
```

```json
{
  "GATE": "192.0.2.10",
  "PEER_HOST": "192.0.2.11"
}
```

**کلیدهای مجاز / Allowed site keys:** `GATE`, `PEER_HOST`, `OC_HOST`, `L2TP_HOST`, `IKE_HOST`, `CONTROL_IP`. Optional IP hints only. These addresses are examples, not production values.

### انتخاب مسیر / Which path to use

- فقط بررسی: با حالت پیش‌نمایش، انتخاب‌ها و تنظیمات را ببینید. پیش‌نمایش نه سرویس نصب می‌کند، نه پاسخ‌ها را برای نصب ذخیره می‌کند و نه اتصال کاربران را آزمایش می‌کند.
- Review: use the plan on an isolated machine. It renders files in memory, skips all secrets and does not prove connectivity, address availability or RADIUS acceptance.
- نصب: یک ماشین تازه لازم است. اگر کانفیگ قبلی سرویس‌های VPN پیدا شود حالت نصب متوقف خواهد شد. فایل پیکربندی موجود را برای دور زدن بررسی حذف نکنید.
- Install: start with a clean VM. Existing VPN state blocks installation. Do not remove any live configuration to bypass this safeguard. Reinstall from a clean snapshot, not by repeating the command.

## اجرا / Run

از شاخهٔ همین نسخه استفاده کنید. اگر مخزن را ندارید، ابتدا نسخهٔ بازبینی‌شده را روی ایستگاه کاری بگیرید. روی هیچ نود مرجعی دستور اجرا نکنید. اسکریپت و فایل بررسی صحت آن را با هم به ماشین جدید انتقال دهید و ساختار پوشه را حفظ کنید.

Use the reviewed branch, not the legacy default branch. On a workstation with Git, get this revision as follows, then transfer the installer and checksum to a **fresh VM**, preserving the installer directory. Run none of these commands on a reference node.

~~~bash
git clone --branch installer/v2-five-protocols --single-branch https://github.com/alirajaee9729-sudo/StarGate.git
cd StarGate
git rev-parse HEAD
~~~

Compare the revision with the reviewed commit before transferring the files. / شناسهٔ خروجی را با کامیت مورد بررسی تطبیق دهید.

از ریشهٔ مخزن و نسخهٔ بررسی‌شده، دستورات را جدا اجرا کنید. قبل از نصب، برنامهٔ نمایش‌داده‌شده را با پنل مقایسه کنید.  
From the reviewed checkout run each step separately. Never pipe downloaded code into a root shell. The checksum detects local differences, not the identity of the publisher.

```bash
sha256sum -c installer/5vpl.sh.sha256
bash -n installer/5vpl.sh
bash installer/5vpl.sh --version
bash installer/5vpl.sh --self-test
sudo bash installer/5vpl.sh --plan --site /root/ovl-site.json
```

بدون فایل سایت، گزینهٔ `--site /root/ovl-site.json` را حذف کنید. در پیش‌نمایش رمزها پرسیده نمی‌شوند. پاسخ‌ها برای نصب ذخیره نمی‌شوند. برای نصب واقعی فقط روی ماشین تازه، در ترمینال تعاملی اجرا کنید:  
Omit `--site /root/ovl-site.json` if no private defaults exist. Plan mode neither collects secrets nor saves your answers. To install, answer again **only on a fresh VM**:

```bash
sudo bash installer/5vpl.sh --site /root/ovl-site.json
```

**دو تأیید نهایی / Final confirmations:** `REGISTERED` یعنی ثبت سمت پنل را مستقلاً تأیید کرده‌اید؛ `APPLY` اجازهٔ تغییر همین نود است. پاسخ دیگر پیش از نصب بسته‌ها کار را لغو می‌کند.  
These are operator acknowledgements, not successful remote authentication tests. No package installation until both confirmations. If you skip all five, the program exits without provisioning.

<a id="questions"></a>
## فهرست دقیق پرسش‌ها / Exact prompt reference

| متن دقیق / Exact confirmation | پاسخ لازم / Required response | توضیح / Meaning |
|---|---|---|
| Type REGISTERED if OpenGate is ready: | `REGISTERED` | تأیید دستی ثبت و کنترل پنل؛ آزمون آنلاین نیست. / Confirm panel registration and policy manually. |
| Type APPLY to install this plan: | `APPLY` | اجازهٔ نصب روی همان ماشین تازه. / Authorize installation on this fresh node only. |

These confirmations come **after** the questions below, in live mode only. / این دو تأیید در پایان پرسش‌های زیر، فقط هنگام نصب واقعی نمایش داده می‌شوند.

`Enter` = مقدار نمایش‌داده‌شده / accept the displayed default. `required` = بدون مقدار پیش‌فرض / no default. `y` = yes / بله، `n` = no / خیر. Hidden inputs are never echoed or prefilled. The wizard asks only relevant questions. Suffixes repeat only for selected protocols. Press Ctrl+C before applying to cancel.

- Start with the five independent installation choices. IPsec is shared if either L2TP or IKEv2 is selected. RADIUS applies to Cisco, L2TP and IKEv2. Where several are selected, SHARED=n replaces RADIUS_SECRET with individual prompts immediately after SHARED. The same host and source normally require one shared secret. Use 16–128 ASCII letters/digits or `._-` for RADIUS, 20–128 for the L2TP PSK, and a node-issued control key and API token of at least 32 characters. Do not reuse live secrets.
- سؤالات بخش‌های ردشده نمایش داده نمی‌شوند. پروفایل‌ها تنظیمات مشترک را پیشنهاد می‌کنند، نه آدرس و هویت یک نود موجود. برای RADIUS یک رمز مشترک یا رمزهای پروتکل‌های مجاز را وارد کنید. رمز RADIUS حداقل ۱۶ و کلید L2TP حداقل ۲۰ کاراکتر است؛ حروف و اعداد انگلیسی و `._-` پذیرفته می‌شود. توکن و کلید کنترل حداقل ۳۲ کاراکتر هستند. گزینه‌های مخفی با Enter پر نمی‌شوند.
- Defaults are recommendations. Local addresses, NAS values, available routes, pool slot and site hints are computed at runtime. The DNS and MTU rows show both profiles when different. The reference nodes are not clones. The new slot is only a suggestion; reserve it on the panel first. Ports must be free per transport (TCP and UDP may share a number). UDP 500/4500 and protected L2TP 1701 are fixed checks in this version. / انتخاب پروفایل به معنی کپی تنظیمات شبکه، مسیر یا اطلاعات حساس نیست. قبل از تأیید نهایی، مقدارهای واقعی را کنترل کنید. دو سرویس روی یک پورت با یک نوع انتقال پذیرفته نمی‌شود.
- Defaults in the table are shown as **ger1 / ger2** when different. The example uses slot 3. / مقادیر متفاوت به ترتیب **ger1 / ger2** نمایش داده شده‌اند. عدد ۳ تنها مثال است.

### Selection / انتخاب نصب

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `INSTALL_OVPN` | Install OpenVPN? | `y` | نصب این پروتکل؟ y نصب، n رد. رد کردن سرویس موجود را حذف نمی‌کند. |
| `INSTALL_WG` | Install WireGuard? | `y` | نصب این پروتکل؟ y نصب، n رد. رد کردن سرویس موجود را حذف نمی‌کند. |
| `INSTALL_OC` | Install Cisco (ocserv)? | `y` | نصب این پروتکل؟ y نصب، n رد. رد کردن سرویس موجود را حذف نمی‌کند. |
| `INSTALL_L2TP` | Install L2TP/IPsec? | `y` | نصب این پروتکل؟ y نصب، n رد. رد کردن سرویس موجود را حذف نمی‌کند. |
| `INSTALL_IKE` | Install IKEv2? | `y` | نصب این پروتکل؟ y نصب، n رد. رد کردن سرویس موجود را حذف نمی‌کند. |

### Identity & network / هویت و شبکه

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `PROFILE` | Defaults: ger1 or ger2 | `ger1` | تنظیمات پیشنهادی یکی از دو مرجع؛ هویت یا رمز نود قبل کپی نمی‌شود. |
| `NODE_HOSTNAME` | Node label (does not rename the OS) | `OS host` | برچسب نود جدید، بدون تغییر نام سیستم‌عامل. |
| `SERVER_ID` | OpenGate server identity for session hooks | `NODE_HOSTNAME` | هویت منحصر به فرد ثبت‌شده در OpenGate برای گزارش نشست‌ها. |
| `WAN` | Internet egress interface | `route / مسیر` | نام رابط واقعی خروج اینترنت؛ با مسیر مدیریت اشتباه نشود. |
| `PUBLIC_IP` | Node public IPv4 (not a management address) | `detect or required / تشخیص یا ورود` | آی‌پی عمومی نود جدید؛ آدرس تشخیص داده شده را بررسی کنید. |
| `OC_BIND` | Cisco local listen IPv4 | `PUBLIC_IP` | آی‌پی محلی موجود روی رابط کاربر سیسکو. برای NAT مقدار متناظر روی سرور را وارد کنید. |
| `GATE` | OpenGate management IPv4 | `site / DNS / required` | آی‌پی مدیریتی خصوصی OpenGate؛ آدرس مشترک پیش‌فرض سؤالات بعدی. |

### RADIUS / ردیوس

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `RADIUS_IP` | Primary RADIUS/OpenGate address | `GATE` | مقصد اصلی RADIUS؛ برای هر پروتکل قابل تغییر است. |
| `SHARED` | Use one RADIUS secret for selected protocols? | `y` | در صورت یک کلاینت مشترک y؛ در حالت n برای هر پروتکل منتخب رمز جدا پرسیده می‌شود. |
| `OC_SECRET` | Cisco RADIUS secret (hidden) | `required / الزامی` | رمز همان کلاینت در RADIUS؛ نه رمز کاربر یا رمز پنل. برای مبدأ و مقصد یکسان باید یکسان باشد. |
| `L2TP_SECRET` | L2TP RADIUS secret (hidden) | `required / الزامی` | رمز همان کلاینت در RADIUS؛ نه رمز کاربر یا رمز پنل. برای مبدأ و مقصد یکسان باید یکسان باشد. |
| `IKE_SECRET` | IKEv2 RADIUS secret (hidden) | `required / الزامی` | رمز همان کلاینت در RADIUS؛ نه رمز کاربر یا رمز پنل. برای مبدأ و مقصد یکسان باید یکسان باشد. |
| `RADIUS_SECRET` | RADIUS shared secret for this node (hidden) | `required / الزامی` | رمز همان کلاینت در RADIUS؛ نه رمز کاربر یا رمز پنل. برای مبدأ و مقصد یکسان باید یکسان باشد. |
| `RADIUS_TIMEOUT` | RADIUS response timeout in seconds | `5` | مهلت پاسخ RADIUS بر حسب ثانیه. |
| `RADIUS_RETRIES` | RADIUS retries (radcli and PPP) | `3` | دفعات تکرار درخواست در radcli و PPP؛ سیاست تکرار IKEv2 جداست. |

### NAS & accounting / احراز هویت و مصرف

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `OC_HOST` | Cisco RADIUS IPv4 | `RADIUS_IP` | مقصد RADIUS برای سیسکو؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `OC_SOURCE` | Cisco local RADIUS source (must match route) | `route / مسیر` | آدرس مبدأ محلی طبق مسیر واقعی برای سیسکو؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `OC_AUTH` | Cisco RADIUS authentication UDP | `1817` | پورت UDP احراز هویت برای سیسکو؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `OC_ACCT` | Cisco RADIUS accounting UDP | `1818` | پورت UDP ثبت مصرف و نشست برای سیسکو؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `OC_NAS_ID` | Cisco NAS-Identifier | `ovl-{SERVER_ID}-ocserv` | نام NAS مطابق رکورد سمت پنل برای سیسکو؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `L2TP_HOST` | L2TP RADIUS IPv4 | `RADIUS_IP` | مقصد RADIUS برای L2TP؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `L2TP_SOURCE` | L2TP local RADIUS source (must match route) | `route / مسیر` | آدرس مبدأ محلی طبق مسیر واقعی برای L2TP؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `L2TP_AUTH` | L2TP RADIUS authentication UDP | `1814` | پورت UDP احراز هویت برای L2TP؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `L2TP_ACCT` | L2TP RADIUS accounting UDP | `1815` | پورت UDP ثبت مصرف و نشست برای L2TP؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `L2TP_NAS_ID` | L2TP NAS-Identifier | `{SERVER_ID}-l2tp` | نام NAS مطابق رکورد سمت پنل برای L2TP؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `IKE_HOST` | IKEv2 RADIUS IPv4 | `RADIUS_IP` | مقصد RADIUS برای IKEv2؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `IKE_SOURCE` | IKEv2 local RADIUS source (must match route) | `route / مسیر` | آدرس مبدأ محلی طبق مسیر واقعی برای IKEv2؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `IKE_AUTH` | IKEv2 RADIUS authentication UDP | `1816` | پورت UDP احراز هویت برای IKEv2؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `IKE_ACCT` | IKEv2 RADIUS accounting UDP | `1813` | پورت UDP ثبت مصرف و نشست برای IKEv2؛ با تنظیم سمت OpenGate تطبیق دهید. |
| `IKE_NAS_ID` | IKEv2 NAS-Identifier | `ovl-{SERVER_ID}-ikev2` | نام NAS مطابق رکورد سمت پنل برای IKEv2؛ با تنظیم سمت OpenGate تطبیق دهید. |

### Session control / کنترل نشست

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `CONTROL_IP` | OpenGate source allowed to disconnect Cisco users | `GATE` | تنها آدرس مدیریتی مجاز برای ارسال فرمان قطع نشست سیسکو. |
| `CONTROL_PORT` | Cisco private control TCP | `1819` | پورت کنترل داخلی سیسکو، فقط برای مبدأ مجاز پنل. |
| `OC_CONTROL_KEY` | Cisco control HMAC key (hidden) | `required / الزامی` | کلید کنترل امضاشدهٔ سیسکو، مطابق مقدار پنل. |

### OpenVPN API

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `OVPN_API_HOST` | OpenGate auth and status IPv4 | `GATE` | آدرس سرویس ورود و وضعیت OpenVPN در شبکهٔ مدیریتی. |
| `AUTH_PORT` | OpenVPN Auth API TCP | `7081` | پورت TCP بررسی نام کاربری و رمز OpenVPN. |
| `STATUS_PORT` | OpenVPN Status API TCP | `7080` | پورت TCP اعلام اتصال، قطع و شمارندهٔ مصرف. |
| `OVPN_SCHEME` | Use HTTPS or HTTP on a protected management link | `http` | HTTP فقط در شبکهٔ مدیریتی محافظت‌شده؛ برای HTTPS گواهی معتبر لازم است. |

### Peer & quota API / همگام‌سازی و سهمیه

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `PEER_HOST` | OpenGate HTTPS API IPv4 (must match TLS SAN) | `GATE` | آی‌پی سرویس همگام‌سازی و سهمیه؛ باید در SAN گواهی باشد. |
| `PEER_PORT` | Peer and quota API TCP | `7443` | پورت TCP سرویس HTTPS داخلی پنل. |
| `WG_CA_FILE` | Trusted OpenGate CA path or system | `/etc/ovl/wg-api-ca.crt` | مسیر مطلق CA معتبر پنل. system فقط اگر زنجیره در مخزن اعتماد سیستم است. |
| `WG_API_TOKEN` | Node API bearer token (hidden) | `required / الزامی` | توکن محرمانهٔ نود برای همگام‌سازی وایرگارد و کنترل سهمیهٔ IPsec. |

### Certificates & PSK / گواهی و کلید

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `DOMAIN` | Public DNS name for the VPN certificate | `required / الزامی` | دامنهٔ عمومی همین نود برای گواهی سیسکو یا IKEv2، بدون پورت و پیشوند. |
| `ISSUE_CERT` | Request a new RSA certificate via HTTP-01? | `y` | y صدور گواهی RSA از طریق TCP/80؛ n استفاده از گواهی معتبر از قبل نصب‌شده. |
| `LE_EMAIL` | ACME contact email | `required / الزامی` | ایمیل مسئول تمدید گواهی، فقط در حالت صدور. |
| `L2TP_PSK` | Unique L2TP IPsec pre-shared key (hidden) | `required / الزامی` | کلید مستقل IPsec برای L2TP؛ با رمز RADIUS و رمز کاربر فرق دارد. |

### Pools / رنج‌ها

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `SLOT` | New pool slot; reserve globally before use | `3` | شمارهٔ رزروشده برای زیرشبکه‌های پیشنهادی. برای هر نود متفاوت انتخاب کنید؛ رزرو خودکار نمی‌شود. |

### OpenVPN

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `OVPN_NET` | OpenVPN IPv4 pool | `10.1.<SLOT>.0/24` | شبکهٔ خصوصی مستقل و هم‌تراز /24؛ با شبکه‌های دیگر، مسیر مدیریت و رنج ثبت‌شده نودها هم‌پوشانی نداشته باشد. |
| `OVPN_DNS` | OpenVPN DNS pair | `8.8.8.8,1.1.1.1 / 1.0.0.1,1.1.1.1` | دو DNS متفاوت با ویرگول انگلیسی، به ترتیب ترجیح. |
| `OVPN_PROTO` | OpenVPN transport | `tcp6` | نوع انتقال؛ tcp6 برای شنوندهٔ دوپشته، tcp4 یا udp4 برای شبکهٔ IPv4. با کلاینت هماهنگ کنید. |
| `OVPN_PORT` | OpenVPN port | `443` | پورت عمومی سرویس؛ در فایروال، پروفایل کاربر و پنل هماهنگ شود. |
| `OVPN_MTU` | OpenVPN tunnel MTU | `1450 / 1500` | اندازهٔ بستهٔ تونل مطابق مسیر. در PPP برای MTU و MRU استفاده می‌شود. |
| `OVPN_MSS` | OpenVPN mssfix (UDP; 0 = omit) | `1360 / 0` | تنظیم mssfix برای UDP؛ صفر یعنی حذف. تغییرات را با تست مسیر انجام دهید. |
| `OVPN_CLIENTS` | OpenVPN simultaneous clients | `250` | حداکثر اتصال هم‌زمان روی خود نود، مستقل از سقف کاربر در پنل. |
| `OVPN_UPLINK` | OpenVPN egress: wan or existing vpn policy table | `wan or vpn if present` | خروج از WAN یا جدول vpn موجود؛ تونل بین سرورها ساخته نمی‌شود. |

### WireGuard

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `WG_NET` | WireGuard IPv4 pool | `10.2.<SLOT>.0/24` | شبکهٔ خصوصی مستقل و هم‌تراز /24؛ با شبکه‌های دیگر، مسیر مدیریت و رنج ثبت‌شده نودها هم‌پوشانی نداشته باشد. |
| `WG_PORT` | WireGuard UDP | `443` | پورت عمومی سرویس؛ در فایروال، پروفایل کاربر و پنل هماهنگ شود. |
| `WG_MTU` | WireGuard MTU | `1420 / 1380` | اندازهٔ بستهٔ تونل مطابق مسیر. در PPP برای MTU و MRU استفاده می‌شود. |
| `WG_KEEPALIVE` | Peer keepalive seconds (0 = off) | `25` | فاصلهٔ حفظ مسیر همتا بر حسب ثانیه؛ صفر یعنی خاموش. |
| `WG_SYNC` | Peer sync and accounting seconds | `30` | دورهٔ دریافت همتا و ارسال شمارنده‌ها به ثانیه؛ کمتر یعنی بار بیشتر روی API. |

### Cisco / ocserv

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `OC_NET` | Cisco (ocserv) IPv4 pool | `10.3.<SLOT>.0/24` | شبکهٔ خصوصی مستقل و هم‌تراز /24؛ با شبکه‌های دیگر، مسیر مدیریت و رنج ثبت‌شده نودها هم‌پوشانی نداشته باشد. |
| `OC_DNS` | Cisco (ocserv) DNS pair | `8.8.8.8,1.1.1.1 / 1.0.0.1,1.1.1.1` | دو DNS متفاوت با ویرگول انگلیسی، به ترتیب ترجیح. |
| `OC_TCP_PORT` | Cisco TCP | `80` | پورت عمومی سرویس؛ در فایروال، پروفایل کاربر و پنل هماهنگ شود. |
| `OC_UDP_PORT` | Cisco DTLS UDP (0 = off) | `0` | پورت UDP برای DTLS سیسکو. صفر غیرفعال؛ نباید با WireGuard تداخل کند. |
| `OC_MTU` | Cisco MTU (0 = server negotiation) | `0` | MTU سیسکو؛ صفر یعنی مذاکره با کلاینت. |
| `OC_CLIENTS` | Cisco max clients | `256` | حداکثر اتصال هم‌زمان روی خود نود، مستقل از سقف کاربر در پنل. |
| `OC_SAME` | Cisco max connections per user | `16` | حداکثر اتصال هم‌زمان هر کاربر در ocserv. |
| `OC_REPORT` | Cisco stats interval seconds | `30` | فاصلهٔ گزارش مصرف سیسکو به ثانیه. |

### L2TP/IPsec

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `L2TP_NET` | L2TP/IPsec IPv4 pool | `10.4.<SLOT>.0/24` | شبکهٔ خصوصی مستقل و هم‌تراز /24؛ با شبکه‌های دیگر، مسیر مدیریت و رنج ثبت‌شده نودها هم‌پوشانی نداشته باشد. |
| `L2TP_DNS` | L2TP/IPsec DNS pair | `8.8.8.8,1.1.1.1 / 1.1.1.1,9.9.9.9` | دو DNS متفاوت با ویرگول انگلیسی، به ترتیب ترجیح. |
| `L2TP_PORT` | L2TP protected UDP | `1701` | UDP داخل IPsec. برای کلاینت‌های استاندارد 1701 را نگه دارید. |
| `L2TP_START` | L2TP first lease host number | `10` | اولین و آخرین شماره میزبان قابل واگذاری؛ آدرس محلی .1 است. بازه نباید برعکس باشد. |
| `L2TP_END` | L2TP final lease host number | `254 / 200` | اولین و آخرین شماره میزبان قابل واگذاری؛ آدرس محلی .1 است. بازه نباید برعکس باشد. |
| `L2TP_MTU` | PPP MTU and MRU | `1450` | اندازهٔ بستهٔ تونل مطابق مسیر. در PPP برای MTU و MRU استفاده می‌شود. |
| `L2TP_COMPAT` | Legacy IKEv1 client compatibility (includes weak suites)? | `n` | سازگاری با کلاینت‌های قدیمی؛ به‌صورت پیش‌فرض خاموش است. |

### IKEv2

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `IKE_NET` | IKEv2 IPv4 pool | `10.5.<SLOT>.0/24` | شبکهٔ خصوصی مستقل و هم‌تراز /24؛ با شبکه‌های دیگر، مسیر مدیریت و رنج ثبت‌شده نودها هم‌پوشانی نداشته باشد. |
| `IKE_DNS` | IKEv2 DNS pair | `1.1.1.1,8.8.8.8` | دو DNS متفاوت با ویرگول انگلیسی، به ترتیب ترجیح. |
| `IKE_INTERVAL` | IKEv2 interim accounting seconds | `30` | فاصلهٔ ارسال گزارش میانی مصرف IKEv2 به ثانیه. |
| `IKE_DPD` | IKEv2 DPD seconds | `30` | فاصلهٔ بررسی زنده‌بودن طرف مقابل به ثانیه. |
| `IKE_MOBIKE` | Enable IKEv2 MOBIKE? | `y` | اجازهٔ تغییر شبکهٔ کلاینت بدون نیاز به ایجاد مجدد کامل نشست. |

### IPsec / NAT

| Key | English prompt | Enter: ger1 / ger2 | معنی و روش انتخاب |
|---|---|---|---|
| `IKE_PORT` | Shared IPsec IKE UDP | `500` | پورت‌های مشترک IPsec؛ فقط 500 و 4500 استاندارد در این نسخه پذیرفته می‌شود. |
| `NATT_PORT` | Shared IPsec NAT-T UDP | `4500` | پورت‌های مشترک IPsec؛ فقط 500 و 4500 استاندارد در این نسخه پذیرفته می‌شود. |
| `NAT` | Install scoped IPv4 forwarding and NAT rules? | `y` | y اعمال فورواردینگ و NAT برای رنج‌های انتخابی؛ n مدیریت مسیر، فورواردینگ و NAT با شماست. |

## اتصال به پنل پس از نصب | Post-install acceptance

| سرویس / Protocol | بررسی فارسی | English acceptance criteria |
|---|---|---|
| OpenVPN | قالب خصوصی ساخته‌شده روی خود نود را با نام سرور صحیح استفاده کنید. ورود، آدرس تونل، قطع و افزایش مصرف را بررسی کنید. | Use the new node profile; never reuse an old CA or server key. Check login, assigned IP, status callbacks, disconnect counters and the retry queue. |
| WireGuard | فقط کلید عمومی خروجی، رنج، آدرس و پورت واقعی را ثبت کنید. تا تأیید نگاشت صحیح در API، پروفایل توزیع نکنید. | Register the new public key from /etc/wireguard/server.pub. Verify authorized peer sync, a valid handshake, counters, expiry and peer removal. Never share server.key. |
| Cisco | ورود، مصرف، آدرس مبدأ NAS و فرمان قطع از مبدأ مجاز پنل را بررسی کنید. | Check TLS, auth, start/interim/stop accounting and authenticated disconnect from the allowed coordinator only. |
| L2TP/IPsec | تونل IPsec و سپس PPP، رنج، ثبت شروع و خاتمهٔ مصرف و جلوگیری از L2TP بدون IPsec را کنترل کنید. | Inspect IPsec transport, PPP client lease and proxy counters. Verify accounting, rejection on bad credentials and rejection of unprotected UDP 1701. |
| IKEv2 | گواهی، بارگذاری اتصال، EAP، مصرف میانی، قطع و اتصال مجدد را آزمایش کنید. | Verify certificate chain, loaded connection, EAP authorization, interim usage, disconnect and reconnect. |

```bash
sudo bash installer/5vpl.sh --check
sudo systemctl --failed --no-pager
sudo systemctl list-timers 'ovl-*' --no-pager
sudo journalctl -u ovl-wg-sync.service -n 25 --no-pager
```

**فقط روی نود جدید** و فقط برای سرویس‌های نصب‌شده. باز بودن پورت و فعال بودن تایمر، تأیید اتصال کاربر نیست. پس از اولین اجرای تایمرها، یک حساب آزمایشی محدود را با هر پروتکل بررسی کنید: رمز درست و غلط، دسترسی اینترنت و DNS، سقف نشست، انتقال مشخص، ثبت یک‌بار مصرف، اتمام حجم و زمان، بسته‌شدن نشست، جلوگیری از اتصال مجدد، ریست و یک راه‌اندازی مجدد آزمایشی نود. برای تغییر پورت، تغییر رنج و اعمال تنظیمات از پنل، Agent باید جداگانه ثبت و تست شود. بررسیگر داخلی تغییرات پنل را خودکار فعال نمی‌کند.

**New node only.** Check only installed services. An active listener or timer does not demonstrate authorization. After timers have run, use a limited test account for each chosen protocol: good/bad credentials, DNS, Internet egress, simultaneous-login limits, a measured transfer counted once, interim updates, stop, quota exhaustion, expiry, blocked reconnect, reset and reboot persistence. For panel changes, enroll the management agent independently. Staging rollout modules is not agent registration.

### پورت‌ها و رفع خطا | Ports & recovery

- پروتکل‌ها را طبق خلاصهٔ نهایی فایروال کنید. RADIUS از نود به پنل است؛ آن را عمومی نکنید. IPsec به UDP 500/4500 و ESP در صورت نیاز متکی است. UDP 1701 باید داخل IPsec باشد. کانال کنترل سیسکو صرفاً برای مبدأ مجاز است. پورت‌های خصوصی را به اینترنت باز نکنید.
- Open only the chosen public VPN listeners. OpenVPN and WireGuard can share a number on different transports. RADIUS destinations and control APIs are **not** public VPN listeners. Allow ESP if needed. The script does not change remote filters, create GRE or replace the management default route.
- اگر مسیر مبدأ با پنل نمی‌خواند، مسیر و NAT را بررسی کنید. اگر TLS خطا داد، زمان، SAN، نام دامنه و زنجیرهٔ CA را کنترل کنید؛ اعتبارسنجی را خاموش نکنید. اگر RADIUS جواب نمی‌دهد، ثبت کلاینت، آدرس مبدأ، NAS، جفت پورت و یکسان بودن کلیدها را بررسی کنید. رمز، توکن، فایل کانفیگ کامل یا محتوای لاگ کاربران را منتشر نکنید.
- On a source mismatch, inspect the route and NAT. For TLS failures inspect the clock, SAN and CA chain. For RADIUS timeouts review the registered client, observed source address, NAS ID, listener pair and secret. Do not post private keys, full configs, secrets or user logs.
- نصب هنگام خطا برای بازگرداندن فایل‌ها و توقف سرویس‌های تازه تلاش می‌کند. بسته‌های نصب‌شده، تغییرات ACME، تنظیم فایروال و تغییرات جانبی بسته‌ها لزوماً به وضعیت قبل برنمی‌گردند. مسیر پشتیبان و مرحلهٔ خطا در ترمینال اعلام می‌شود. نصب را کورکورانه تکرار نکنید؛ برای بازگشت کامل از اسنپ‌شات اولیه استفاده کنید.
- On failure, review the path printed for the root-only backup and its progress file. Restoration is best effort, not a transaction covering APT, ACME or all firewall side effects. Restore the initial snapshot before repeating a failed install. Keep a working management session and console. Do not enable a node for users until live tests pass.

**Validation boundary / محدودهٔ تست:** Offline checks cover answer validation, profile combinations and generated files. No fresh VM installation, end-to-end authentication or production accounting test is implied by these checks. / تست آفلاین جایگزین نصب روی ماشین تمیز و تست حسابداری واقعی نیست.
