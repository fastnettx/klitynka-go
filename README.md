# Клітинка (Laravel Go)

«Клітинка» — платформа для репетитора з математики, алгебри й геометрії: курси, групи
й індивідуальні учні, банк задач, завдання, здачі з фото, перевірка, оцінка 1–12,
журнал, кабінет батьків і адмінка. Стек — Laravel Go + Inertia + React, один бінарник.

## Запуск локально

Потрібні Docker, Go і Node (для `make start` — лише Docker).

```bash
cp .env.example .env
make dev          # postgres, minio, mailpit у Docker + `laravel dev` на :8010
make seed-demo    # ролі, права й демо-акаунти
```

`make start` — усе в Docker разом із чергою й планувальником; `make stop` — зупинити;
`make help` — решта команд. Сервіси окремо: `docker-compose up -d`.

| Що | Адреса |
|---|---|
| Застосунок | http://localhost:8010 |
| Mailpit (листи) | http://127.0.0.1:8035 |
| MinIO (файли) | http://127.0.0.1:9021 |

Демо-акаунти (пароль `password`, лише локально): `admin@`, `teacher@`, `assistant@`,
`parent@`, `student1@`…`student3@` — усі `@klitynka.test`.

Перевірки як у CI: `make check` (gofmt, vet, тести Go, lint і тести фронтенду, збірка).

## Документація

- [docs/IMPLEMENTATION_PLAN.md](docs/IMPLEMENTATION_PLAN.md) — покроковий чекліст розділів G0–G9.
- [docs/TUTORING_PLAN.md](docs/TUTORING_PLAN.md) — правила продукту й рішення замовника.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — як влаштовано код.
- [docs/DEPLOY.md](docs/DEPLOY.md) — сервер Oracle Cloud, Caddy, автодеплой, резервні копії.
- [docs/STORAGE.md](docs/STORAGE.md) — сховище файлів (MinIO локально, Oracle Object Storage на сервері).
- [docs/GUIDE.md](docs/GUIDE.md) — посібник для користувачів.
- [docs/GO_MIGRATION_PLAN.md](docs/GO_MIGRATION_PLAN.md) — чому Go і як ішов перехід.

Попередня версія на Laravel PHP — репозиторій `fastnettx/task-tracker` (локально
`../workshop`). Вона лишається еталоном поведінки, доки нова версія не запрацює на сервері.
