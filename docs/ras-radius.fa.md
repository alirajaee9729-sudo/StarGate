# طراحی پویا RAS و RADIUS

- شناسهٔ RAS پایدار است؛ نام نمایشی قابل تغییر و صرفاً برای UI است.
- IP داخلی ثبت‌شده در RAS مرجع ارتباط node با OpenGate است.
- NAS-Identifier باید پایدار و مستقل از نام باشد.
- IP مبدأ و NAS identity باید با رکورد RAS و allowlist تطبیق داده شوند.
- accounting/session history باید با شناسهٔ پایدار join شود، نه نام نمایشی.

## WireGuard
RAS منبع کشف سرورهاست. metadata فنی endpoint/public key/listen port در جدول مرتبط با RAS ID حفظ شود. جدول جانبی نباید هویت یا فهرست مستقل سرورها را تعریف کند.

## مهاجرت ایمن
Backup دیتابیس و فایل‌ها؛ ثبت نشست‌ها؛ migration افزایشی و idempotent؛ PHP lint و بررسی SQL؛ تست GER1 و GER2؛ rollout مرحله‌ای؛ پایش log/accounting؛ rollback مستند.
