<section id="fullBackup" aria-labelledby="fullBackupTitle">
  <h2 id="fullBackupTitle">فول بکاپ مهاجرت OpenGate</h2>
  <p class="fb-note">بسته رمزگذاری‌شده شامل دیتابیس، فایل‌های پنل، تنظیمات سرویس‌ها، گواهی‌ها و کلیدهای پروژه است. گذرواژه را جداگانه و امن نگه دارید.</p>
  <label>گذرواژه بسته برای خروجی و ورود <input class="fb-pass" type="password" autocomplete="new-password" placeholder="حداقل ۱۲ نویسه"></label>
  <div class="fb-grid">
    <div class="fb-card">
      <h3>ساخت و خروجی</h3>
      <label>تکرار گذرواژه برای خروجی <input class="fb-repeat" type="password" autocomplete="new-password"></label>
      <button type="button" class="fb-export">ساخت و دانلود فول بکاپ</button>
    </div>
    <div class="fb-card">
      <h3>ورود و اعتبارسنجی</h3>
      <p>روی سرور مقصد، فایل OVLFULL و گذرواژه همان بسته را وارد کنید.</p>
      <input class="fb-file" type="file" accept=".ovlfull" aria-label="فول بکاپ">
      <button type="button" class="fb-upload">بارگذاری و بررسی</button>
    </div>
    <div class="fb-card fb-restore-card">
      <h3>بازیابی روی این سرور</h3>
      <p class="fb-target">در حال دریافت مشخصات مقصد…</p>
      <p class="fb-selection">بسته انتخاب نشده است.</p>
      <p>برای هر IP مبدأ، IP مقصد یا عبارت keep را وارد کنید. نگاشت فقط در فایل‌های تنظیمات شناخته‌شده اعمال می‌شود. رکوردهای دیتابیس و DNS نیازمند بررسی جداگانه هستند.</p>
      <div class="fb-mapping"></div>
      <label><input type="checkbox" class="fb-ack"> منبع بسته را می‌شناسم و از جایگزینی پنل و توقف موقت سرویس‌ها آگاه هستم.</label>
      <label>نام میزبان مقصد برای تأیید <input type="text" class="fb-confirm" autocomplete="off" dir="ltr"></label>
      <button type="button" class="fb-restore">پشتیبان‌گیری خودکار و بازیابی</button>
    </div>
  </div>
  <p class="fb-message" role="status"></p>
  <h3>بسته‌های رمزگذاری‌شده</h3><div class="fb-list"></div>
  <h3>گزارش مهاجرت</h3><div class="fb-logs" aria-live="polite"></div>
  <button type="button" class="fb-refresh">تازه‌سازی گزارش</button>
</section>
