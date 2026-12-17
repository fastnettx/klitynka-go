---
name: klitynka-backend
description: Використовуй, коли додаєш або змінюєш будь-що на Go в «Клітинці» — маршрут, обробник, структуру вводу, дію, модель, політику, міграцію, сидер, команду, лист, сповіщення чи тест. Конвенції бекенду (Laravel Go + Inertia) — потік маршрут → обробник → r.Validate → дія → модель → props сторінки, одна дія = одна функція, права в політиках, транзакції з блокуваннями, тест на кожен маршрут.
---

# Бекенд «Клітинки» на Laravel Go

Laravel Go `0.x` (`go.laravel.com`), Go 1.27, PostgreSQL 16, Inertia v3. Один
застосунок: сервер віддає сторінки Inertia, а не JSON API. Сесії замість токенів,
CSRF із коробки. Корінь застосунку — корінь репозиторію.

Що будуємо й у якому порядку: `docs/TUTORING_PLAN.md` (модель, правила) і
`docs/IMPLEMENTATION_PLAN.md` (чекліст і таблиця «Як PHP-шари лягають на Laravel Go»).
Перед роботою знайди свій крок у чеклісті. Еталон поведінки — PHP-код у `../workshop`:
перш ніж писати дію, прочитай відповідний `…Service.php` і його тест.

> **API — лише з документації встановленої версії.** Фреймворк у беті й ламає API
> щотижня. Шлях до документації дає
> `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`; читай потрібний `*.md`
> (`routing`, `validation`, `models`, `queries`, `authorization`, `testing`…). Скіли
> фреймворка (`database-and-models`, `validation-and-input` тощо) — довідка з API,
> цей скіл — наші правила поверх неї.

## Потік запиту

```
routes/web.go          маршрут + middleware (auth.Authenticate{}, ліміти)
  → handlers/<ресурс>  обробник: r.Validate[T](), auth.Authorize, один виклик дії
  → actions/<домен>    дія: бізнес-логіка, db.Transaction, блокування
  → models             модель
  ← inertia.Render     props сторінки (GET)  /  web.Back(), web.RedirectRoute (POST/PUT/DELETE)
```

`GET` малює сторінку: `inertia.Render("Courses/Show", inertia.Props{...})`. Дії, що
змінюють дані, відповідають редіректом із флешем: `web.Back().With("status", "…")`.

## Де що лежить

| Що | Шлях | Приклад |
|---|---|---|
| Маршрути | `routes/web.go` | групи `auth.RedirectIfAuthenticated{}` / `auth.Authenticate{}` |
| Обробник | `handlers/<ресурс>/` | `handlers/socialaccounts/socialaccounts.go` |
| Дія (з G2) | `actions/<домен>/` | `actions/assignments/publish.go` |
| Політика (з G3) | `policies/` | `policies/assignments.go` |
| Модель | `models/` | `models/user.go`, `models/social_account.go` |
| Міграція | `database/migrations/` + рядок у `migrations.go` | `2026_12_17_000001_create_social_accounts_table.go` |
| Фабрика, сидер | `database/factories/`, `database/seeders/` | `factories.User` |
| Команда, розклад | `commands/`, `commands/schedule.go` | `commands/prototype_locks.go` |
| Лист, транспорт | `mails/` | `mails/smtp.go` |
| Сповіщення, канал | `notifications/`, `channels/` | `channels/inapp.go` |
| Налаштування | `bootstrap/app.go`, `bootstrap/disks.go` | диски `media` / `media_public` |
| Тест | `tests/feature/<ресурс>_test.go` | `tests/feature/google_test.go` |

Перш ніж писати новий файл, відкрий сусідній того самого виду й повтори його структуру.

## Правила

**Обробник** — тонкий і ресурсний: лише стандартні дії `Index`, `Show`, `Create`,
`Store`, `Edit`, `Update`, `Destroy` (правило з `AGENTS.md`). Не вписується — окремий
пакет-підресурс: так вхід через Google розбито на `googlelogins.Create`,
`googlecallbacks.Show`, `socialaccounts.Store/Destroy`. В обробнику: розібрати ввід,
перевірити право, викликати одну дію, повернути відповідь. Без запитів до бази й
обчислень.

**Структура вводу** замінює FormRequest і DTO: поля з тегами `json:"snake_case"`, метод
`Rules()` на `validation.For` і `rule.*`, читання — `r.Validate[T]()`, помилка —
`return web.Fail(err)`. Пошта — `transform:"lowercase"`. Ключі полів збігаються з
PHP-версією, бо фронтенд і словник помилок їх уже знають.

**Дія** — одна функція = одна дія, перший аргумент `ctx context.Context` (у
обробнику передається `r`). Назва — дієслово: `Publish`, `Submit`, `Grade`, `Move`.
- Запис — завжди в `db.Transaction(ctx, func(ctx context.Context) error {...})`.
- Перераховуєш позиції, лічильники чи оцінки — блокуй рядки: `LockForUpdate()` /
  `SharedLock()` є і в `model.Query[T]()`, і в `db.Table()`. `FOR NO KEY UPDATE` —
  лише сирим `db.Select` (перевірено в G0, `laravel prototype:locks`). Порядок
  блокувань однаковий у всіх дій (здача → курс), інакше взаємні блокування.
- Порушене бізнес-правило → `web.Invalid("поле", "код")` з англійським кодом;
  текст українською дає фронтенд. Код береться з PHP-версії, якщо він там є.
- Унікальність, яку перевіряє база, ловимо `db.IsUniqueViolation(err)` і віддаємо
  зрозумілою відмовою, а не 500.
- Пошта, черга й сповіщення, поставлені всередині транзакції, самі чекають коміту.
  Інший побічний ефект (видалення файла) — через `db.AfterCommit(ctx, fn)`.

**Права** — дві осі, політика перевіряє обидві:
1. глобальне право (наші таблиці `roles`, `permissions`, константи Go замість
   `PermissionsGlobalEnum`);
2. роль у курсі (учасник, асистент, викладач).

Політика — функція, що повертає `auth.Ability[models.User]`; перевірка в обробнику —
`auth.Authorize(r, policies.UpdateAssignment(&assignment))`. Приховати кнопку на
фронті — не захист.

**Чужі дані.** Якщо в URL два id (`/problems/{problem}/figures/{figure}`), дія
перевіряє, що друге належить першому. Учень ніколи не отримує даних інших учнів.

**Props сторінки** замінюють API Resource. Модель напряму в props не віддаємо, якщо
в ній є щось зайве: окрема структура з потрібними полями й тегами `json`. Поля з
секретами в моделях — `json:"-"` (пароль, токени, `provider_id`). **Правильні
відповіді не потрапляють у props до дозволеного моменту** — це видно в джерелі
сторінки, тож перевіряється тестом.

**Міграції** — тільки вперед: нова міграція на кожну зміну, застосовані не редагуємо,
відкату немає (помилку виправляє наступна міграція). Нову функцію реєструй у
`database/migrations/migrations.go`. Зовнішні ключі — `Constrained()` з явним
`CascadeOnDelete()` / `NullOnDelete()`. Індекси — на поля фільтрів і сортування.
Назви таблиць і колонок — як у PHP, щоб дані переїхали без змін.

**Файли** — приватний бакет: запис через диск `media`, посилання на 15 хвилин підписує
диск `media_public` (`storage.Use("media_public").TemporaryURL`), бо хост входить у
підпис. Ім'я файла генеруємо самі, ніколи не беремо `Upload.Name`. Обмежуй тип
(`rule.Mimes`) і розмір (`rule.Max` у КБ). Файли користувача — в його каталозі.

**Пошта** — `mail.To(user).Queue(r, mails.X{...})` у обробниках, `Send` — у командах.
Транспорт `MAIL_MAILER=smtp` (`mails/smtp.go`) з тайм-аутом.

**Налаштування** — `env` читаємо лише в `bootstrap/` (`Configure`, `Register`).
Секретам без значення поза local/testing — `env.Require`, щоб застосунок не стартував.

**Стиль Go** — `gofmt`; групи імпортів: стандартні, `go.laravel.com/…`, `app/…`.
Короткі функції, без репозиторіїв і зайвих обгорток. Коментар пояснює **чому**, а не
що; українською, як у PHP-версії.

## Тести

- `tests/feature/*_test.go`, `client := tests.New(t)`. Кожен тест — у власній
  транзакції, що відкочується, тож база чиста, а паралельність **не перевірити**:
  транзакції застосунку стають savepoint-ами, `db.AfterCommit` не спрацьовує. Гонки й
  «після коміту» перевіряємо окремою командою на кшталт `prototype:locks`.
- Ходимо через HTTP (`client.Get/Post/Put/Delete/Upload`), дані — з фабрик
  (`client.Create(factories.User, …)`). Дії не мокаємо.
- Перевірки: `AssertInertia("Сторінка")`, `AssertProp`, `AssertPropCount`,
  `AssertInvalid("поле")`, `AssertRedirect`, `AssertSessionHas`, `AssertAuthenticatedAs`,
  `AssertDatabaseHas/Missing/Count`.
- Підробки: `laraveltest.FakeDisk("media", "media_public")`, `mailtest.New(client)`,
  `notificationtest.New(client)`, `client.FakeSocial(social.Google, &profile)`;
  час — `client.TravelTo(...)`.
- Кілька користувачів — окремі клієнти `tests.New(t)` або вихід і вхід у тому самому.
- На кожен маршрут: успішний шлях, помилка валідації, заборона для кожної ролі, якій
  не можна (і гість), крайні випадки бізнес-правил. Назва сценарію — як у PHP-тесті.

## Перед тим як сказати «готово»

1. `gofmt -l .` порожній, `go vet ./...` чистий.
2. `go test ./...` зелений.
3. Нові права є і в константах, і в `access.RolePermissions` (сидер `permissions`).
4. Змінювались сторінки — скіл `klitynka-frontend` і `npm run check`.
5. Крок відмічено `[x]` у `docs/IMPLEMENTATION_PLAN.md` з коротким результатом.
