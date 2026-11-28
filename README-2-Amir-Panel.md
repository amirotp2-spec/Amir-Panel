# Amir Panel — README 2
## راهنمای کامل نصب و راه‌اندازی

**Amir Panel** یک پنل Self-Hosted برای مدیریت Xray-core است و برای VLESS، VMess و Trojan، کاربران، Subscription، QR، ترافیک، Nodeها، Routing، Outbound، Backup و Audit Log طراحی شده است.

> سازنده: Amir

> این راهنما عمداً **Railway را پوشش نمی‌دهد** و روش‌های نصب روی سرور/کامپیوتر شخصی، Docker، Docker Compose، نصب Native، systemd، اجرای Xray جداگانه و حالت بدون مدیریت Xray را توضیح می‌دهد.

---

# 1. قبل از نصب

## سیستم پیشنهادی

نسخه‌ای که پروژه روی آن تست شده:

- Linux x86_64
- Debian 13
- Docker image بر پایه Alpine 3.20
- Xray-core v26.11.9

پروژه از نظر کد برای Linux arm64 و macOS نیز طراحی شده، ولی این پلتفرم‌ها در محیط اصلی پروژه به‌طور کامل Verify نشده‌اند.

**Windows به‌عنوان Server Platform توصیه نمی‌شود**؛ مسیر مدیریت پردازش آن در پروژه Verify نشده است.

## نیازمندی‌ها

### Docker
- Docker
- Docker Compose

### Native
- Go 1.24+
- Node.js 18+
- npm
- Xray-core در صورت استفاده از `child` یا `external`

---

# 2. سه حالت مدیریت Xray

متغیر اصلی:

```env
AP_XRAY_MANAGE=child
```

### حالت `child`

```env
AP_XRAY_MANAGE=child
```

خود Amir Panel پردازش Xray را اجرا، کنترل و Restart می‌کند.

این حالت برای Docker و سرور ساده پیشنهاد می‌شود.

### حالت `external`

```env
AP_XRAY_MANAGE=external
```

Xray را خودتان به‌صورت جداگانه اجرا می‌کنید؛ مثلاً با systemd.

پنل Config معتبر را تولید می‌کند و دستور موجود در:

```env
AP_XRAY_RESTART_CMD=
```

را برای Reload/Restart اجرا می‌کند.

### حالت `none`

```env
AP_XRAY_MANAGE=none
```

پنل فقط Config را تولید و Validate می‌کند و اجرای Xray کاملاً با خود شماست.

---

# 3. روش اول — Docker Compose

این روش برای بیشتر کاربران ساده‌ترین روش است.

## 3.1 نصب Docker

روی Debian/Ubuntu ابتدا Docker را نصب و فعال کنید.

بعد بررسی:

```bash
docker --version
docker compose version
```

باید هر دو دستور بدون خطا اجرا شوند.

## 3.2 دریافت پروژه

```bash
git clone https://github.com/amirotp2-spec/Amir-Panel.git
cd Amir-Panel
```

## 3.3 ساخت Environment

```bash
cp .env.example .env
```

برای شروع می‌توانی مقادیر پیش‌فرض را نگه داری.

**هیچ Secret واقعی را داخل GitHub Commit نکن.**

## 3.4 اجرای پنل

```bash
docker compose up -d --build
```

بررسی:

```bash
docker compose ps
```

لاگ:

```bash
docker compose logs -f
```

## 3.5 باز کردن پنل

روی همان سرور:

```text
http://127.0.0.1:8080
```

از کامپیوتر دیگر:

```text
http://SERVER-IP:8080
```

در اولین اجرا صفحه Initial Setup باز می‌شود.

**رمز پیش‌فرض وجود ندارد.**

اولین حساب Administrator را همان‌جا بساز.

---

# 4. نگهداری اطلاعات در Docker

اطلاعات مهم برنامه در `/data` قرار می‌گیرند.

پروژه باید `/data` را به Storage دائمی متصل کند.

نمونه:

```text
./data:/data
```

این مسیر را بی‌دلیل پاک نکن.

اگر کانتینر را حذف و دوباره Build کنی ولی `data` باقی بماند، دیتابیس و اطلاعات اصلی پنل باقی می‌مانند.

---

# 5. انتشار پورت‌های Inbound در Docker

پورت خود پنل:

```text
8080
```

پورت‌های Xray را باید متناسب با Inboundهایی که در پنل ساخته‌ای Publish کنی.

مثلاً:

```yaml
ports:
  - "8080:8080"
  - "443:443"
```

یا:

```yaml
ports:
  - "8080:8080"
  - "8443:8443"
```

بعد:

```bash
docker compose up -d
```

**فقط پورت‌هایی را باز کن که واقعاً در Config استفاده می‌شوند.**

---

# 6. روش دوم — Docker بدون Compose

اگر نمی‌خواهی Docker Compose استفاده کنی:

## Build

از ریشه پروژه:

```bash
docker build -t amir-panel .
```

## Run

```bash
docker run -d \
  --name amir-panel \
  --restart unless-stopped \
  -p 8080:8080 \
  -v "$(pwd)/data:/data" \
  amir-panel
```

بررسی:

```bash
docker ps
```

لاگ:

```bash
docker logs -f amir-panel
```

توقف:

```bash
docker stop amir-panel
```

شروع مجدد:

```bash
docker start amir-panel
```

حذف کانتینر:

```bash
docker rm -f amir-panel
```

قبل از حذف، مطمئن شو `/data` روی Host باقی مانده است.

---

# 7. روش سوم — نصب Native با install.sh

پروژه اسکریپت نصب آماده دارد.

ابتدا:

```bash
git clone https://github.com/amirotp2-spec/Amir-Panel.git
cd Amir-Panel
```

بعد:

```bash
chmod +x install.sh
sudo ./install.sh
```

اسکریپت سیستم‌عامل، معماری، Package Manager و Service Manager را تشخیص می‌دهد.

طبق طراحی پروژه، نصب‌کننده Non-Destructive است و قبل از عملیات مهم تأیید می‌گیرد.

محل نصب Binary:

```text
/usr/local/bin/amir-panel
```

---

# 8. اجرای Native بدون systemd

بعد از Build/Install می‌توان برنامه را مستقیم اجرا کرد.

Build دستی:

```bash
cd frontend
npm install
npm run build
```

سپس:

```bash
cd ../backend
CGO_ENABLED=0 go build -o amir-panel ./cmd/amir-panel
```

اجرای نمونه:

```bash
AP_DATA_DIR=/var/lib/amir-panel \
AP_WEB_DIR=../frontend/dist \
./amir-panel
```

پورت پیش‌فرض:

```text
8080
```

---

# 9. روش چهارم — Native + systemd

برای سروری که باید پنل بعد از Reboot خودکار اجرا شود، systemd مناسب است.

خود پروژه این گزینه را دارد:

```bash
sudo ./install.sh --with-service
```

اسکریپت ابتدا گزینه Service را پیشنهاد می‌کند.

بعد از نصب، وضعیت سرویس را بررسی کن:

```bash
systemctl status amir-panel
```

مشاهده Log:

```bash
journalctl -u amir-panel -f
```

Restart:

```bash
sudo systemctl restart amir-panel
```

Stop:

```bash
sudo systemctl stop amir-panel
```

Start:

```bash
sudo systemctl start amir-panel
```

Enable هنگام Boot:

```bash
sudo systemctl enable amir-panel
```

---

# 10. روش پنجم — Xray جداگانه + Amir Panel

اگر نمی‌خواهی پنل خودش Xray را مدیریت کند:

```env
AP_XRAY_MANAGE=external
```

در این مدل:

```text
systemd
   │
   └── Xray

Amir Panel
   │
   └── تولید و Validate Config
```

پنل Config را می‌نویسد و سپس دستور:

```env
AP_XRAY_RESTART_CMD=
```

را اجرا می‌کند.

**دستور Restart را متناسب با سیستم خودت تنظیم کن.**

مثلاً اگر سرویس Xray در سیستم با systemd اجرا می‌شود، دستور باید به همان Service Name اشاره کند.

بعد بررسی کن:

```bash
systemctl status xray
```

و:

```bash
journalctl -u xray -f
```

---

# 11. روش ششم — بدون مدیریت Xray

اگر می‌خواهی Amir Panel فقط یک Management/Config Panel باشد:

```env
AP_XRAY_MANAGE=none
```

در این حالت:

- پنل Config را تولید می‌کند.
- Config را Validate می‌کند.
- Xray را اجرا نمی‌کند.
- اجرای Xray کاملاً با شماست.

این روش برای محیطی مناسب است که Xray از قبل توسط سیستم دیگری مدیریت می‌شود.

---

# 12. نصب Xray برای حالت child

در حالت:

```env
AP_XRAY_MANAGE=child
```

پروژه می‌تواند Xray را در محیط Docker از طریق تنظیمات خودش تهیه و مدیریت کند.

در Docker، README پروژه مشخص کرده که در اولین Start، با:

```env
AP_DOWNLOAD_XRAY=1
```

Binary رسمی Xray داخل Volume دائمی `/data` قرار می‌گیرد.

اگر Xray را دستی نصب کرده‌ای، می‌توانی مسیر آن را با:

```env
AP_XRAY_BINARY=/path/to/xray
```

مشخص کنی.

مثال:

```env
AP_XRAY_BINARY=/usr/local/bin/xray
```

بررسی:

```bash
xray version
```

---

# 13. نصب روی VPS خام از صفر

برای یک VPS تازه:

## مرحله 1

وارد SSH شو:

```bash
ssh root@SERVER-IP
```

## مرحله 2

پروژه را بگیر:

```bash
git clone https://github.com/amirotp2-spec/Amir-Panel.git
cd Amir-Panel
```

## مرحله 3 — روش Docker

```bash
cp .env.example .env
docker compose up -d --build
```

یا Native:

```bash
sudo ./install.sh --with-service
```

## مرحله 4

پورت پنل را در Firewall/Security Group باز کن:

```text
TCP 8080
```

## مرحله 5

باز کن:

```text
http://SERVER-IP:8080
```

## مرحله 6

Administrator بساز.

---

# 14. نصب پشت Reverse Proxy

برای استفاده واقعی بهتر است پنل مستقیماً روی HTTP عمومی قرار نگیرد.

معماری پیشنهادی:

```text
Internet
   │
 HTTPS :443
   │
   ▼
Reverse Proxy
   │
   ▼
Amir Panel :8080
```

Reverse Proxy می‌تواند جلوی پنل قرار بگیرد.

در این حالت:

```env
AP_COOKIE_SECURE=true
```

را فعال کن.

همچنین URL عمومی Subscription را در Settings مطابق دامنه واقعی تنظیم کن.

---

# 15. HTTPS و دامنه

فرض کنیم:

```text
panel.example.com
```

به IP سرور اشاره می‌کند.

Reverse Proxy باید:

```text
https://panel.example.com
```

را به:

```text
http://127.0.0.1:8080
```

ارسال کند.

بعد:

```env
AP_COOKIE_SECURE=true
```

فعال شود.

**پنل را بدون Authentication و HTTPS روی اینترنت عمومی رها نکن.**

---

# 16. راه‌اندازی اولین Node

بعد از ورود:

```text
Nodes → Add Node
```

برای سرور محلی، Node محلی ایجاد می‌شود.

آدرس عمومی Node را تنظیم کن؛ این آدرس برای Share Linkها استفاده می‌شود.

مثلاً:

```text
server.example.com
```

---

# 17. ساخت اولین Inbound

برو:

```text
Inbounds → Add Inbound
```

پروتکل را انتخاب کن:

```text
VLESS
VMess
Trojan
```

سپس موارد موردنیاز را تعیین کن:

```text
Port
Transport
Security
TLS / Reality
SNI
```

برای Reality، گزینه Generate Keypair در UI وجود دارد.

---

# 18. Apply کردن Config

بعد از ساخت Inbound:

```text
Nodes → Apply Config
```

یا Apply مربوط به Inbound را بزن.

پنل قبل از تغییر Config:

1. Config را Render می‌کند.
2. Validation ساختاری انجام می‌دهد.
3. در صورت وجود Binary، `xray run -test` را اجرا می‌کند.
4. از Config قبلی Backup می‌گیرد.
5. Config جدید را به‌صورت Atomic می‌نویسد.
6. Xray را Restart/Reload می‌کند.
7. در حالت مدیریت‌شده، Stats API را بررسی می‌کند.

اگر Validation شکست بخورد، Config قبلی نباید بی‌دلیل overwrite شود.

---

# 19. ساخت Client

برو:

```text
Clients → Add Client
```

UUID به‌صورت خودکار تولید می‌شود.

اختیاری:

```text
Traffic Quota
Expiration
Enabled / Disabled
```

بعد Client را ذخیره کن.

---

# 20. گرفتن Config

از:

```text
Configurations
```

یا دکمه Config کنار Client استفاده کن.

امکانات:

- Share Link
- VMess JSON
- Copy
- Download
- QR

پروژه Share Link واقعی تولید می‌کند:

```text
vless://...
vmess://...
trojan://...
```

---

# 21. Subscription

برای Client یک Subscription Token ساخته می‌شود.

لینک معمولاً به شکل:

```text
/sub/<token>
```

است.

Subscription به‌صورت Dynamic تولید می‌شود؛ یعنی وضعیت فعلی Client و Config را منعکس می‌کند.

اگر Token لو رفت، از:

```text
Subscriptions → Rotate
```

برای چرخاندن Token استفاده کن.

Token Revoke شده دیگر نباید معتبر باشد.

---

# 22. Traffic و محدودیت حجم

پنل از Xray Stats API برای جمع‌آوری ترافیک استفاده می‌کند.

موارد قابل مشاهده:

- Upload
- Download
- Total
- Daily
- Weekly
- Monthly
- Per Client
- Per Inbound
- Per Node

اگر Client به Quota برسد یا Expire شود، سیاست Quota/Expiration اعمال می‌شود.

حالت پیش‌فرض Enforcement پروژه:

```text
disable_client
```

---

# 23. Nodeهای Remote

برای Remote Node:

```text
Nodes → Add Node
```

پنل برای Node Config را تولید و Validate می‌کند.

در طراحی فعلی، پنل Agent دائمی روی Remote Node نصب نمی‌کند.

Config مربوط به Node را از UI دریافت کن و روی همان Node قرار بده.

Health Check مربوط به Remote Node به API/Port قابل دسترس آن Node نیاز دارد.

---

# 24. Backup

قبل از تغییرات بزرگ:

```text
Backups → Create Backup
```

Backup شامل اطلاعاتی مثل:

```text
manifest.json
database.dump
xray/config.json
```

است.

Restore قبل از جایگزینی State فعلی، Safety Backup ایجاد می‌کند.

**فایل Backup را در محل عمومی قرار نده.**

---

# 25. Update پروژه

قبل از Update:

```text
Backups → Create Backup
```

و Backup را دانلود کن.

سپس نسخه جدید برنامه را جایگزین کن.

Migrationهای دیتابیس هنگام Start به‌صورت خودکار اجرا می‌شوند.

در نسخه‌های مختلف Schema، Restore را با نسخه ناسازگار انجام نده.

---

# 26. Update با Docker Compose

از داخل پروژه:

```bash
git pull
docker compose up -d --build
```

بررسی:

```bash
docker compose ps
```

لاگ:

```bash
docker compose logs -f
```

---

# 27. Update Native

ابتدا Backup بگیر.

بعد:

```bash
git pull
```

و دوباره:

```bash
sudo ./install.sh --with-service
```

یا Build دستی را تکرار کن.

بعد:

```bash
sudo systemctl restart amir-panel
```

بررسی:

```bash
systemctl status amir-panel
```

---

# 28. عیب‌یابی Docker

## کانتینر بالا نمی‌آید

```bash
docker compose ps
docker compose logs --tail=200
```

## پنل باز نمی‌شود

بررسی:

```bash
curl http://127.0.0.1:8080/healthz
```

اگر روی سرور جواب می‌دهد ولی از بیرون نه:

- Firewall
- Security Group
- Port Mapping
- Reverse Proxy

را بررسی کن.

## Xray پیدا نمی‌شود

```text
Xray binary not found
```

بررسی:

```bash
xray version
```

یا:

```env
AP_XRAY_BINARY=/path/to/xray
```

## Stats API آماده نیست

مقدار:

```env
AP_XRAY_API_PORT
```

را بررسی کن و Log مربوط به Xray را ببین.

---

# 29. عیب‌یابی Native

Build Backend:

```bash
cd backend
CGO_ENABLED=0 go build -o amir-panel ./cmd/amir-panel
```

Build Frontend:

```bash
cd frontend
npm install
npm run build
```

Test:

```bash
cd backend
go test ./...
```

Vet:

```bash
go vet ./...
```

---

# 30. بررسی سلامت سرویس

Health endpoint:

```text
/healthz
```

مثال:

```bash
curl http://127.0.0.1:8080/healthz
```

اگر پنل HTTPS است:

```bash
curl https://panel.example.com/healthz
```

---

# 31. اجرای Development

برای Backend:

```bash
make backend
```

برای Frontend:

```bash
make frontend
```

برای Test:

```bash
make test
```

برای Vet:

```bash
make vet
```

برای اجرای Development:

```bash
make run
```

---

# 32. نصب روی Linux ARM64

کد Backend Pure Go است و پروژه برای ARM64 طراحی شده، اما این معماری در محیط اصلی پروژه به‌طور کامل Verify نشده است.

قبل از استفاده Production:

```bash
uname -m
```

اگر خروجی:

```text
aarch64
```

بود، Build و Xray Binary سازگار با ARM64 را جداگانه Verify کن.

---

# 33. نصب روی macOS

از نظر Build Native، پروژه برای macOS طراحی شده است.

نیاز:

```text
Go 1.24+
Node.js 18+
npm
```

Build:

```bash
cd frontend
npm install
npm run build

cd ../backend
CGO_ENABLED=0 go build -o amir-panel ./cmd/amir-panel
```

اما مسیر کامل Xray Process Management روی macOS در محیط پروژه Verify نشده است.

---

# 34. Windows

Windows به‌عنوان Server Platform در پروژه Verify نشده است.

بنابراین برای Production پیشنهاد نمی‌شود.

اگر هدف فقط Development است، بهتر است از یک محیط Linux/VM/WSL متناسب با نیاز پروژه استفاده شود و مسیر Xray را جداگانه تست کنی.

---

# 35. اجرای فقط پنل بدون Xray

اگر هدف توسعه UI/API یا تولید Config است:

```env
AP_XRAY_MANAGE=none
```

در این حالت نیاز نیست پنل خودش Xray را اجرا کند.

این روش برای Development و محیط‌هایی که Xray توسط سرویس دیگری مدیریت می‌شود مناسب است.

---

# 36. اجرای Xray با Docker جداگانه

می‌توان Xray و Amir Panel را جدا کرد.

معماری:

```text
Container 1
Amir Panel
    │
    └── database / config

Container 2
Xray
    │
    └── config.json
```

در این حالت:

```env
AP_XRAY_MANAGE=external
```

و Restart Command باید مطابق Docker deployment شما تنظیم شود.

اگر پنل و Xray در Containerهای جدا هستند، مسیر فایل Config و شبکه بین Containerها را قبل از Production تست کن.

---

# 37. Remote Node بدون نصب پنل روی آن

لازم نیست روی همه سرورها خود Amir Panel را نصب کنی.

معماری:

```text
                ┌── Node 1 — Xray
Amir Panel ─────┼── Node 2 — Xray
                └── Node 3 — Xray
```

پنل مرکزی Config هر Node را مدیریت می‌کند.

برای Remote Node، Config از UI قابل دریافت است و باید روی Node مربوطه قرار گیرد.

---

# 38. پیشنهاد معماری برای Production

برای یک سرور شخصی:

```text
VPS
├── Reverse Proxy
├── Amir Panel :8080
├── Xray
└── /data
```

برای چند Node:

```text
                 ┌── VPS Node 1
                 │      └── Xray
Internet → Amir Panel
                 │
                 ├── VPS Node 2
                 │      └── Xray
                 │
                 └── VPS Node 3
                        └── Xray
```

---

# 39. امنیت Production

حتماً:

- HTTPS استفاده کن.
- `AP_COOKIE_SECURE=true` را پشت HTTPS فعال کن.
- Password قوی برای Administrator انتخاب کن.
- `.env` را Commit نکن.
- `/data` را عمومی نکن.
- Subscription Token را عمومی منتشر نکن.
- Backupها را خصوصی نگه دار.
- Portهای غیرضروری را باز نکن.
- Xray Stats API را روی اینترنت Publish نکن.
- بعد از اشتراک‌گذاری Subscription Token در صورت نیاز آن را Rotate کن.

---

# 40. Checklist نهایی

بعد از نصب این موارد را بررسی کن:

```text
[ ] Panel باز می‌شود
[ ] /healthz پاسخ می‌دهد
[ ] Initial Admin ساخته شده
[ ] Login کار می‌کند
[ ] Node ایجاد شده
[ ] Inbound ساخته شده
[ ] Config Validate شده
[ ] Xray Running است
[ ] Client ساخته شده
[ ] Share Link تولید شده
[ ] QR تولید شده
[ ] Subscription کار می‌کند
[ ] Traffic ثبت می‌شود
[ ] Quota/Expiration تست شده
[ ] Backup ساخته شده
[ ] Restore تست شده
[ ] HTTPS فعال است
[ ] Firewall بررسی شده
```

---

# 41. دستورات سریع

## Docker

```bash
git clone https://github.com/amirotp2-spec/Amir-Panel.git
cd Amir-Panel
cp .env.example .env
docker compose up -d --build
docker compose logs -f
```

## Native

```bash
git clone https://github.com/amirotp2-spec/Amir-Panel.git
cd Amir-Panel
chmod +x install.sh
sudo ./install.sh --with-service
```

## بررسی سرویس

```bash
systemctl status amir-panel
journalctl -u amir-panel -f
```

## تست Backend

```bash
cd backend
go test ./...
go vet ./...
```

---

# 42. نکته مهم درباره نسخه فعلی پروژه

Repository فعلی Amir Panel شامل:

```text
backend/
docker/
frontend/
Dockerfile
docker-compose.yml
.env.example
install.sh
Makefile
README.md
API.md
```

است و GitHub آن را به‌عنوان پروژه Go + React + SQLite/PostgreSQL و Docker-ready معرفی می‌کند.

برای نسخه فعلی، روش‌های اصلی و قابل اتکا:

1. Docker Compose
2. Docker + Dockerfile
3. Native با `install.sh`
4. Native با Build دستی
5. Native + systemd
6. `child` برای مدیریت داخلی Xray
7. `external` برای Xray جداگانه
8. `none` برای پنل بدون اجرای Xray
9. Remote Node با Config تولیدشده توسط پنل

Railway در این README عمداً مستند نشده است.

---

## لینک پروژه

Repository رسمی:

https://github.com/amirotp2-spec/Amir-Panel

---

## سازنده

**Amir**
