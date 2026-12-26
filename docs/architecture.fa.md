# معماری StarGate

## تفکیک لایه‌ها
- نود VPN: نصب و اجرای پنج پروتکل و تنظیمات شبکه.
- OpenGate: منبع حقیقت کاربران، RAS، احراز هویت، RADIUS، accounting، quota و نشست‌ها.
- مخزن StarGate: نسخه‌بندی مستقل installer، مستندات و integration.

## هویت سرور
شناسهٔ کلید اصلی RAS (مانند `server.id`) هویت پایدار است. `name` فقط label نمایشی است. IP داخلی ثبت‌شده در RAS مبنای کنترل node-to-OpenGate است. NAS-Identifier باید یکتا و مستقل از نام نمایشی باشد.

## WireGuard
سرورهای قابل انتخاب از RAS و فیلتر پروتکل WireGuard استخراج شوند. endpoint، public key و listen port در metadata مرتبط با RAS ID نگهداری شوند؛ جدول metadata نباید منبع مستقل هویت سرورها باشد.

## جریان
1. نود با IP داخلی مجاز به OpenGate متصل می‌شود.
2. OpenGate نود را با رکورد RAS resolve می‌کند.
3. احراز هویت و accounting به هویت پایدار NAS/RAS متصل می‌شوند.
4. تغییر نام نمایشی فقط UI را تغییر می‌دهد.
