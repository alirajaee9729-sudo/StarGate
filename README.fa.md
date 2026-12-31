# راهنمای StarGate

[راهنمای نصب و همهٔ پرسش‌ها](docs/installation.md#fa) · [English installation guide](docs/installation.md#en)

**2.0.0 RC** — فقط برای ماشین تازه. نصب روی نود فعال یا اجرای مجدد برای ارتقا پشتیبانی نمی‌شود. ابتدا پیش‌نمایش بگیرید.
StarGate مخزن مستقل پروژهٔ OVL است؛ جدا از BBR و با تفکیک روشن بین نصب نود VPN و منطق OpenGate.

## پروتکل‌ها
OpenVPN، WireGuard، Cisco-compatible SSL VPN (ocserv)، L2TP/IPsec و IKEv2/IPsec.

## پیش‌نیازهای نصب
- Ubuntu 22.04/24.04 و دسترسی root
- IP عمومی و IP داخلی مشخص و پایدار
- دامنه و DNS صحیح در صورت نیاز به TLS
- تعیین پورت‌ها و قوانین firewall
- هماهنگی RADIUS و API با OpenGate
- backup معتبر از config، گواهی‌ها، کلیدها و دیتابیس‌های مرتبط

## نصب امن
1. نسخه و checksum اسکریپت را بررسی کنید.
2. سرور مقصد و وضعیت سرویس‌های قبلی را تأیید کنید.
3. از تنظیمات، گواهی‌ها و کلیدها backup بگیرید.
4. در پنجرهٔ نگهداری اجرا کنید.
5. سرویس‌ها، لاگ‌ها، RADIUS، accounting، quota و disconnect را آزمایش کنید.

```bash
sudo bash installer/5vpl.sh --plan
```

این installer فقط نود VPN را مدیریت می‌کند؛ منطق پنل، RAS، کاربران و accounting باید در `opengate/` بماند.

## حفظ مقادیر اختصاصی هر نود
یکسان‌سازی به معنی یکسان بودن ساختار و منطق کانفیگ‌هاست، نه کپی کردن مقادیر شبکه‌ای. رنج IP هر پروتکل، IP داخلی RADIUS/OpenGate، دامنه، IP عمومی، کلیدها و NAS-Identifier هر سرور باید مختص همان نود باقی بماند.

## اصول RAS پویا
شناسهٔ رکورد RAS باید پایدار و مستقل از نام نمایشی باشد. IP داخلی مرجع ارتباط با OpenGate است. تغییر نام نباید نشست‌ها یا سوابق را تغییر دهد. فهرست سرورهای WireGuard از RAS استخراج شود و endpoint/public key/listen port به همان شناسه متصل بماند.

## استقرار OpenGate
ابتدا backup، سپس migration افزایشی و idempotent، lint، تست GER1 و GER2، rollout مرحله‌ای و rollback مستند.
