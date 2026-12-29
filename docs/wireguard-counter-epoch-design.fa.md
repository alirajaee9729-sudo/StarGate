# طراحی WireGuard Counter Epoch و Apply Journal

وضعیت: طراحی توسعه‌ای؛ این سند به‌تنهایی مجوز فعال‌سازی روی GER1/GER2 یا تغییر مسیر Accounting زنده نیست.

## اهداف و تضمین‌ها

1. تفکیک Config Revision از Applied Revision و Counter Epoch.
2. حفظ شمارنده‌های واقعی Kernel بدون حدس‌زدن Epoch از روی Counter Regression.
3. بازیابی امن پس از Crash در هر نقطه از Apply.
4. ثبت اتمیک رویدادهای Shadow و Outbox محلی.
5. عدم تغییر جدول users و مسیر Accounting فعلی تا Parity و مهاجرت جداگانه.

## هویت‌ها

- server_uuid: شناسه ثابت سرور در Registry.
- node_uuid: شناسه Agent.
- interface_identity: شناسه پایدار Interface؛ نام wg0 به‌تنهایی کافی نیست. ترکیب server_uuid، نام Interface و fingerprint کلید عمومی Interface استفاده شود؛ PrivateKey هرگز ذخیره یا لاگ نشود.
- peer_public_key_hash: SHA-256 کلید عمومی Canonical Base64.
- session_uuid: نسل نشست منطقی Peer.
- counter_epoch_uuid: نسل واقعی شمارنده Kernel.
- event_id: UUID پایدار رویداد برای idempotency.

Session و Counter Epoch مستقل‌اند؛ یک Session ممکن است در شرایطی بیش از یک Epoch داشته باشد.

## مدل وضعیت محلی

SQLite با WAL و synchronous=FULL، فایل فقط در دسترس root و روی filesystem محلی:

### node_state
- node_uuid (PK)
- server_uuid
- interface_identity
- node_boot_id
- desired_revision
- applied_revision
- last_verified_config_hash
- writer_generation
- updated_at

### apply_transactions
- transaction_id (PK)
- desired_revision
- target_config_hash
- previous_config_hash
- state: PREPARED | APPLYING | VERIFYING | RECOVERY_REQUIRED | APPLIED_VERIFIED | COMMITTED | FAILED
- before_snapshot_hash
- after_snapshot_hash
- created_at / applied_at / verified_at / committed_at
- error_code

### peer_kernel_state
PK: (interface_identity, peer_public_key_hash)
- present
- last_seen_boot_id
- last_rx / last_tx
- active_epoch_uuid
- confidence: confirmed | uncertain
- updated_at

### peer_counter_epochs
- epoch_uuid (PK)
- interface_identity
- peer_public_key_hash
- start_rx / start_tx
- last_rx / last_tx
- start_evidence
- state: active | closed | uncertain
- started_at / closed_at

### accounting_outbox
- event_id (PK)
- epoch_uuid
- payload
- payload_sha256
- state: pending | acknowledged | quarantined
- created_at / acknowledged_at

## Single Writer و Locking

یک lock واحد باید برای موارد زیر مشترک باشد:
- دریافت Desired Snapshot
- خواندن Kernel
- Apply کردن peers.conf
- بررسی پس از Apply
- ثبت Epoch و Outbox

در طول مهاجرت، ovl-wg-sync و wg-quick/ovl-wireguard می‌توانند Writerهای جداگانه باشند؛ بنابراین Agent جدید نباید فعال شود تا تمام مسیرهای تغییر Kernel تحت یک مالکیت و lock مشترک قرار گیرند. قفل فقط در Agent جدید کافی نیست. هر writer قدیمی باید در handoff کنترل‌شده حذف یا به همان lock متصل شود.

## Apply و Recovery

1. گرفتن lock و بررسی writer_generation.
2. گرفتن snapshot از Kernel با wg show و canonicalize کردن Peer set.
3. ساخت target config و اعتبارسنجی syntax، Interface و Peerها.
4. نوشتن PREPARED و before snapshot در SQLite transaction؛ fsync/commit.
5. تغییر state به APPLYING و اجرای wg syncconf.
6. خواندن مجدد Kernel و اعتبارسنجی Peer set و Interface identity.
7. ثبت after snapshot و VERIFYING.
8. برای Peerهایی که قبل و بعد حاضرند، Epoch حفظ می‌شود.
9. برای Peerهایی که با شواهد قابل اتکا از absent به present منتقل شده‌اند، Epoch جدید ساخته می‌شود.
10. ثبت Start Snapshot و Outbox در همان SQLite transaction.
11. ثبت applied_revision و COMMITTED و آزادسازی lock.

اگر فرایند بعد از Apply و پیش از COMMITTED متوقف شود، در شروع بعدی Journal و Kernel snapshot تطبیق داده می‌شوند. اگر تغییر واقعی Peer از شواهد قابل اثبات نباشد، state برابر uncertain می‌شود؛ هیچ Epoch یا Delta جدیدی حدس زده نمی‌شود.

### محدودیت اثبات

اگر Peer بین دو مشاهده حذف و دوباره اضافه شود و Kernel در نهایت همان Peer set را نشان دهد، snapshot نهایی به‌تنهایی وقوع transition را اثبات نمی‌کند. برای تضمین Epoch باید:
- Single Writer واقعی برقرار باشد؛
- Apply journal دقیقاً transitionهای اعمال‌شده را ثبت کند؛
- یا مشاهده معتبر absent در Kernel وجود داشته باشد.

تغییرات DB که قبل از Poll به حالت نهایی coalesce شوند، به‌تنهایی Epoch جدید نمی‌سازند؛ اگر Kernel Peer را حذف نکرده باشد، Counter Epoch نیز عوض نشده است.

## رویداد شروع Epoch و مصرف

Start معتبر شامل:
- event_id
- session_uuid
- counter_epoch_uuid
- interface_identity
- peer_public_key_hash
- rx_bytes و tx_bytes اولیه
- evidence = confirmed_peer_add
- observed_at

Start Snapshot باید بلافاصله پس از تأیید Peer حاضر در Kernel ثبت شود. اگر نتوان اثبات کرد شمارنده‌ها از صفر Epoch جدید شروع شده‌اند، Start فقط baseline است و مصرف قبل از baseline شارژ نمی‌شود. این سیاست محافظه‌کارانه از دوباره‌شماری جلوگیری می‌کند، ولی ممکن است فاصله قبل از اولین Snapshot را از دست بدهد؛ این trade-off باید در Parity صریحاً اندازه‌گیری شود.

Interim:
- فقط همان epoch_uuid را به‌روزرسانی می‌کند.
- هر دو Counter باید monotonic باشند.
- Delta = current - previous فقط در همان Epoch.
- کاهش Counter بدون Start/Epoch معتبر => quarantine و state=uncertain.
- Duplicate event_id با payload یکسان => acknowledge بدون اعمال مجدد.
- Duplicate event_id با payload متفاوت => conflict/security alert.

Stop فقط Epoch مربوطه را می‌بندد؛ نبود Peer یا stale handshake به‌تنهایی دلیل ساخت Stop قطعی نیست مگر سیاست legacy با observation evidence معتبر آن را تأیید کند.

## Receiver در OpenGate

Shadow receiver باید:
1. هویت node و server را از Registry حل کند؛ هویت ارسالی را trusted فرض نکند.
2. Event ID را با UNIQUE(node_uuid,event_id) deduplicate کند.
3. ردیف Epoch را با SELECT ... FOR UPDATE قفل کند.
4. session_uuid و peer identity را با registry/mapping معتبر بررسی کند.
5. monotonic بودن Counterها و وضعیت Epoch را کنترل کند.
6. فقط Shadow tables و Event Ledger را تغییر دهد.
7. هرگز users، data_usage، RADIUS یا Redis online membership را تغییر ندهد.
8. نتیجه observation_only=true را فقط پس از commit پایدار برگرداند.

## طرح جداول MariaDB پیشنهادی (صرفاً طراحی)

- ovl_wg_counter_epochs: UNIQUE(server_uuid,node_uuid,epoch_uuid)
- ovl_wg_counter_epoch_events: UNIQUE(node_uuid,event_id), FK/INDEX به epoch
- ovl_wg_epoch_quarantine: نگهداری رویدادهای مشکوک با علت و payload hash
- تمام جداول InnoDB؛ timestamps UTC؛ کلیدهای UUID و hash با طول ثابت.
- عدم اضافه‌کردن ستون یا trigger به users.

## مهاجرت بدون اختلال

مرحله A: فقط ساخت کد و تست محلی؛ هیچ Agent اجرا نمی‌شود.
مرحله B: تست MariaDB integration در محیط آزمایشگاهی با Crash injection.
مرحله C: shadow-only observation بدون Kernel write و بدون spool delivery؛ فقط پس از مجوز جداگانه.
مرحله D: Single Writer handoff در پنجره نگهداری با backup و rollback.
مرحله E: parity حداقل یک چرخه کامل reconnect/rekey/restart و مقایسه مصرف.
مرحله F: تصمیم مهاجرت Accounting با تأیید جداگانه.

## تست‌های اجباری

- Crash قبل از PREPARED، پس از PREPARED، پس از Apply، پس از Verify و پیش از Commit.
- Peer پایدار با Counter monotonic؛ هیچ Epoch جدیدی ساخته نشود.
- Peer حذف و اضافه واقعی؛ دقیقاً یک Epoch جدید.
- DB disable/enable coalesced بدون Kernel transition؛ Epoch حفظ شود.
- Node reboot و interface recreation؛ reconciliation بدون صفرکردن مصرف تاریخی.
- external writer/drift؛ quarantine و توقف تولید Delta.
- duplicate event و conflicting duplicate.
- outbox crash بین enqueue و ack.
- overflow و invalid public key / interface identity.
- MariaDB concurrent receiver transactions و deadlock retry.
- GER1 و GER2 جداگانه؛ بدون دست‌کاری مسیر زنده.

## معیار پذیرش

هیچ رویدادی بدون Epoch معتبر Delta ندارد؛ هیچ Epoch بدون evidence ایجاد نمی‌شود؛ هیچ رویداد تکراری دوباره‌شماری نمی‌شود؛ crash باعث حذف رویداد نمی‌شود؛ Shadow هرگز مسیر Accounting زنده را تغییر نمی‌دهد.
