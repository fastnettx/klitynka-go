package puzzles

import (
	"context"
	"time"
	// Київський день для «семи днів поспіль» не має залежати від tzdata в контейнері.
	_ "time/tzdata"

	"go.laravel.com/db"
)

// Badge — відзнака за головоломки. Перелік заданий тут, у коді: у базі лише те, хто
// й коли яку отримав (user_badges). Відзнаку дають один раз і не забирають.
type Badge struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// stats — те, за чим вирішуються відзнаки.
type stats struct {
	solved    int
	firstTry  int
	threeStar int
	// streak — скільки днів поспіль (за Києвом), рахуючи сьогодні, є розвʼязання.
	streak int
}

type badgeRule struct {
	Badge
	earned func(stats) bool
}

const streakDays = 7

func solvedAtLeast(count int) func(stats) bool {
	return func(s stats) bool { return s.solved >= count }
}

var badgeRules = []badgeRule{
	{Badge{"first_puzzle", "Перша головоломка", "Розвʼязати першу головоломку."}, solvedAtLeast(1)},
	{Badge{"solved_5", "Пʼять головоломок", "Розвʼязати 5 головоломок."}, solvedAtLeast(5)},
	{Badge{"solved_10", "Десять головоломок", "Розвʼязати 10 головоломок."}, solvedAtLeast(10)},
	{Badge{"solved_25", "Двадцять пʼять", "Розвʼязати 25 головоломок."}, solvedAtLeast(25)},
	{Badge{"solved_50", "Пʼятдесят", "Розвʼязати 50 головоломок."}, solvedAtLeast(50)},
	{Badge{"first_try_10", "З першої спроби", "Розвʼязати 10 головоломок без жодної помилки."},
		func(s stats) bool { return s.firstTry >= 10 }},
	{Badge{"streak_7", "Сім днів поспіль", "Розвʼязувати хоча б одну головоломку щодня сім днів поспіль."},
		func(s stats) bool { return s.streak >= streakDays }},
	{Badge{"three_star_10", "Усі трьохзіркові", "Розвʼязати 10 головоломок на три зірки."},
		func(s stats) bool { return s.threeStar >= 10 }},
}

// Badges — усі відзнаки по порядку.
func Badges() []Badge {
	badges := make([]Badge, len(badgeRules))
	for i, rule := range badgeRules {
		badges[i] = rule.Badge
	}

	return badges
}

var kyiv = mustLoadLocation("Europe/Kyiv")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}

func kyivDay(t time.Time) time.Time {
	local := t.In(kyiv)

	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, kyiv)
}

func statsOf(ctx context.Context, userID int64, now time.Time) (stats, error) {
	solves := func() *db.Query { return db.Table("puzzle_solves").WhereEq("user_id", userID) }

	var s stats
	var err error
	if s.solved, err = solves().Count(ctx); err != nil {
		return s, err
	}
	if s.firstTry, err = solves().WhereEq("attempts_count", 1).Count(ctx); err != nil {
		return s, err
	}
	if s.threeStar, err = solves().WhereEq("stars", MaxDifficulty).Count(ctx); err != nil {
		return s, err
	}

	// Розвʼязання останніх семи київських днів; дні рахуємо в Go, щоб не залежати від
	// того, як база зберігає часову зону.
	today := kyivDay(now)
	recent, err := solves().Where("solved_at", ">=", today.AddDate(0, 0, -(streakDays-1))).Pluck[time.Time](ctx, "solved_at")
	if err != nil {
		return s, err
	}
	days := map[time.Time]bool{}
	for _, solvedAt := range recent {
		days[kyivDay(solvedAt)] = true
	}
	for day := today; days[day]; day = day.AddDate(0, 0, -1) {
		s.streak++
	}

	return s, nil
}

// awardBadges видає відзнаки, які учень щойно заслужив, і повертає нові. Викликати
// під замком учня (lockSolver), у транзакції розвʼязання.
func awardBadges(ctx context.Context, userID int64, now time.Time) ([]Badge, error) {
	current, err := statsOf(ctx, userID, now)
	if err != nil {
		return nil, err
	}
	owned, err := db.Table("user_badges").WhereEq("user_id", userID).Pluck[string](ctx, "badge")
	if err != nil {
		return nil, err
	}
	has := map[string]bool{}
	for _, key := range owned {
		has[key] = true
	}

	awarded := []Badge{}
	for _, rule := range badgeRules {
		if has[rule.Key] || !rule.earned(current) {
			continue
		}
		if err := db.Table("user_badges").Insert(ctx, db.Values{
			"user_id": userID, "badge": rule.Key, "awarded_at": now,
		}); err != nil {
			return nil, err
		}
		awarded = append(awarded, rule.Badge)
	}

	return awarded, nil
}
