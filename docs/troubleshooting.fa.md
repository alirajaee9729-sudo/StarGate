# عیب‌یابی

- Access-Reject: source IP، shared secret، NAS-Identifier، policy کاربر و log FreeRADIUS را بررسی کنید.
- Accounting مفقود: packet type، NAS identity، Acct-Session-Id و dispatcher را بررسی کنید.
- مصرف نادرست: start/stop، interim update، packet تکراری و delta را بررسی کنید.
- WireGuard sync: RAS ID، public key، endpoint، listen port و پاسخ API را تطبیق دهید.
- عدم اتصال: listener، firewall/NAT، route، DNS، گواهی و لاگ سرویس را بررسی کنید.

هرگز secret یا private key را در Git یا گزارش عمومی قرار ندهید.
