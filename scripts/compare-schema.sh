#!/bin/sh
# Порівнює схему Go-бази зі схемою PHP-версії (розділ G1, крок 6).
#
#   scripts/compare-schema.sh <go-database-url> <php-database-url>
#
# Назви обмежень, порядок колонок і таблиці, які навмисно не переносимо, не
# враховуються. Будь-яка інша розбіжність — помилка: скрипт друкує diff і
# завершується з кодом 1.
set -eu

if [ $# -ne 2 ]; then
	echo "usage: $0 <go-database-url> <php-database-url>" >&2
	exit 2
fi

dir=$(cd "$(dirname "$0")" && pwd)

# Таблиці, яких навмисно немає з одного боку:
#   PHP: migrations, personal_access_tokens (Sanctum), password_reset_tokens (у Go —
#        у кеші), settings (spatie/settings, порожня), media (→ attachments),
#        roles/permissions/model_has_*/role_has_permissions (spatie, → власні таблиці);
#   Go:  framework_migrations, job_batch_jobs, roles/permissions/role_permissions/
#        user_roles, attachments.
# Службові таблиці фреймворка (sessions, cache, cache_locks, jobs, failed_jobs,
# job_batches) у Go свої: час у timestamp, а не в секундах. Їхні дані не переносимо.
skip='^(column|index|foreign|check) (public\.)?(migrations|framework_migrations|personal_access_tokens|password_reset_tokens|settings|media|roles|permissions|model_has_permissions|model_has_roles|role_has_permissions|role_permissions|user_roles|attachments|job_batch_jobs|sessions|cache|cache_locks|jobs|failed_jobs|job_batches)[.( ]'

go_out=$(mktemp)
php_out=$(mktemp)
raw=$(mktemp)
trap 'rm -f "$go_out" "$php_out" "$raw"' EXIT

# Помилка підключення чи запиту має зупинити скрипт, а не дати два порожні
# описи, які «збігаються». Тому psql пише у файл окремою командою (set -e), а
# порожній опис — теж помилка.
describe() {
	if ! psql "$1" -X -q -A -t -v ON_ERROR_STOP=1 -f "$dir/schema-describe.sql" >"$raw"; then
		echo "Не вдалося прочитати схему: $1" >&2
		exit 2
	fi
	grep -Ev "$skip" "$raw" >"$2" || true
	if [ ! -s "$2" ]; then
		echo "Порожня схема (немає таблиць): $1" >&2
		exit 2
	fi
}

describe "$1" "$go_out"
describe "$2" "$php_out"

if diff -u --label php "$php_out" --label go "$go_out"; then
	echo "Схеми збігаються ($(wc -l <"$go_out" | tr -d ' ') фактів)."
else
	exit 1
fi
