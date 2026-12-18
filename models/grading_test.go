package models_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
)

// Системна шкала з міграції (Стандартна 12-бальна).
var systemScale = models.GradingScale{Thresholds: db.JSON[[]models.GradeThreshold]{V: []models.GradeThreshold{
	{Grade: 12, Min: 96}, {Grade: 11, Min: 90}, {Grade: 10, Min: 84}, {Grade: 9, Min: 76},
	{Grade: 8, Min: 68}, {Grade: 7, Min: 60}, {Grade: 6, Min: 52}, {Grade: 5, Min: 44},
	{Grade: 4, Min: 36}, {Grade: 3, Min: 26}, {Grade: 2, Min: 16}, {Grade: 1, Min: 0},
}}}

// test_system_scale_grades_on_every_boundary. У PHP-тесті ключі масиву з дробовими
// відсотками тихо обрізались до цілих (95.5 і 95.49 → 95, 67.5 і 67.49 → 67), тож
// дробові межі там насправді не перевірялись. Тут — і задумані дробові, і цілі,
// які PHP-тест перевіряв фактично. `89.99 => 10` із PHP-таблиці суперечить самому
// gradeFor (89.99 округлюється до 90 → 11); PHP цього не помітив, бо ключ став 89.
func TestSystemScaleGradesOnEveryBoundary(t *testing.T) {
	cases := []struct {
		percent float64
		grade   int
	}{
		{100, 12}, {96, 12}, {95.5, 12}, {95.49, 11}, {90, 11}, {89.99, 11}, {84, 10}, {83.4, 9},
		{76, 9}, {75.4, 8}, {68, 8}, {67.5, 8}, {67.49, 7}, {60, 7}, {59, 6}, {52, 6}, {51, 5},
		{44, 5}, {43, 4}, {36, 4}, {35, 3}, {26, 3}, {25, 2}, {16, 2}, {15.49, 1}, {0, 1},
		{95, 11}, {89, 10}, {83, 9}, {75, 8}, {67, 7}, {15, 1},
		{66.67, 7}, {15.5, 2}, {77.78, 9},
	}
	for _, c := range cases {
		if got := systemScale.GradeFor(c.percent); got != c.grade {
			t.Errorf("GradeFor(%v) = %d, want %d", c.percent, got, c.grade)
		}
	}
}

func TestGradeForStrictAndEmptyScale(t *testing.T) {
	strict := models.GradingScale{Thresholds: db.JSON[[]models.GradeThreshold]{V: []models.GradeThreshold{
		{Grade: 12, Min: 100}, {Grade: 6, Min: 50}, {Grade: 1, Min: 0},
	}}}
	for percent, grade := range map[float64]int{77.78: 6, 99.5: 12, 99.49: 6, 49.5: 6, 49.49: 1} {
		if got := strict.GradeFor(percent); got != grade {
			t.Errorf("strict GradeFor(%v) = %d, want %d", percent, got, grade)
		}
	}
	if got := (models.GradingScale{}).GradeFor(100); got != 1 {
		t.Errorf("empty scale GradeFor(100) = %d, want 1", got)
	}
}
