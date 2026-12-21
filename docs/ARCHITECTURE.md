# Архітектура «Клітинки» на Laravel Go

Як влаштований код і куди що класти. **Що** будуємо — у [TUTORING_PLAN.md](TUTORING_PLAN.md),
**в якому порядку** — у [IMPLEMENTATION_PLAN.md](IMPLEMENTATION_PLAN.md), правила коду
для агентів — у скілах `.claude/skills/klitynka-*`. API фреймворка (бета) — лише з
документації встановленої версії: `sh .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.

## Один процес, три ролі

Застосунок — один Go-бінарник. Той самий образ запускається трьома способами:

| Процес | Команда | Що робить |
|---|---|---|
| вебсервер | `./app` | HTTP, сторінки Inertia, `/up` |
| черга | `./app queue:work` | листи, сповіщення, важкі дії з таблиці `jobs` |
| планувальник | `./app schedule:work` | нагадування про дедлайни, тижневий лист батькам (`commands/schedule.go`) |

Поруч — PostgreSQL 16, S3-сумісне сховище (MinIO локально) і SMTP (Mailpit локально,
Brevo у продакшні). Redis не потрібен: сесії, кеш і черга живуть у PostgreSQL.

## Потік запиту

```
браузер ── Inertia ──► routes/web.go ──► middleware (сесія, auth, CSRF, Inertia share)
                                    │
                                    ▼
                         handlers/<ресурс>.Метод(r)
                           1. r.Validate[Input]()           ← структура вводу з Rules()
                           2. policies / auth.Authorize     ← хто може
                           3. actions/<домен>.Дія(ctx, …)   ← одна бізнес-дія
                           4. inertia.Render / redirect     ← props сторінки або редірект
                                    │
                                    ▼
                         resources/js/pages/<Розділ>/<Назва>.jsx
```

- **GET** рендерить сторінку: `inertia.Render("Courses/Show", props)`. Props — окрема
  структура під сторінку, не модель цілком: правильні відповіді, чужі учні й службові
  поля туди не потрапляють.
- **POST/PUT/DELETE** виконує дію і робить редірект (`web.Back().With("status", …)`,
  `web.RedirectRoute`). Помилка правила або бізнес-помилка (`web.Invalid("поле", "код")`)
  повертає користувача на форму, і текст стає біля поля.
- Обробник лише зі стандартними діями ресурсу (`Index`, `Show`, `Create`, `Store`, `Edit`,
  `Update`, `Destroy`). Нестандартна дія — окремий ресурс: «опублікувати завдання» =
  `assignmentpublications.Store`.

## Теки

| Тека | Що там |
|---|---|
| `routes/web.go` | усі маршрути сторінок і дій; групи за middleware |
| `handlers/<ресурс>/` | обробники: валідація, права, виклик дії, відповідь |
| `actions/<домен>/` | бізнес-дії, одна функція на дію, приймає `ctx` (з G2) |
| `policies/` | хто що може з моделлю (`auth.Ability`) — глобальна роль + роль у курсі (з G3) |
| `access/` | глобальні ролі й права, `Seed`, `HasRole`, `Can` — заміна spatie/permission |
| `models/` | моделі таблиць зі звʼязками; `enums.go` — переліки як іменовані рядки |
| `database/migrations/` | міграції лише вперед, реєстрація в `migrations.go` |
| `database/factories/`, `database/seeders/` | фабрики для тестів; сидери `permissions` і `demo` |
| `channels/`, `notifications/`, `mails/` | дзвіночок (власний канал у `notifications`), сповіщення, листи й SMTP |
| `commands/` | консольні команди й розклад |
| `bootstrap/` | збирання застосунку: middleware, спільні props, диски, пошта; **лише тут читається env** |
| `resources/js/` | `pages/`, `layouts/` (гостьовий, застосунок, адмінка), `components/`, `utils/`, `i18n/errors.uk.js` |
| `tests/feature/` | `go test`; назви сценаріїв — як у PHP-тестах |
| `scripts/` | службові скрипти (звірка схеми з PHP) |

## Дані

- Схема — та сама, що в PHP-версії (`2026_12_18_000001_create_domain_tables`), щоб дані
  переїхали без перетворень. `make schema-compare PHP_DB=…` звіряє колонки, індекси й
  ключі; розходитися можуть лише назви обмежень і таблиці замінених пакетів.
- Час — `timestamp(0)` без часового поясу, у UTC (`DB_TIME_PRECISION=0`), як у PHP.
- Замість пакетів PHP — свої таблиці: `roles`/`permissions`/`role_permissions`/`user_roles`
  (spatie/permission), `attachments` (medialibrary), `notifications` (канал `database`).
  Системна шкала оцінювання — рядок `grading_scales` без власника з найменшим `id`.
- Розділ «Цікаві задачі» (G10) PHP-еталона не має, його таблиці — лише тут: `puzzles`
  (умова, `answer_type` + `answer_spec` як у `problems`, складність 1–3, статус),
  `puzzle_attempts` (кожна відповідь), `puzzle_solves` (перша правильна; унікальна пара
  головоломка + учень — зірки даються один раз), `user_badges` (перелік відзнак — у коді,
  `actions/puzzles/badges.go`), `bonus_lessons` (унікальна пара учень + позначка зірок),
  `app_settings` (ключ — значення; поки що лише поріг бонусного заняття).
- Файли: диск `media` (внутрішня адреса сховища) для запису, `media_public` — для
  підписаних посилань на 15 хвилин. Назви файлів генеруємо самі, не з імені завантаження.

## Транзакції й гонки

- Дія, що пише більше одного рядка або читає-перевіряє-пише, — у `db.Transaction(ctx, …)`.
- Блокування: `LockForUpdate()` / `SharedLock()` на `model.Query` або `db.Table`;
  `FOR NO KEY UPDATE` — лише сирим `db.Select`. Порядок блокувань завжди
  здача → курс, щоб не ловити взаємоблокувань.
- Відповідь на головоломку (`puzzles.Submit`) блокує рядок учня (`users … FOR NO KEY
  UPDATE`): зірки, відзнаки й бонусне заняття рахуються з підсумків учня, тож дві
  відповіді одного учня йдуть по черзі, навіть на різні головоломки.
- Унікальні ключі — останній захист від подвійного запису: `db.IsUniqueViolation(err)`
  перетворюємо на `web.Invalid` з кодом, як у PHP.
- Усе зовнішнє (лист, сповіщення, видалення файлу) — після коміту: `db.AfterCommit` або
  черга (вона сама чекає коміту).
- У `go test` кожен тест — одна транзакція, яку не комітять: справжню конкуренцію й
  `AfterCommit` там не перевірити. Гонки перевіряють окремі команди на кшталт `prototype:locks`.

## Спільні props

Кожна сторінка отримує (`bootstrap/app.go`, `share`): `name`, `auth.user`, `auth.roles`,
`auth.permissions`, `notifications.unread`, `status`; одноразові повідомлення — у
`usePage().flash` (`toast`, `error`) через `inertia.Flash`. Меню будується з ролей і прав,
але доступ завжди перевіряє сервер.

## Помилки

`inertia.Middleware{ErrorPage: "Error"}` рендерить 403, 404, 419, 429 і 500 сторінкою
`Error.jsx` українською. Сервер віддає англійські коди помилок полів, фронтенд перекладає
їх через `resources/js/i18n/errors.uk.js` — кожен новий код `web.Invalid` додається туди.

## Запуск і перевірки

`make help` — усі команди. `make dev` — розробка з гарячим перезавантаженням, `make start` —
усе в Docker. `make check` повторює CI (`.github/workflows/ci.yml`): `gofmt`, `go vet`,
`go test`, `npm run check`, `npm run test`, `npm run build`, збирання образу під arm64.
