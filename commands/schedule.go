package commands

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// G0, крок 12: перевірка планувальника. Тестовий лист не надсилаємо в продакшні —
	// там цей рядок заміниться нагадуваннями про дедлайн і тижневим листом батькам (G7).
	if config.From(ctx).App.Env != config.Production {
		s.Command("prototype:mail").Daily().WithoutOverlapping()
	}
}
