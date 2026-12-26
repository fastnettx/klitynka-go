package puzzles

import (
	"context"

	"app/settings"
)

// Розділ «Цікаві задачі» адміністратор може вимкнути цілком: учні й викладачі не
// бачать ні пункту меню, ні головоломок, ні рейтингу. Головоломки, зірки, відзнаки й
// зароблені заняття лишаються в базі — після ввімкнення все на місці.

const enabledKey = "puzzles_enabled"

// Enabled — чи відкритий розділ. Доки адміністратор нічого не міняв — відкритий.
func Enabled(ctx context.Context) (bool, error) {
	return settings.Flag(ctx, enabledKey, true)
}

// SetEnabled вмикає або вимикає розділ для учнів і викладачів.
func SetEnabled(ctx context.Context, enabled bool) error {
	return settings.SaveFlag(ctx, enabledKey, enabled)
}
