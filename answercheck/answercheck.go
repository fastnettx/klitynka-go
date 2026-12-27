// Порт рядок у рядок PHP-сервісів App\Services\Submission\CheckAnswerService
// (лише перевірка числа й порожньої відповіді) і
// App\Services\Submission\CompareExpressionsService (повністю).
package answercheck

import (
	"math"
	"slices"
	"strings"

	"app/latex"
	"app/numbers"
)

// Result — PHP enum App\Enums\AnswerResult.
type Result string

const (
	Correct   Result = "correct"
	Incorrect Result = "incorrect"
	// Partial — відповідність, де вірна частина рядків.
	Partial     Result = "partial"
	NeedsReview Result = "needs_review"
)

// NumberSpec — answer_spec задачі типу number.
type NumberSpec struct {
	Value     string
	Tolerance float64
}

// Похибка округлення float: `0.1 + 0.2` має дорівнювати `0.3`.
const epsilon = 1e-9

// IsEmpty — CheckAnswerService::isEmpty для рядкової відповіді (PHP null
// відповідає порожньому рядку).
func IsEmpty(answer string) bool {
	return strings.Trim(answer, " \t\n\r\x00\x0B") == ""
}

// Number — CheckAnswerService::run для AnswerType::Number: порожня відповідь —
// Incorrect, інакше порівняння з `{value, tolerance}`.
func Number(spec NumberSpec, answer string) Result {
	if IsEmpty(answer) {
		return Incorrect
	}

	given, ok1 := numbers.Parse(answer)
	correct, ok2 := numbers.Parse(spec.Value)

	if !ok1 || !ok2 {
		return Incorrect
	}

	// float64(…) не дає компілятору злити множення з додаванням (FMA): PHP
	// округлює кожну операцію окремо.
	allowed := spec.Tolerance + float64(epsilon*phpMax(1.0, math.Abs(correct.Value)))

	return result(math.Abs(given.Value-correct.Value) <= allowed)
}

// Expressions — CheckAnswerService::run для AnswerType::Expression: порожня
// відповідь — Incorrect, інакше CompareExpressionsService::run.
func Expressions(expected, given string) Result {
	if IsEmpty(given) {
		return Incorrect
	}

	return CompareExpressions(expected, given)
}

func result(correct bool) Result {
	if correct {
		return Correct
	}

	return Incorrect
}

// Чи рівносильна відповідь учня правильній: обидва вирази обчислюються в тих
// самих випадкових точках. `2(x+1)` і `2x+2` збігаються всюди, `2x+1` — ні.
//
// Рівності (`y = 2x + 1`) порівнюються як «ліва мінус права» з точністю до
// множника, тож `2x = 4` і `x = 2` — одне й те саме.
//
// Не розібралось, порівнюються вираз і рівність, мало точок, де обидва
// визначені, або вирази визначені на різних множинах (`\ln(x^2)` і `2\ln x`
// збігаються лише при x > 0) — вирішує викладач (NeedsReview).
const (
	samples = 16
	// Скільки точок пробуємо, щоб набрати samples там, де обидва визначені (`\sqrt{x-3}`).
	maxAttempts     = 200
	minValidSamples = 6
	// Стільки точок, де визначений лише один вираз, — уже різні області визначення.
	domainMismatches = 2
	sampleRange      = 4.0
	// Однакові точки щоразу: та сама відповідь завжди отримує той самий результат.
	seed = 20261206
)

// CompareExpressions — CompareExpressionsService::run.
func CompareExpressions(expected, given string) Result {
	correct, ok1 := latex.Parse(expected)
	answer, ok2 := latex.Parse(given)

	if !ok1 || !ok2 || correct.IsEquation() != answer.IsEquation() {
		return NeedsReview
	}

	// Той самий запис — та сама відповідь, навіть якщо точок для перевірки мало.
	if latex.Equal(correct.Tree, answer.Tree) {
		return Correct
	}

	// array_values(array_unique([...$correct->variables, ...$answer->variables])).
	var variables []string
	for _, v := range append(slices.Clone(correct.Variables), answer.Variables...) {
		if !slices.Contains(variables, v) {
			variables = append(variables, v)
		}
	}
	pairs, mismatches := sample(correct, answer, variables)

	need := minValidSamples
	if len(variables) == 0 {
		need = 1
	}
	if len(pairs) < need {
		return NeedsReview
	}

	var equivalent bool
	if correct.IsEquation() {
		equivalent = proportional(pairs)
	} else {
		equivalent = equal(pairs)
	}

	if !equivalent {
		return Incorrect
	}

	// Збігаються лише там, де визначені обидва: можливо, учень загубив
	// модуль чи обмеження. Автоматично не зараховуємо.
	if mismatches >= domainMismatches {
		return NeedsReview
	}

	return Correct
}

// sample — пари значень у точках, де визначені обидва вирази, і скільки було
// точок, де визначений лише один.
func sample(correct, answer *latex.Expression, variables []string) ([][2]float64, int) {
	randomizer := newMt19937(seed)
	var pairs [][2]float64
	mismatches := 0
	attempts := maxAttempts
	if len(variables) == 0 {
		attempts = 1
	}

	for i := 0; i < attempts && len(pairs) < samples; i++ {
		values := map[string]float64{}

		for _, variable := range variables {
			values[variable] = (randomizer.float01()*2 - 1) * sampleRange
		}

		a := correct.Evaluate(values)
		b := answer.Evaluate(values)

		if isFinite(a) && isFinite(b) {
			pairs = append(pairs, [2]float64{a, b})
		} else if isFinite(a) != isFinite(b) {
			mismatches++
		}
	}

	return pairs, mismatches
}

func equal(pairs [][2]float64) bool {
	for _, p := range pairs {
		if !closeTo(p[0], p[1]) {
			return false
		}
	}

	return true
}

func proportional(pairs [][2]float64) bool {
	ratio, haveRatio := 0.0, false
	// «Нуль» — відносно масштабу самої рівності: `10^{-8}x = 2\cdot10^{-8}`
	// — це не тотожний нуль, а `x = 2`, помножене на мале число.
	scaleA, scaleB := math.Abs(pairs[0][0]), math.Abs(pairs[0][1])
	for _, p := range pairs[1:] {
		scaleA = phpMax(scaleA, math.Abs(p[0]))
		scaleB = phpMax(scaleB, math.Abs(p[1]))
	}

	for _, p := range pairs {
		a, b := p[0], p[1]
		aZero := math.Abs(a) <= 1e-9*scaleA
		bZero := math.Abs(b) <= 1e-9*scaleB

		if aZero || bZero {
			if aZero != bZero {
				return false
			}

			continue
		}

		current := a / b

		if !haveRatio {
			ratio, haveRatio = current, true
		} else if !closeTo(ratio, current) {
			return false
		}
	}

	return true
}

func closeTo(a, b float64) bool {
	return math.Abs(a-b) <= 1e-7*phpMax(1.0, phpMax(math.Abs(a), math.Abs(b)))
}

// phpMax — PHP max() для двох float: перший, якщо другий не більший.
func phpMax(a, b float64) float64 {
	if b > a {
		return b
	}

	return a
}

func isFinite(v float64) bool {
	return !math.IsInf(v, 0) && !math.IsNaN(v)
}
