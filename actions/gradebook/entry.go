// Package gradebook — журнал курсу, вивантаження в CSV, прогрес учня, шкала курсу й
// перерахунок оцінок після її зміни. Порт App\Services\Gradebook, App\Support\GradebookEntry,
// App\Support\GradeSummary і RecalculateCourseGradesJob PHP-версії.
package gradebook

import (
	"slices"
	"time"

	"go.laravel.com/numeric"

	"app/actions/submissions"
	"app/models"
)

// Стани клітинки, яких немає серед статусів здачі.
const (
	stateMissing = "missing"
	stateRework  = "returned"
)

// Entry — GradebookEntry: одне завдання одного учня в журналі — що з ним зараз і яка
// оцінка йде в журнал. Рахується зі спроб щоразу, як і «пропущено» в State.
//
//   - Оцінка — з останньої оціненої спроби (`graded` чи `returned` з відсотком): поки
//     учень виправляє повернену роботу, у журналі лишається попередня оцінка
//     (рішення замовника, розділ 7).
//   - Стан — з останньої спроби: `assigned`, `in_progress`, `submitted`, `returned`
//     (учень виправляє), `graded` або `missing`. Недороблене доопрацювання в закритому
//     завданні — `graded`: лишається попередня оцінка.
//   - Пропущено — не здав першу спробу, а здати вже не можна: дедлайн минув без пізньої
//     здачі або завдання закрите.
type Entry struct {
	Assignment *assignmentRow
	Latest     *models.Submission
	Graded     *models.Submission
	HandedIn   *models.Submission
	State      string
	IsLate     bool
	attempts   []*models.Submission
}

// newEntry — GradebookEntry::of. attempts — спроби учня на це завдання в будь-якому
// порядку, хоча б одна.
func newEntry(assignment *assignmentRow, attempts []*models.Submission, now time.Time) *Entry {
	attempts = slices.Clone(attempts)
	slices.SortStableFunc(attempts, func(a, b *models.Submission) int { return int(a.Attempt) - int(b.Attempt) })

	var graded, partial, handedIn *models.Submission
	for _, attempt := range attempts {
		attempt.Assignment = &assignment.Assignment
		// Спроба, повернена до того, як усі задачі отримали бали, оцінки не має — вона
		// не витісняє справжню оцінку попередньої спроби.
		if attempt.Status == models.SubmissionGraded || attempt.Status == models.SubmissionReturned {
			if attempt.Percent != nil {
				graded = attempt
			} else {
				partial = attempt
			}
		}
		// Остання здана спроба — та, що відкривається на екрані перевірки.
		if !isInWork(attempt) {
			handedIn = attempt
		}
	}
	// Без жодної повної оцінки клітинка показує хоча б набрані бали.
	if graded == nil {
		graded = partial
	}

	latest := attempts[len(attempts)-1]

	return &Entry{
		Assignment: assignment,
		Latest:     latest,
		Graded:     graded,
		HandedIn:   handedIn,
		State:      stateOf(&assignment.Assignment, latest, now),
		// Запізнитися можна лише з першою спробою: на повернену роботу дедлайн не діє.
		IsLate:   attempts[0].IsLate,
		attempts: attempts,
	}
}

func stateOf(assignment *models.Assignment, latest *models.Submission, now time.Time) string {
	if !isInWork(latest) {
		if latest.Status == models.SubmissionReturned {
			return stateRework
		}
		return string(latest.Status)
	}

	// Завдання закрили, поки учень виправляв: доопрацювати вже не можна, і в журналі
	// остаточною лишається оцінка попередньої спроби.
	if latest.Attempt > 1 {
		if assignment.Status == models.AssignmentClosed {
			return string(models.SubmissionGraded)
		}
		return stateRework
	}

	if assignment.Status == models.AssignmentClosed || submissions.StateOf(latest, now).IsMissed() {
		return stateMissing
	}

	return string(latest.Status)
}

func (e *Entry) isMissing() bool { return e.State == stateMissing }

// counts — чи йде в середню: оцінена спроба з відсотком. Робота, повернена до того, як
// усі задачі отримали бали, відсотка не має — і в середню не йде.
func (e *Entry) counts() bool { return e.Graded != nil && e.Graded.Percent != nil }

// firstHandedIn — перша спроба здана: для вчасності, дедлайн стосується лише її.
func (e *Entry) firstHandedIn() bool { return e.attempts[0].SubmittedAt != nil }

// isInWork — учень ще працює над спробою (як State у пакеті submissions).
func isInWork(submission *models.Submission) bool {
	return submission.Status == models.SubmissionAssigned || submission.Status == models.SubmissionInProgress
}

// Summary — GradeSummary: підсумок кількох оцінених завдань. Оцінка 1–12 від
// **сумарного** відсотка (Σ балів ÷ Σ максимумів), а не середнє оцінок
// (TUTORING_PLAN.md, розділ 3): завдання на 20 балів важить більше за завдання на 4.
type Summary struct {
	Score    float64 `json:"score"`
	MaxScore float64 `json:"max_score"`
	Percent  float64 `json:"percent"`
	Grade    int     `json:"grade_12"`
	Count    int     `json:"count"`
}

// summarize — GradeSummary::of; nil, коли оціненого немає.
func summarize(entries []*Entry, scale models.GradingScale) *Summary {
	score, maxScore := numeric.FromInt(0), numeric.FromInt(0)
	count := 0
	for _, entry := range entries {
		if !entry.counts() {
			continue
		}
		score = score.Add(decimalOrZero(entry.Graded.Score))
		maxScore = maxScore.Add(decimalOrZero(entry.Graded.MaxScore))
		count++
	}
	if count == 0 || maxScore.Sign() <= 0 {
		return nil
	}

	// round($score / $maxScore * 100, 2) — десятковими, як в оцінці здачі.
	percent := score.Mul(numeric.FromInt(100)).Div(maxScore, 2)

	return &Summary{
		Score:    score.Round(2).Float64(),
		MaxScore: maxScore.Round(2).Float64(),
		Percent:  percent.Float64(),
		Grade:    scale.GradeFor(percent.Float64()),
		Count:    count,
	}
}

func decimalOrZero(value *numeric.Decimal) numeric.Decimal {
	if value == nil {
		return numeric.FromInt(0)
	}

	return *value
}

// toFloat — десяткові колонки як JSON-числа (`6`, `66.67`), а не рядки "6.00".
func toFloat(value *numeric.Decimal) *float64 {
	if value == nil {
		return nil
	}
	f := value.Float64()

	return &f
}
