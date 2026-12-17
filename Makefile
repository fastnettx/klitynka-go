# Команди «Клітинки». `make help` — список.
#
# Два способи запуску (обидва на http://localhost:8010, тож не разом):
#   make dev    — сервіси в Docker, застосунок на хості (`laravel dev`, гаряче перезавантаження)
#   make start  — усе в Docker, Go й Node на машині не потрібні
#
# Команди бази (`migrate`, `seed-demo`, `fresh`) працюють з будь-яким способом:
# якщо застосунок у Docker — через його образ, інакше через `laravel` на хості.

COMPOSE ?= docker-compose
LARAVEL ?= $(shell command -v laravel 2>/dev/null || echo $(HOME)/.laravel/bin/laravel)
# Запущений контейнер застосунку → команди йдуть через образ.
IN_DOCKER = $(shell $(COMPOSE) --profile app ps -q app 2>/dev/null)
APP_RUN = $(COMPOSE) --profile app run --rm --no-deps migrate

.DEFAULT_GOAL := help
.PHONY: help start stop dev services migrate fresh seed-demo test fmt check build schema-compare logs

help: ## Цей список
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  make %-15s %s\n", $$1, $$2}'

start: .env ## Усе в Docker: сервіси, міграції, застосунок, черга, планувальник
	$(COMPOSE) --profile app up -d --build
	@echo "Застосунок: http://localhost:$${APP_PORT:-8010}  ·  пошта: http://localhost:8035"

stop: ## Зупинити всі контейнери
	$(COMPOSE) --profile app down

services: .env ## Лише postgres, minio, mailpit
	$(COMPOSE) up -d postgres minio minio-init mailpit

dev: services ## Сервіси в Docker + `laravel dev` на хості
	$(LARAVEL) migrate --force
	$(LARAVEL) dev

migrate: ## Застосувати нові міграції
ifneq ($(IN_DOCKER),)
	$(APP_RUN) migrate --force
else
	$(LARAVEL) migrate --force
endif

fresh: ## Перебудувати базу з нуля (усі дані зникнуть!) і засіяти демо
ifneq ($(IN_DOCKER),)
	$(APP_RUN) migrate:fresh --force
	$(APP_RUN) db:seed --force
else
	$(LARAVEL) migrate:fresh --force
	$(LARAVEL) db:seed --force
endif

seed-demo: ## Ролі, права й демо-акаунти (пароль `password`), лише локально
ifneq ($(IN_DOCKER),)
	$(APP_RUN) db:seed --force
else
	$(LARAVEL) db:seed --force
endif

test: ## Тести сервера й фронтенду
	go test ./...
	npm run test

# Теки всіх пакетів модуля, разом із ще не доданими в git файлами (без node_modules).
GO_DIRS = $$(go list -f '{{.Dir}}' ./...)

fmt: ## Відформатувати Go і фронтенд
	gofmt -w $(GO_DIRS)
	npm run check:fix

check: ## Те саме, що CI: формат, vet, тести, lint, збирання
	@test -z "$$(gofmt -l $(GO_DIRS))" || (gofmt -l $(GO_DIRS); echo "gofmt: запустіть make fmt"; exit 1)
	go vet ./...
	go test ./...
	npm run check
	npm run test
	npm run build

build: ## Образ для продакшну під arm64 (Oracle Ampere)
	docker buildx build --platform linux/arm64 -t klitynka-go:arm64 --load .

schema-compare: ## Звірити схему з PHP-базою: make schema-compare PHP_DB=postgres://…
	scripts/compare-schema.sh "$$(grep '^DATABASE_URL=' .env | cut -d= -f2-)" "$(PHP_DB)"

logs: ## Логи застосунку в Docker
	$(COMPOSE) --profile app logs -f app queue scheduler

# Ключ шифрування: Laravel CLI, а якщо його немає (make start на машині без Go) —
# той самий бінарник з образу. Без ключа кожна сторінка відповідає 500.
.env:
	cp .env.example .env
	@if command -v $(LARAVEL) >/dev/null 2>&1; then \
		$(LARAVEL) key:generate --force; \
	else \
		$(COMPOSE) --profile app build migrate && \
		key=$$(docker run --rm -e APP_ENV=local klitynka-go:local key:generate --show) && \
		sed "s|^APP_KEY=.*|APP_KEY=$$key|" .env > .env.new && mv .env.new .env && \
		echo "APP_KEY згенеровано через образ"; \
	fi
	@grep -q '^APP_KEY=.' .env || (echo "APP_KEY порожній: запустіть laravel key:generate"; exit 1)
