# Деплой «Клітинки»: Oracle Cloud + `.pp.ua` + GitHub Actions

Рішення замовника від 2026-12-12 (`docs/TUTORING_PLAN.md`): сервер — безкоштовна машина
Oracle Cloud (Always Free, ARM Ampere A1), домен — `.pp.ua`, автодеплой — GitHub Actions
по SSH після зеленого CI, файли — Oracle Object Storage, пошта — Brevo. Чекліст — розділ G9
`docs/IMPLEMENTATION_PLAN.md`.

Цей документ замінює `docs/DEPLOY.md` PHP-версії (`workshop`). Акаунт Oracle, ключі SSH,
stack-и Resource Manager і скрипт автоспроб `try-launch.sh` — ті самі; міняється лише те,
що запускається на машині.

## Стан на 2026-12-19

- ✅ Акаунт Oracle Cloud (`eu-frankfurt-1`), ключ SSH `~/.ssh/klitynka_oracle` на Mac власника.
- ✅ Домен **`klitynka.pp.ua`** зареєстровано в NIC.UA 2026-12-19 (безкоштовно, на 1 рік,
  замовлення 2915559) і активовано кодом з SMS. DNS — «Парковий NS» NIC.UA; записів ще
  немає, бо немає IP сервера.
- ⏳ **Машини ще немає.** Автоспроби (`klitynka-vm`, лог `~/.klitynka-launch/launch.log`)
  з 15.12 отримують у всіх трьох зонах Франкфурта «Out of host capacity», а після серії
  спроб — «Too many requests» (пауза 60 хв). Нічого не створено й не списано.
- ✅ Усе, що не потребує сервера, готове в репозиторії (етап A нижче) і перевірене
  локальним запуском прод-стеку.
- ✅ Фінальні `/code-review` і `/security-review` пройдено (2026-12-19), дві помилки
  `deploy.sh` виправлено, вразливостей не знайдено.

---

## Що перевірено, а що — ні

Чесний перелік: усе, що позначено ❌, вперше запрацює лише на справжній машині, і саме
там чекаємо сюрпризів. Етап G нижче — це й є перевірка цих пунктів.

**✅ Перевірено локально** (прод-Compose на Mac з ARM, `APP_ENV=production`):

- образ збирається, міграції й сидер ролей проходять, демо-сидер у production відмовляється;
- сайт за Caddy: вхід, кабінети всіх ролей, адмінка, MathLive і KaTeX без помилок CSP;
- чужий `Host` → 400, заголовки безпеки на місці, `Server` і `Via` приховано;
- файли через S3 API (MinIO): малюнок задачі за підписаним посиланням;
- лист скидання пароля йде через воркер черги з адресою `APP_URL` (Mailpit);
- `pg_dump` → `pg_restore` повертає видалений рядок; перезапуск контейнерів — сайт піднімається;
- навантаження: 30 учнів одночасно входять і здають — 0 помилок (на 1 ядрі ~11 с на всіх);
- з `deploy.sh` окремо: перевірка `/up` через локальний Caddy (і з доменом, якого немає
  в DNS) та `caddy reload` після перестворення контейнера;
- порівняння з PHP-версією в браузері — тексти й поведінка збігаються.

**❌ Ще не перевірено — потрібен сервер чи справжні акаунти:**

| Що | Чому не перевірено | Як перевіримо |
|---|---|---|
| Збірка образу на самій машині Oracle (1–2 ядра) | Машини немає | Перший `deploy.sh`; дивимось час і памʼять збірки фронтенду |
| `deploy.sh` від початку до кінця: `git fetch`/`checkout`, відкат на справжній попередній образ, прибирання старих образів | Локально він стер би незакомічену роботу (`checkout --force`), тож кроки відтворено вручну | Перший деплой, потім навмисно зламаний коміт — має відкотитись |
| Сертифікат Let's Encrypt, `http` → `https`, HSTS, HTTP/3 | Потрібні домен і відкриті 80/443 | Етап G, перший пункт |
| DNS `klitynka.pp.ua` | Домен зареєстровано 2026-12-19, але запису `A` ще немає — немає IP сервера | Етап C, пункт 3 |
| Oracle Object Storage | Перевірено лише MinIO; в Oracle свій формат адреси й ключів | Завантажити малюнок і фото відповіді, відкрити з телефона |
| Пошта Brevo: SMTP 587 зі STARTTLS, SPF/DKIM, чи не потрапляє в спам | Локально Mailpit без шифрування; власний транспорт STARTTLS із живим сервером не працював | Реєстрація на справжню скриньку (Gmail, ukr.net) |
| Вхід через Google з продакшн-клієнтом | Потрібен ваш акаунт Google Cloud і справжній домен | Етап E, потім вхід у браузері |
| Автодеплой GitHub Actions: запуск після CI, секрети, обмежений ключ SSH | Нема куди деплоїти | Етап F, «Run workflow», потім push у main |
| `backup.sh` із завантаженням у бакет і cron | Немає бакета Oracle | Запустити вручну, знайти файл у бакеті, відновитись із нього |
| Нагадування про дедлайн і тижневий лист батькам «наживо» | Локально розклад запускався, але добу ніхто не чекав | Завдання з дедлайном на завтра — лист має прийти за добу |
| `sudo reboot` справжньої машини, «простійна» машина Oracle | Машини немає | Етап G; стежити за Monitoring перший тиждень |
| Навантаження на справжній машині | Машини немає | `scripts/loadtest.py` з Mac на сервер |
| Трасування OTLP, UptimeRobot | Не налаштовано (необовʼязкове) | За бажанням після запуску |
| «Умови» й «Політика» | Позначки `[…]` не заповнені | Етап H, з юристом |

---

## 1. Що потрібно від вас

Ці кроки робить людина: агент не реєструє акаунти, не вводить карток, паролів і кодів.

| Що | Навіщо | Примітки |
|---|---|---|
| Машина Oracle **VM.Standard.A1.Flex** | Сервер | Ubuntu 24.04 (не Minimal), 1–2 OCPU / 6–12 ГБ, диск 100 ГБ. Параметри й stack-и — у `DEPLOY.md` PHP-версії, розділ «Стан» |
| Домен **`klitynka.pp.ua`** | Адреса сайту | Привʼязаний до українського номера телефону; дані власника публічні |
| Акаунт **Brevo** | Пошта | 300 листів на день, без картки; домен підтверджується записами SPF і DKIM |
| **Google Cloud Console** — продакшн-клієнт OAuth | Вхід через Google | Redirect URI `https://klitynka.pp.ua/auth/google/callback` |
| **Налаштування репозиторію GitHub** | Секрети автодеплою | Ключ SSH і адреса сервера — у Secrets, не в коді |

---

## 2. Як влаштовано

```
Інтернет ──HTTPS──▶ Caddy (web) — сертифікат Let's Encrypt сам, http → https
                     └─ усе → app:8000 (бінарник Go: сторінки Inertia, адмінка, /build, /up)

   app       (./app)                — сайт і адмінка
   queue     (./app queue:work)     — листи, сповіщення, перерахунок оцінок
   scheduler (./app schedule:work)  — нагадування про дедлайн, лист батькам
   postgres  (том на диску машини, порт назовні закритий)
   Файли ──S3 API──▶ Oracle Object Storage (docs/STORAGE.md)
   Пошта ──SMTP 587 + STARTTLS──▶ Brevo
```

Один образ `klitynka-go:<коміт>` (`Dockerfile`: distroless, лише бінарник і `public/`)
запускає і сайт, і воркер, і розклад. PHP-версії потрібні були два образи (php-fpm і Caddy
зі статикою) — тут Caddy береться офіційний, а статику віддає сам застосунок.

| Локально | На сервері |
|---|---|
| `laravel dev` з гарячим перезавантаженням або `make start` | Образ із вбудованим кодом (`deploy/docker-compose.prod.yml`) |
| Vite dev-сервер | Зібрані файли в `public/build` усередині образу |
| Mailpit | Brevo (SMTP) |
| MinIO у контейнері | Oracle Object Storage |
| `APP_ENV=local`, `APP_DEBUG=true` | `APP_ENV=production`, `APP_DEBUG=false` (задає Compose) |

**Що вмикає продакшн у самому Laravel Go:** відповідь лише на хост з `APP_URL`
(`TrustHosts`), `X-Frame-Options` і `nosniff`, підтвердження `migrate`/`db:seed` без
`--force`, обовʼязкові змінні `MEDIA_*`. Застосунок довіряє `X-Forwarded-*` від Caddy
(`TRUSTED_PROXIES=*` у Compose): порт застосунку не опубліковано, тож викликати його
може лише Caddy. Так ліміти запитів рахуються за адресою відвідувача, а кука сесії
ставиться з `Secure`.

**Заголовки Caddy** (`deploy/caddy/Caddyfile`): HSTS, `Referrer-Policy`, CSP (`script-src 'self'`;
фото — з `MEDIA_PUBLIC_ENDPOINT` і аватари Google), ліміт тіла запиту 13 МБ, вічний кеш
для `/build/assets/*`, без заголовка `Server`.

---

## 3. Кроки переносу

Позначки: 👤 — робите ви, 🤖 — готує агент у репозиторії.

### Етап A. Підготовка в репозиторії — 🤖 ✅

| Файл | Навіщо |
|---|---|
| `Dockerfile` | Збірка фронтенду (Node) → крос-компіляція Go під `TARGETARCH` → distroless `nonroot` |
| `deploy/docker-compose.prod.yml` | `app`, `queue`, `scheduler`, `web` (Caddy), `postgres`; змінні — з `.env` |
| `deploy/caddy/Caddyfile` | HTTPS, заголовки безпеки, кеш статики, проксі до застосунку |
| `deploy/deploy.sh` | Деплой на сервері (розділ 4) |
| `deploy/backup.sh` | Нічна копія бази (розділ 5) |
| `.github/workflows/deploy.yml` | Автодеплой після зеленого CI; вимкнений, поки `DEPLOY_ENABLED` ≠ `true` |
| `.env.production.example` | Усі змінні сервера з поясненнями, без значень |
| `commands/create_admin.go` | `./app admin:create` — перший адміністратор |
| `bootstrap/app.go` | `TRUSTED_PROXIES` — довіра до Caddy |
| `.dockerignore` | У образ не потрапляють `.env*`, `node_modules`, `deploy/` |

Перевірено локально (Mac з Apple Silicon — та сама архітектура ARM, що й машина Oracle):
образ збирається, міграції й сидер ролей проходять, сторінки відкриваються через Caddy
без помилок CSP, `/up` відповідає, воркер шле листи (див. журнал G9 у плані).

### Етап B. Акаунти й домен — 👤

1. ✅ Домен `klitynka.pp.ua` — NIC.UA, 2026-12-19, замовлення 2915559, активовано кодом з
   SMS (форма `apu.drs.ua`; у вбудованому браузері агента її не пропускає перевірка
   Cloudflare — відкривати у звичайному браузері). Термін — 1 рік; продовження безкоштовне,
   але підтверджується новим кодом з SMS, відкривається за ~2 місяці до кінця терміну
   (нагадування — жовтень 2027).
2. Brevo: додати домен, внести записи SPF і DKIM, створити SMTP-ключ.

### Етап C. Сервер — 👤 з інструкцією агента

1. Машина — коли `klitynka-vm` повідомить про успіх (або вручну через stack). Призначити
   ephemeral публічну IP (Attached VNICs → IPv4 Addresses → Edit).
2. Відкрити порти 80 і 443: у Security List мережі Oracle **і** у файрволі Ubuntu.
3. DNS: `A klitynka.pp.ua → публічна IP машини`. У NIC.UA: «Сервери імен (NS)» →
   `klitynka.pp.ua` → додати запис типу `A`, імʼя `@`, значення — IP. Перевірка з Mac:
   `dig +short A klitynka.pp.ua`.
4. На машині (з Mac: `ssh -i ~/.ssh/klitynka_oracle ubuntu@<IP>`):
   ```bash
   sudo iptables -I INPUT 6 -p tcp --dport 80 -j ACCEPT
   sudo iptables -I INPUT 6 -p tcp --dport 443 -j ACCEPT
   sudo iptables -I INPUT 6 -p udp --dport 443 -j ACCEPT
   sudo netfilter-persistent save
   sudo apt-get install -y unattended-upgrades
   curl -fsSL https://get.docker.com | sudo sh        # Docker і Compose
   sudo adduser --disabled-password --gecos '' deploy
   sudo usermod -aG docker deploy
   sudo -iu deploy
   ssh-keygen -t ed25519 -f ~/.ssh/github_read -N ''  # .pub → GitHub → Settings → Deploy keys (read-only)
   printf 'Host github.com\n  IdentityFile ~/.ssh/github_read\n' >> ~/.ssh/config
   git clone git@github.com:fastnettx/klitynka-go.git ~/klitynka
   ```
   Група `docker` фактично дорівнює root — тому окремий користувач і ключ деплою, який
   уміє лише запускати `deploy.sh` (етап F).

### Етап D. Сховище й пошта — 👤

1. Бакети `klitynka` і `klitynka-backups`, Customer Secret Key (`docs/STORAGE.md`).
2. SMTP-ключ Brevo.

### Етап E. Перший запуск — 👤 разом з агентом

```bash
cd ~/klitynka
cp .env.production.example .env && chmod 600 .env
nano .env                                    # DB_PASSWORD: openssl rand -hex 24
alias dc='docker compose -f deploy/docker-compose.prod.yml --env-file .env'
dc build app
dc run --rm --no-deps app key:generate --show   # → APP_KEY у .env
deploy/deploy.sh                             # міграції, ролі, запуск, перевірка /up
dc run --rm app admin:create                 # імʼя, пошта, пароль — вводите ви
```

- `key:generate --show` лише друкує ключ; без `--show` він спробував би записати `.env`
  усередині контейнера.
- **`db:seed demo` на сервері нічого не створить** (сидер відмовляється поза `local` і
  `testing`): демо-акаунти мають публічний пароль.
- Google: продакшн-клієнт OAuth, redirect URI `https://klitynka.pp.ua/auth/google/callback`,
  consent screen із посиланнями на «Умови» й «Політику».

### Етап F. Автодеплой — 👤 секрети, 🤖 workflow

1. Окремий ключ SSH для деплою (на Mac: `ssh-keygen -t ed25519 -f ~/.ssh/klitynka_deploy -N ''`).
   Публічну частину — у `~deploy/.ssh/authorized_keys` на сервері **з обмеженням**:
   ```
   restrict,command="/home/deploy/klitynka/deploy/deploy.sh" ssh-ed25519 AAAA… klitynka-deploy
   ```
   Workflow передає хеш коміту, і `deploy.sh` бере його з `SSH_ORIGINAL_COMMAND` (лише
   `[0-9a-f]{7,40}` або `origin/main`).
2. GitHub → Settings → Environments → `production`; Secrets and variables → Actions:
   - секрети `DEPLOY_HOST`, `DEPLOY_USER` (`deploy`), `DEPLOY_SSH_KEY` (приватна частина
     `klitynka_deploy`), `DEPLOY_KNOWN_HOSTS` (вивід `ssh-keyscan -t ed25519 <IP>`, звірений
     з відбитком із консолі машини);
   - змінна `DEPLOY_ENABLED` = `true`. Без неї workflow пропускається.
3. Перший автодеплой: Actions → Deploy → Run workflow.

### Етап G. Перевірка (ручна, `klitynka-verify`)

- `https://` з дійсним сертифікатом, `http` переадресовує, `/up` відповідає 200.
- Реєстрація поштою: лист підтвердження приходить на справжню скриньку, не в спам.
- Вхід через Google.
- Повний сценарій: курс → завдання → здача з телефона з фото → перевірка → оцінка →
  журнал → батьки бачать.
- Нагадування й сповіщення приходять (воркер і розклад працюють).
- Сторінка помилки без подробиць (`APP_DEBUG=false`).
- `sudo reboot` → сайт піднімається сам (`restart: unless-stopped`).
- Відновлення бази з копії (розділ 5).

### Етап H. Перед відкриттям для людей

- Заповнити позначки `[…]` в «Умовах» і «Політиці», показати юристу.
- `/code-review` і `/security-review` продакшн-конфігурації — ✅ 2026-12-19; повторити,
  якщо на сервері щось у ній зміниться.
- Навантажувальна перевірка: 30 учнів одночасно здають роботу (план G9, крок 7) —
  ✅ локально, повторити на сервері.
- Рішення замовника: ліміт 30 входів на хвилину з однієї адреси (як у PHP). Клас за одним
  шкільним Wi-Fi може в нього впертися.
- `task-tracker` (`workshop`) — в архів.

---

## 4. Автоматичний деплой

```
push у main ──▶ CI (gofmt, vet, тести Go, lint і тести фронтенду, збірка образу arm64)
                    └─ зелений ──▶ deploy.yml ── SSH ──▶ deploy/deploy.sh <коміт>
```

- Деплоїться саме той коміт, що пройшов CI (`head_sha` події), а не «що зараз у main».
- Образ збирається **на сервері**: так не потрібен реєстр образів і його ключі. Go
  крос-компілює без емуляції, тож збірка на 1–2 ядрах ARM займає кілька хвилин.
- `deploy.sh`: код → образ із тегом коміту → `migrate --force` → `db:seed permissions --force`
  (набір ролей і прав — з коду, ідемпотентно) → перестворення `app`, `queue`, `scheduler`
  → `caddy reload` (з повторами до 10 с: щойно створений Caddy піднімається кілька секунд)
  → перевірка `/up` хвилину. `/up` перевіряється через Caddy на самій машині з тим самим
  доменом і сертифікатом — тож не залежить від DNS (на першому деплої запис ще
  поширюється) і від того, чи пускає хмара машину на її ж публічну IP.
- **Міграції до перезапуску**: якщо міграція впаде, старі контейнери працюють далі.
- **Автоматичний відкат**: якщо перезапуск не вдався або нова версія не відповідає на `/up`, контейнери повертаються
  на попередній образ, а деплой завершується з помилкою (workflow червоний). На диску
  лишаються два останні образи. Базу відкат не чіпає, тож міграція має бути сумісна з
  попереднім кодом: додати колонку — так; перейменувати чи видалити — наступним релізом.
- Воркер черги перестворюється (на SIGTERM дочікується поточних завдань,
  `stop_grace_period: 90s`), тож окремий `queue:restart` не потрібен.
- Вручну на сервері: `deploy/deploy.sh` (свіжий `origin/main`) або `deploy/deploy.sh <коміт>`
  — так само відкочуються на будь-яку попередню версію.
- Хвилина простою під час перезапуску допустима.

---

## 5. Резервні копії

- **База:** щоночі `deploy/backup.sh` (cron користувача `deploy`) → `pg_dump` у стисненому
  форматі → бакет `klitynka-backups`, тека `db/`. Зберігання 14 днів — правило життєвого
  циклу бакета. Локально лишаються 3 останні копії (`~/klitynka-backups`, `chmod 700`).
  ```
  30 3 * * * $HOME/klitynka/deploy/backup.sh >> $HOME/klitynka-backup.log 2>&1
  ```
- **Відновлення** (з локальної копії чи завантаженої з бакета):
  ```bash
  dc stop app queue scheduler
  dc exec -T postgres sh -c 'pg_restore --clean --if-exists --no-owner -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < klitynka-….dump
  dc up -d app queue scheduler
  ```
- **Файли** лежать в Object Storage поза машиною; від випадкового видалення — версіонування
  бакета (за бажанням).
- **Диск машини:** 5 безкоштовних резервних копій томів Oracle — щотижнева копія за розкладом.
- Копія, з якої ніхто не відновлювався, — не копія: відновлення — обовʼязковий пункт етапу G.

---

## 6. Журнал помилок і нагляд

- Логи — у вивід контейнерів: `dc logs -f app queue scheduler` (ротація 5 × 10 МБ).
- Трасування й помилки — будь-який приймач OTLP (напр. Sentry):
  `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` і `OTEL_EXPORTER_OTLP_TRACES_HEADERS` у `.env`.
- Доступність — безкоштовний UptimeRobot на `https://klitynka.pp.ua/up`.

---

## 7. Ризики

| Ризик | Що робимо |
|---|---|
| «Out of host capacity» під час створення машини | Автоспроби `klitynka-vm` двічі на годину; менша форма 1 OCPU / 6 ГБ теж підходить (застосунок Go займає десятки МБ) |
| Oracle змінює безкоштовні ліміти | Копії бази й файли — поза машиною: переїзд на інший VPS — це `.env` і `deploy.sh` |
| Oracle забирає «простійну» машину (7 днів CPU, мережа й памʼять нижче 20%) | Стежити за Monitoring; за потреби — більший `shared_buffers` Postgres |
| Домен `.pp.ua` привʼязаний до телефону | Записати, на чий номер оформлено; номер має бути доступний для продовження |
| Ліміт Brevo (300 листів на день) | Стежити в панелі Brevo; запасний — Resend (транспорт є у фреймворку) |
| Порт 25 закритий у хмарі | Пошта йде через 587 — не заважає |
| Сервер обслуговує одна людина | `unattended-upgrades`, UptimeRobot, автодеплой із відкатом |
