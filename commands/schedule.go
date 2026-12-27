package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// Нагадування про дедлайн: кожні 15 хвилин — тож приходить за 24 год ± 15 хв.
	// Замок — на 10 хвилин, а не на типову добу: якщо планувальник перезапустять
	// посеред запуску, завислий замок не зупинить нагадування до завтра. Подвійного
	// надсилання й так не буде — кожну здачу команда забирає умовним оновленням.
	s.Command("notifications:deadline-reminders").EveryFifteenMinutes().WithoutOverlappingFor(10 * time.Minute)

	// Щотижневий лист батькам — у неділю о 18:00 за Києвом. Запуск щогодини: команда
	// сама знає, кому лист уже пішов, і надолужує пропущене через простій сервера.
	s.Command("notifications:parent-digest").Hourly().WithoutOverlappingFor(time.Hour)

	// Листи про непрочитані повідомлення в розмовах: кожні 5 хвилин — лист приходить
	// через 15–20 хвилин після повідомлення, якщо розмову не відкрили.
	s.Command("notifications:message-reminders").EveryFiveMinutes().WithoutOverlappingFor(5 * time.Minute)

	// Відкриті курси (G17): роботу, яку взяли й не перевірили за 48 годин, повертаємо
	// в спільну чергу; раз на день зранку (07:00 UTC — 9:00 чи 10:00 за Києвом) — зведення
	// перевіряльникам.
	s.Command("open-reviews:release").Hourly().WithoutOverlappingFor(10 * time.Minute)
	s.Command("notifications:open-review-digest").DailyAt("07:00").WithoutOverlappingFor(time.Hour)

	// Тести НМТ (G14): спроби, у яких вийшов час без «Завершити». Коли учень повертається
	// сам, спроба закривається й без команди.
	s.Command("nmt:finish-expired").EveryFiveMinutes().WithoutOverlappingFor(5 * time.Minute)
}
