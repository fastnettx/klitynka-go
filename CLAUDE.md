# Клітинка на Laravel Go

Переписання «Клітинки» — платформи для репетитора з математики, алгебри й геометрії
(курси, групи та індивідуальні учні, завдання, здачі, перевірка, оцінка 1–12) — з
Laravel PHP + React SPA (`../workshop`, `fastnettx/task-tracker`) на **Laravel Go +
Inertia + React** в одному застосунку. Спілкування з користувачем — українською.

## З чого починати

1. `docs/IMPLEMENTATION_PLAN.md` — покроковий чекліст розділів G0–G9. Знайди перший
   незакритий крок; кроки всередині розділу йдуть по порядку. Таблиця «Як PHP-шари
   лягають на Laravel Go» там же.
2. `docs/TUTORING_PLAN.md` — що будуємо: модель даних, оцінювання, групи, реєстрація,
   права, бренд. Звідси беруться назви таблиць і правила.
3. `docs/GO_MIGRATION_PLAN.md` — чому Go, припущення, ризики, висновки прототипу G0.
4. Скіли проєкту (`.claude/skills/`):
   - `klitynka-backend` — будь-що в Go: обробники, дії, моделі, міграції, права, тести;
   - `klitynka-frontend` — будь-що в `resources/js` і `resources/css`;
   - `klitynka-verify` — ручна перевірка в браузері й закриття розділу.
   Скіли фреймворка (`writing-laravel-go-apps`, `database-and-models`,
   `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`,
   `testing-laravel-go-apps`, `inertia-frontend`, `upgrading-laravel-go`) описують
   API Laravel Go; скіли `klitynka-*` — наші правила поверх них і мають перевагу.

## Еталон поведінки

PHP-версія в `../workshop` — еталон. Розійшлися Go і PHP — правий PHP, якщо інше не
записано в `docs/TUTORING_PLAN.md`. Тести переносяться з тими самими назвами сценаріїв.

## Правила роботи з планом

- Один розділ — одна гілка `go-N-назва`, створена з `git switch --no-track -c …`
  (без `--no-track` push іде прямо в `main`), і один PR у `main`.
- Зробив крок — відміть `[x]` у `docs/IMPLEMENTATION_PLAN.md` і коротко запиши результат.
- Розділ закривається тільки після ручної перевірки (`klitynka-verify`) і рев'ю
  (`/code-review`, а де вказано — `/security-review`). Тоді онови таблицю статусу
  й журнал змін плану.
- Рішення, яких немає в планах, не вигадуй — спитай користувача й запиши відповідь
  у `docs/TUTORING_PLAN.md`.
- Користувач комітить і пушить сам, якщо не попросив інакше.

## Фреймворк у беті

Laravel Go — `0.x`, нова версія приблизно щотижня, і кожна ламає API. Ніколи не пиши
API з пам'яті чи за аналогією з Laravel PHP: знайди документацію встановленої версії
(`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) і читай відповідний
`*.md`. Оновлення версії — окремим кроком через скіл `upgrading-laravel-go`.

## Команди

Сервіси (з кореня, у Docker): `docker-compose up -d` — PostgreSQL :5462, MinIO
:9020/:9021, Mailpit :1035/:8035. Застосунок — на хості:

| Команда | Дія |
|---|---|
| `laravel dev` | сервер :8010 + черга + Vite з гарячим перезавантаженням |
| `laravel migrate` | міграції |
| `laravel <команда>` | будь-яка команда застосунку (`route:list`, `db:seed`, `prototype:locks`) |
| `go test ./...` | усі тести |
| `go vet ./...`, `gofmt -w .` | перевірка й форматування Go |
| `npm run check` / `npm run check:fix` | лінт і форматування фронтенду |
| `npm run build` | збірка фронтенду |

У скриптах та інструкціях для користувача пиши `docker-compose` (з дефісом), а не
`docker compose`. Локальні адреси, база й паролі — у `LOCAL_SETUP.md` (не в git).
`make help` — усі команди: `make dev` (сервіси в Docker + `laravel dev`), `make start` (усе в Docker), `make seed-demo`, `make test`, `make check` (як CI).

Структура коду й загальні правила Laravel Go — нижче, в `AGENTS.md`. Якщо документація
розходиться з кодом — вір коду.

@AGENTS.md
