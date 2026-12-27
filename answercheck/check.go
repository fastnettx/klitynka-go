package answercheck

import (
	"encoding/json"
	"slices"
	"strings"

	"go.laravel.com/numeric"

	"app/models"
)

// Check — CheckAnswerService::run повністю. Повний бал або нуль — частковий
// ставить викладач; виняток — відповідність, де бал дає кожен вірний рядок (Score). Порожня відповідь — нуль для будь-якого типу; розгорнуту
// відповідь чи фото перевіряє викладач.
//
// spec — answer_spec задачі, value — збережене значення відповіді (nil — немає).
func Check(answerType models.AnswerType, spec, value json.RawMessage, hasPhotos bool) Result {
	given, _ := decode(value)
	isEmpty := IsEmptyValue(given)

	switch answerType {
	case models.AnswerText:
		if isEmpty && !hasPhotos {
			return Incorrect
		}
		return NeedsReview
	case models.AnswerFile:
		if hasPhotos {
			return NeedsReview
		}
		return Incorrect
	}

	if isEmpty {
		return Incorrect
	}

	decoded, _ := decode(spec)
	fields, _ := decoded.(map[string]any)

	switch answerType {
	case models.AnswerNumber:
		return Number(NumberSpec{Value: phpString(fields["value"]), Tolerance: phpFloat(fields["tolerance"])}, phpString(given))
	case models.AnswerExpression:
		return CompareExpressions(phpString(fields["value"]), phpString(given))
	case models.AnswerChoice:
		return result(sameInt(given, fields["correct"]))
	case models.AnswerMultiChoice:
		return result(sameSet(given, fields["correct"]))
	case models.AnswerMatching:
		matched, rows := matchedRows(given, fields["correct"])
		if matched > 0 && matched < rows {
			return Partial
		}
		return result(rows > 0 && matched == rows)
	}

	return NeedsReview
}

// Score — результат перевірки й бал за нього з points можливих; nil — бал поставить
// людина. Відповідність ділить бал порівну між рядками: 3 бали за 3 рядки — по одному.
func Score(answerType models.AnswerType, spec, value json.RawMessage, hasPhotos bool, points int64) (Result, *numeric.Decimal) {
	result := Check(answerType, spec, value, hasPhotos)

	var score numeric.Decimal
	switch result {
	case Correct:
		score = numeric.FromInt(points)
	case Partial:
		given, _ := decode(value)
		decoded, _ := decode(spec)
		fields, _ := decoded.(map[string]any)
		matched, rows := matchedRows(given, fields["correct"])
		score = numeric.FromInt(points*int64(matched)).Div(numeric.FromInt(int64(rows)), 2)
	case Incorrect:
		score = numeric.FromInt(0)
	default:
		return result, nil
	}

	return result, &score
}

// matchedRows — скільки рядків відповідності вірні й скільки їх усього. Рядок без
// відповіді (null) — невірний.
func matchedRows(given, correct any) (matched, rows int) {
	answers, _ := given.([]any)
	expected, _ := correct.([]any)
	for i, want := range expected {
		if i < len(answers) && sameInt(answers[i], want) {
			matched++
		}
	}

	return matched, len(expected)
}

// IsEmptyValue — CheckAnswerService::isEmpty: null, порожній масив або рядок із
// самих пробілів.
func IsEmptyValue(value any) bool {
	if text, ok := value.(string); ok {
		return IsEmpty(text)
	}

	return value == nil || isEmptyArray(value)
}

// sameInt — `$value === $spec['correct']`: обидва мають бути PHP int.
func sameInt(given, correct any) bool {
	a, ok1 := phpInt(given)
	b, ok2 := phpInt(correct)

	return ok1 && ok2 && a == b
}

// sameSet — intval кожного, сортування, унікальні: той самий набір варіантів.
func sameSet(given, correct any) bool {
	a, ok1 := intSet(given)
	b, ok2 := intSet(correct)

	return ok1 && ok2 && slices.Equal(a, b)
}

func intSet(value any) ([]int64, bool) {
	var items []any
	switch v := value.(type) {
	case []any:
		items = v
	case map[string]any:
		// PHP-масив з обʼєкта: порядок не важливий, бо далі сортуємо.
		for _, item := range v {
			items = append(items, item)
		}
	default:
		return nil, false
	}

	set := make([]int64, 0, len(items))
	for _, item := range items {
		set = append(set, phpIntval(item))
	}
	slices.Sort(set)

	return slices.Compact(set), true
}

// trimPHP — PHP trim() без другого аргументу.
func trimPHP(text string) string {
	return strings.Trim(text, " \t\n\r\x00\x0B")
}
