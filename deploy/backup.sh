#!/usr/bin/env bash
#
# Нічна копія бази «Клітинки» в Oracle Object Storage (docs/DEPLOY.md, розділ 6).
#
# cron користувача deploy (crontab -e):
#   30 3 * * * $HOME/klitynka/deploy/backup.sh >> $HOME/klitynka-backup.log 2>&1
#
# Копія — pg_dump у власному форматі Postgres (уже стиснений). Локально лишаються
# три останні, у бакеті — скільки дозволяє правило життєвого циклу бакета (14 днів).
# Файли учнів окремо не копіюються: вони вже лежать у сховищі поза машиною.
# Відновлення — docs/DEPLOY.md, розділ 6.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT/.env"
LOCAL_DIR="${BACKUP_DIR:-$HOME/klitynka-backups}"
KEEP_LOCAL=3

env_value() {
    grep -E "^$1=" "$ENV_FILE" | tail -n 1 | cut -d= -f2- | sed -E 's/^"(.*)"$/\1/; s/^'"'"'(.*)'"'"'$/\1/'
}

compose() {
    docker compose -f "$ROOT/deploy/docker-compose.prod.yml" --env-file "$ENV_FILE" "$@"
}

umask 077
mkdir -p "$LOCAL_DIR"
chmod 700 "$LOCAL_DIR"

name="klitynka-$(date -u +%Y%m%d-%H%M%S).dump"
compose exec -T postgres sh -c 'pg_dump --format=custom --no-owner -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
    > "$LOCAL_DIR/$name.partial"
mv "$LOCAL_DIR/$name.partial" "$LOCAL_DIR/$name"
echo "$(date -u +%FT%TZ) копія $name, $(du -h "$LOCAL_DIR/$name" | cut -f1)"

bucket="$(env_value BACKUP_BUCKET)"
if [[ -z "$bucket" ]]; then
    echo "$(date -u +%FT%TZ) BACKUP_BUCKET не задано — копія лише локальна" >&2
else
    # Ключі ті самі, що й для файлів (MEDIA_*): у бакет копій пише той самий
    # Customer Secret Key. Через змінні оточення, а не в аргументах: так їх не
    # видно в списку процесів.
    export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_DEFAULT_REGION
    AWS_ACCESS_KEY_ID="$(env_value MEDIA_ACCESS_KEY_ID)"
    AWS_SECRET_ACCESS_KEY="$(env_value MEDIA_SECRET_ACCESS_KEY)"
    AWS_DEFAULT_REGION="$(env_value MEDIA_REGION)"
    endpoint="$(env_value MEDIA_ENDPOINT)"

    # Офіційний клієнт AWS у контейнері: на сервері нічого не встановлюємо. Oracle
    # адресує бакети шляхом і не приймає нових контрольних сум за замовчуванням.
    docker run --rm \
        -e AWS_ACCESS_KEY_ID -e AWS_SECRET_ACCESS_KEY -e AWS_DEFAULT_REGION \
        -e AWS_REQUEST_CHECKSUM_CALCULATION=when_required \
        -e AWS_RESPONSE_CHECKSUM_VALIDATION=when_required \
        -v "$LOCAL_DIR:/backups:ro" \
        --entrypoint sh \
        amazon/aws-cli \
        -c 'aws configure set default.s3.addressing_style path \
            && aws s3 cp "/backups/$1" "s3://$2/db/$1" --endpoint-url "$3" --only-show-errors' \
        upload "$name" "$bucket" "$endpoint"
    echo "$(date -u +%FT%TZ) завантажено в $bucket/db/$name"
fi

# Локально — лише кілька останніх, щоб не заповнити диск.
ls -1t "$LOCAL_DIR"/klitynka-*.dump | tail -n +$((KEEP_LOCAL + 1)) | xargs -r rm --
