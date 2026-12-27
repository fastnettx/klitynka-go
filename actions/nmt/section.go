// Package nmt — розділ «Підготовка до НМТ» (G14): теми, тести із задач банку, шкала
// переведення балів і перенесення тестів між базами. Правила — у docs/TUTORING_PLAN.md.
package nmt

import (
	"context"

	"app/settings"
)

const enabledKey = "nmt_enabled"

// Enabled — чи відкритий розділ для учнів. Доки адміністратор не ввімкнув — ні: без
// тестів і офіційної шкали показувати нічого.
func Enabled(ctx context.Context) (bool, error) {
	return settings.Flag(ctx, enabledKey, false)
}

// SetEnabled відкриває або ховає розділ.
func SetEnabled(ctx context.Context, enabled bool) error {
	return settings.SaveFlag(ctx, enabledKey, enabled)
}
