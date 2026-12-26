// Package settings — налаштування платформи, які адміністратор міняє в адмінці
// (таблиця app_settings: ключ → рядок).
package settings

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Get — значення налаштування; ok=false — ще не задане.
func Get(ctx context.Context, key string) (value string, ok bool, err error) {
	values, err := db.Table("app_settings").WhereEq("key", key).Pluck[string](ctx, "value")
	if err != nil || len(values) == 0 {
		return "", false, err
	}

	return values[0], true, nil
}

// Save записує значення налаштування.
func Save(ctx context.Context, key, value string) error {
	_, err := db.Exec(ctx,
		`insert into app_settings (key, value, updated_at) values (?, ?, ?)
		 on conflict (key) do update set value = excluded.value, updated_at = excluded.updated_at`,
		key, value, date.Now(ctx))

	return err
}

// Flag — налаштування-вимикач: доки його не чіпали — fallback.
func Flag(ctx context.Context, key string, fallback bool) (bool, error) {
	value, ok, err := Get(ctx, key)
	if err != nil || !ok {
		return fallback, err
	}

	return value != "0", nil
}

// SaveFlag записує вимикач.
func SaveFlag(ctx context.Context, key string, on bool) error {
	value := "0"
	if on {
		value = "1"
	}

	return Save(ctx, key, value)
}
