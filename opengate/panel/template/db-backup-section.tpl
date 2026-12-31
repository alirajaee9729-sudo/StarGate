<section id="dbBackupManager" aria-labelledby="dbmTitle">
  <h2 id="dbmTitle">پشتیبان کامل و بازیابی دیتابیس</h2>
  <p class="dbm-live" role="status">در حال بررسی اتصال زنده…</p>
  <p>هنگام تهیه پشتیبان، نوشتن روی جدول‌های غیرتراکنشی برای مدت کوتاه منتظر می‌ماند.</p>
  <p>فایل ورودی ابتدا در دیتابیس جداگانه بررسی می‌شود. بازیابی نهایی سرویس‌های احراز هویت را موقتاً متوقف می‌کند و پیش از تغییر پشتیبان می‌گیرد.</p>
  <div class="dbm-actions">
    <button type="button" class="dbm-export">خروجی کامل</button>
    <button type="button" class="dbm-create">ساخت پشتیبان کامل</button>
    <button type="button" class="dbm-refresh">تازه‌سازی وضعیت و گزارش</button>
  </div>
  <h3>ورود فایل SQL یا SQL.GZ</h3>
  <input type="file" accept=".sql,.gz" aria-label="فایل پشتیبان">
  <div class="dbm-actions">
    <button type="button" class="dbm-upload">بارگذاری و اعتبارسنجی</button>
    <button type="button" class="dbm-restore">بازیابی پشتیبان انتخاب‌شده</button>
  </div>
  <p class="dbm-selected">پشتیبان انتخاب نشده است.</p>
  <p class="dbm-message" role="status"></p>
  <h3>پشتیبان‌های کامل</h3><div class="dbm-list"></div>
  <h3>گزارش عملیات و خطاها</h3><div class="dbm-logs" aria-live="polite"></div>
</section>
