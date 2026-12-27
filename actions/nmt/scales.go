package nmt

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// Межі шкали НМТ і року тесту.
const (
	MinResult = 100
	MaxResult = 200
	MinYear   = 2016
	MaxYear   = 2100
)

// scaleLine — «тестовий бал, розділювач, бал 100–200»: так виглядає рядок таблиці,
// скопійованої з документа чи електронної таблиці.
var scaleLine = regexp.MustCompile(`^(\d{1,3})[\s;:,=|→–—-]+(\d{3})$`)

// ParseScale — шкала зі вставленого списку. Рядки йдуть у будь-якому порядку, але бали
// мають бути без пропусків, а результат — не спадати. Балів, менших за перший у
// списку, для «склав» не досить.
func ParseScale(text string) ([]models.NmtScalePoint, error) {
	points := []models.NmtScalePoint{}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		match := scaleLine.FindStringSubmatch(line)
		if match == nil {
			return nil, input.Invalid("points", "Write one pair per line: the test score and the result from 100 to 200.")
		}
		score, _ := strconv.Atoi(match[1])
		result, _ := strconv.Atoi(match[2])
		points = append(points, models.NmtScalePoint{Score: score, Result: result})
	}

	return points, checkScale(points)
}

func checkScale(points []models.NmtScalePoint) error {
	if len(points) < 2 {
		return input.Invalid("points", "The scale needs at least two lines.")
	}
	slices.SortStableFunc(points, func(a, b models.NmtScalePoint) int { return cmp.Compare(a.Score, b.Score) })
	for i, point := range points {
		if point.Score < 1 || point.Result < MinResult || point.Result > MaxResult {
			return input.Invalid("points", "Write one pair per line: the test score and the result from 100 to 200.")
		}
		if i == 0 {
			continue
		}
		if point.Score != points[i-1].Score+1 {
			return input.Invalid("points", "Test scores must follow one another without gaps or repeats.")
		}
		if point.Result < points[i-1].Result {
			return input.Invalid("points", "A higher test score cannot give a lower result.")
		}
	}

	return nil
}

// MaxScore — найбільший тестовий бал шкали.
func MaxScore(points []models.NmtScalePoint) int {
	if len(points) == 0 {
		return 0
	}

	return points[len(points)-1].Score
}

// Scales — усі шкали, новіші роки першими.
func Scales(ctx context.Context) ([]models.NmtScale, error) {
	scales, err := model.Query[models.NmtScale]().OrderByDesc("year").Get(ctx)
	if scales == nil {
		scales = []models.NmtScale{}
	}

	return scales, err
}

func scaleOf(ctx context.Context, year int16) (*models.NmtScale, error) {
	scale, err := model.Query[models.NmtScale]().WhereEq("year", year).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &scale, nil
}

// lockYear — один замок на рік для шкали й публікації його тестів: інакше шкалу могли б
// замінити між перевіркою й публікацією.
func lockYear(ctx context.Context, year int16) error {
	_, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext('nmt_scale'), ?)`, int32(year))

	return err
}

// SaveScale записує шкалу року (нову або замість наявної). Шкала має підходити вже
// опублікованим повним тестам цього року.
func SaveScale(ctx context.Context, year int16, source *string, isDemo bool, points []models.NmtScalePoint) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockYear(ctx, year); err != nil {
			return err
		}
		totals, err := db.Select[int](ctx, `select sum(tp.points)::int from nmt_tests t
			join nmt_test_problems tp on tp.nmt_test_id = t.id
			where t.year = ? and t.kind = ? and t.is_published group by t.id`, year, models.NmtFull)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(totals, func(total int) bool { return total != MaxScore(points) }) {
			return input.Invalid("points", "This scale does not fit the published tests of this year: their maximum score is different.")
		}

		now := date.Now(ctx)
		_, err = db.Exec(ctx, `insert into nmt_scales (year, source, is_demo, points, created_at, updated_at) values (?, ?, ?, ?, ?, ?)
			on conflict (year) do update set source = excluded.source, is_demo = excluded.is_demo,
			points = excluded.points, updated_at = excluded.updated_at`,
			year, blankToNil(source), isDemo, db.JSON[[]models.NmtScalePoint]{V: points}, now, now)

		return err
	})
}

// DeleteScale — лише коли опублікованих повних тестів цього року немає.
func DeleteScale(ctx context.Context, scale *models.NmtScale) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockYear(ctx, scale.Year); err != nil {
			return err
		}
		used, err := db.Table("nmt_tests").WhereEq("year", scale.Year).WhereEq("kind", models.NmtFull).WhereEq("is_published", true).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return input.Invalid("scale", "Published tests use this scale. Unpublish them first.")
		}

		return model.Delete(ctx, scale)
	})
}

func blankToNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
