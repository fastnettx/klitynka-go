package puzzles

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Розділ «Цікаві задачі» адміністратор може вимкнути цілком: учні й викладачі не
// бачать ні пункту меню, ні головоломок, ні рейтингу. Головоломки, зірки, відзнаки й
// зароблені заняття лишаються в базі — після ввімкнення все на місці.

const enabledKey = "puzzles_enabled"

// setting — значення налаштування платформи; ok=false — ще не задане.
func setting(ctx context.Context, key string) (value string, ok bool, err error) {
	values, err := db.Table("app_settings").WhereEq("key", key).Pluck[string](ctx, "value")
	if err != nil || len(values) == 0 {
		return "", false, err
	}

	return values[0], true, nil
}

func saveSetting(ctx context.Context, key, value string) error {
	_, err := db.Exec(ctx,
		`insert into app_settings (key, value, updated_at) values (?, ?, ?)
		 on conflict (key) do update set value = excluded.value, updated_at = excluded.updated_at`,
		key, value, date.Now(ctx))

	return err
}

// Enabled — чи відкритий розділ. Доки адміністратор нічого не міняв — відкритий.
func Enabled(ctx context.Context) (bool, error) {
	value, ok, err := setting(ctx, enabledKey)
	if err != nil {
		return false, err
	}

	return !ok || value != "0", nil
}

// SetEnabled вмикає або вимикає розділ для учнів і викладачів.
func SetEnabled(ctx context.Context, enabled bool) error {
	value := "0"
	if enabled {
		value = "1"
	}

	return saveSetting(ctx, enabledKey, value)
}
