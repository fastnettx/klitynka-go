#!/usr/bin/env bash
#
# Деплой «Клітинки» на сервері (docs/DEPLOY.md, розділ 5).
#
#   deploy/deploy.sh [коміт]       — без аргументу береться свіжий origin/main
#
# GitHub Actions викликає його по SSH з хешем коміту, що пройшов CI. Якщо ключ
# деплою обмежено в authorized_keys (command="…/deploy.sh"), хеш приходить у
# SSH_ORIGINAL_COMMAND.
#
# Порядок: код → образ → міграції й ролі → перезапуск → перевірка. Міграції йдуть
# до перезапуску: якщо вони впадуть, старі контейнери працюють далі. Якщо нова
# версія не відповідає на /up, сайт повертається на попередній образ.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT/.env"

main() {
    cd "$ROOT"

    local ref="${1:-${SSH_ORIGINAL_COMMAND:-origin/main}}"
    if [[ ! "$ref" =~ ^([0-9a-f]{7,40}|origin/main)$ ]]; then
        echo "Не схоже на коміт: $ref" >&2
        exit 2
    fi

    if [[ ! -f "$ENV_FILE" ]]; then
        echo "Немає .env: заповніть його з .env.production.example (docs/DEPLOY.md, етап E)." >&2
        exit 1
    fi

    # Два деплої одночасно зіпсували б один одному образи й міграції.
    exec 9> "${TMPDIR:-/tmp}/klitynka-deploy.lock"
    if ! flock -n 9; then
        echo "Інший деплой ще триває." >&2
        exit 1
    fi

    step "Код: $ref"
    git fetch --prune --quiet origin
    git checkout --force --quiet --detach "$ref"
    git log -1 --format='%h %s'

    # Образ із тегом коміту: попередня версія лишається на диску, і якщо нова
    # не підніметься, повертаємо її без перезбирання.
    local previous
    previous="$(running_tag)"
    export APP_IMAGE_TAG
    APP_IMAGE_TAG="$(git rev-parse --short=12 HEAD)"

    step "Збірка образу ($APP_IMAGE_TAG)"
    compose build --pull app ssr

    step "Міграції й ролі"
    compose up -d --wait postgres
    compose run --rm --no-deps app migrate --force
    # Набір ролей і прав задає код (access.RolePermissions); сидер ідемпотентний.
    compose run --rm --no-deps app db:seed permissions --force

    # Перестворюємо, а не перезапускаємо: так контейнери отримують новий образ і
    # свіжий .env, а воркер черги точно не лишається зі старим кодом.
    # Збій перезапуску — так само привід для відкату, а не обрив посередині.
    step "Перезапуск"
    if ! restart_app || ! { step "Перевірка" && check_health "$(env_value APP_URL)"; }; then
        rollback "$previous"
        exit 1
    fi

    # `latest` — для ручних команд із DEPLOY.md (`dc run`, `dc up` після відновлення
    # бази): вони не знають тегу коміту й мають брати саме ту версію, що працює.
    docker tag "klitynka-go:$APP_IMAGE_TAG" klitynka-go:latest
    docker tag "klitynka-go-ssr:$APP_IMAGE_TAG" klitynka-go-ssr:latest

    remove_old_images "$APP_IMAGE_TAG" "$previous"

    step "Готово: $APP_IMAGE_TAG"
}

compose() {
    docker compose -f "$ROOT/deploy/docker-compose.prod.yml" --env-file "$ENV_FILE" "$@"
}

restart_app() {
    # Серверний рендеринг необовʼязковий: без нього застосунок віддає сторінку для
    # рендерингу в браузері. Тож збій тут (наприклад, відкат на версію, де образу ssr
    # ще не було) деплой не зриває.
    # Старий контейнер ssr при цьому прибираємо: сторінки й сервер рендерингу мають
    # бути з однієї збірки.
    if ! compose up -d --force-recreate --no-deps ssr; then
        echo "Увага: контейнер ssr не піднявся — сторінки рендерить браузер." >&2
        compose rm --stop --force ssr > /dev/null 2>&1 || true
    fi
    compose up -d --remove-orphans --force-recreate --no-deps app queue scheduler || return 1
    # Caddy перестворювати не треба: образ сторонній, а Caddyfile підхоплює reload.
    # Щойно створений контейнер (перший деплой, зміна змінних) ще кілька секунд
    # піднімає адмін-API — тож reload із повторами.
    compose up -d --no-deps web || return 1
    local attempt
    for attempt in $(seq 1 10); do
        if compose exec -T web caddy reload --config /etc/caddy/Caddyfile > /dev/null 2>&1; then
            return 0
        fi
        sleep 1
    done
    echo "Caddy не перезавантажив конфігурацію." >&2
    return 1
}

# Тег образу, з яким зараз працює сайт; порожньо — це перший деплой.
running_tag() {
    local id
    id="$(compose ps -q app 2> /dev/null | head -n 1)"
    [[ -n "$id" ]] || return 0
    # Контейнер міг саме перестворюватися: тоді просто без відкату, а не обрив деплою.
    docker inspect --format '{{.Config.Image}}' "$id" 2> /dev/null | sed -n 's/^klitynka-go://p' || true
}

# Міграції назад не відкочуються: вони мають бути сумісні з попереднім кодом
# (додати колонку — так, перейменувати чи видалити — окремим наступним релізом).
rollback() {
    local previous="$1"
    if [[ -z "$previous" || "$previous" == "$APP_IMAGE_TAG" ]]; then
        echo "Попередньої версії немає — відкочувати нема на що." >&2
        return
    fi

    step "Відкат на $previous"
    local failed="$APP_IMAGE_TAG"
    if APP_IMAGE_TAG="$previous" restart_app && check_health "$(env_value APP_URL)"; then
        echo "Сайт працює на попередній версії $previous. Нову ($failed) треба виправити." >&2
    else
        echo "Попередня версія теж не відповідає — потрібне ручне втручання." >&2
    fi
}

# Лишаємо поточний і попередній образи (і `latest`, що вказує на поточний);
# старіші лише займають диск.
remove_old_images() {
    local keep_current="$1" keep_previous="$2" image tag
    docker image ls --format '{{.Repository}}:{{.Tag}}' \
        | grep -E '^klitynka-go(-ssr)?:' \
        | while read -r image; do
            tag="${image#*:}"
            if [[ "$tag" != "$keep_current" && "$tag" != "$keep_previous" && "$tag" != latest ]]; then
                docker image rm "$image" > /dev/null 2>&1 || true
            fi
        done
    # Проміжні шари збірки без тегу.
    docker image prune --force > /dev/null
}

step() {
    printf '\n==> %s\n' "$1"
}

# Значення змінної з .env без лапок — лише для адреси сайту.
env_value() {
    grep -E "^$1=" "$ENV_FILE" | tail -n 1 | cut -d= -f2- | sed -E 's/^"(.*)"$/\1/; s/^'"'"'(.*)'"'"'$/\1/'
}

# Звертаємося до Caddy на самій машині з потрібним хостом (--connect-to лишає
# адресу, заголовок Host і SNI для сертифіката тими самими): так
# перевірка не залежить від DNS (на першому деплої запис ще може поширюватися)
# і від того, чи пускає хмара машину на її ж публічну IP.
check_health() {
    local url="$1/up" host port
    host="$(printf '%s' "$1" | sed -E 's#^[a-z]+://##; s#[/:].*$##')"
    case "$1" in
        https://*) port="$(env_value HTTPS_PORT)"; port="${port:-443}" ;;
        *) port="$(env_value HTTP_PORT)"; port="${port:-80}" ;;
    esac
    for _ in $(seq 1 30); do
        if curl --fail --silent --show-error --max-time 5 --output /dev/null \
            --connect-to "$host::127.0.0.1:$port" "$url" 2> /dev/null; then
            echo "$url відповідає"
            return 0
        fi
        sleep 2
    done

    echo "$url не відповідає за хвилину. Останні логи:" >&2
    compose logs --tail=50 app web >&2
    return 1
}

main "$@"
