package problems

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/input"
	"app/models"
	"app/numbers"
)

// Межі answer_spec — як константи ValidateAnswerSpecService.
const (
	MinOptions          = 2
	MaxOptions          = 8
	MinRows             = 2
	MaxRows             = 5
	maxOptionLength     = 500
	maxExpressionLength = 500
	maxSampleLength     = 2000
	maxTolerance        = 1000000
)

// ValidateAnswerSpec перевіряє й нормалізує answer_spec для типу відповіді — порт
// ValidateAnswerSpecService. Повертає те, що лягає в базу: лише відомі ключі.
// Перша порушена умова — одна помилка під `answer_spec.*`, біля потрібного поля.
//
// spec — розібраний JSON (map[string]any або []any): числа в ньому — float64, тож
// індекс варіанта 1.0 приймається як 1 (у PHP — ні; запиту з таким значенням
// форма не надсилає).
func ValidateAnswerSpec(answerType models.AnswerType, spec any) (json.RawMessage, error) {
	fields, _ := spec.(map[string]any)

	var normalized any
	var err error
	switch answerType {
	case models.AnswerNumber:
		normalized, err = numberSpec(fields)
	case models.AnswerExpression:
		normalized, err = expressionSpec(fields)
	case models.AnswerChoice:
		normalized, err = choiceSpec(fields)
	case models.AnswerMultiChoice:
		normalized, err = multiChoiceSpec(fields)
	case models.AnswerMatching:
		normalized, err = matchingSpec(fields)
	case models.AnswerText:
		normalized, err = textSpec(fields)
	default:
		normalized = map[string]any{}
	}
	if err != nil {
		return nil, err
	}

	return json.Marshal(normalized)
}

func numberSpec(spec map[string]any) (any, error) {
	var parsed numbers.Parsed
	ok := false
	switch value := spec["value"].(type) {
	case string:
		parsed, ok = numbers.Parse(value)
	case float64:
		parsed, ok = numbers.Parse(numberText(value))
	}
	if !ok {
		return nil, input.Invalid("answer_spec.value", "Enter the answer as a number, a decimal or a fraction like 3/4.")
	}

	tolerance, ok := toleranceOf(spec["tolerance"])
	if !ok {
		return nil, input.Invalid("answer_spec.tolerance", "The allowed error must be zero or a positive number.")
	}

	return map[string]any{"value": parsed.Normalized, "tolerance": tolerance}, nil
}

// numberText: ціле JSON-число — як є; дробове — звичайними цифрами, а не 1e-07,
// якого ParsedNumber не знає (`sprintf('%.15F')` без кінцевих нулів).
func numberText(value float64) string {
	if value == math.Trunc(value) && math.Abs(value) < 1e15 {
		return strconv.FormatFloat(value, 'f', 0, 64)
	}

	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(value, 'f', 15, 64), "0"), ".")
}

// numeric — рядок, який PHP вважає числом (is_numeric) після trim.
var numeric = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

var integer = regexp.MustCompile(`^[+-]?\d+$`)

// toleranceOf: порожньо — 0; кома як десятковий знак; ціле лишається цілим (`$t + 0`).
func toleranceOf(raw any) (any, bool) {
	switch value := raw.(type) {
	case nil:
		return 0, true
	case float64:
		if value < 0 || value > maxTolerance {
			return nil, false
		}
		if value == math.Trunc(value) {
			return int64(value), true
		}
		return value, true
	case string:
		text := strings.ReplaceAll(strings.TrimSpace(value), ",", ".")
		if text == "" {
			return 0, true
		}
		if !numeric.MatchString(text) {
			return nil, false
		}
		number, err := strconv.ParseFloat(text, 64)
		if err != nil || number < 0 || number > maxTolerance {
			return nil, false
		}
		if integer.MatchString(text) {
			return int64(number), true
		}
		return number, true
	default:
		return nil, false
	}
}

func expressionSpec(spec map[string]any) (any, error) {
	value, _ := spec["value"].(string)
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, input.Invalid("answer_spec.value", "Enter the correct expression.")
	}
	if utf8.RuneCountInString(value) > maxExpressionLength {
		return nil, input.Invalid("answer_spec.value", "The expression is too long.")
	}

	return map[string]any{"value": value}, nil
}

func choiceSpec(spec map[string]any) (any, error) {
	options, err := optionsOf(spec)
	if err != nil {
		return nil, err
	}

	correct, ok := indexOf(spec["correct"], options)
	if !ok {
		return nil, input.Invalid("answer_spec.correct", "Mark the correct option.")
	}

	return map[string]any{"options": options, "correct": correct}, nil
}

func multiChoiceSpec(spec map[string]any) (any, error) {
	options, err := optionsOf(spec)
	if err != nil {
		return nil, err
	}

	marked, _ := spec["correct"].([]any)
	if len(marked) == 0 {
		return nil, input.Invalid("answer_spec.correct", "Mark at least one correct option.")
	}

	correct := make([]int, 0, len(marked))
	for _, raw := range marked {
		index, ok := indexOf(raw, options)
		if !ok {
			return nil, input.Invalid("answer_spec.correct", "Mark at least one correct option.")
		}
		correct = append(correct, index)
	}
	slices.Sort(correct)

	return map[string]any{"options": options, "correct": slices.Compact(correct)}, nil
}

// matchingSpec — рядки, варіанти й вірний варіант для кожного рядка (НМТ — 3 × 5).
func matchingSpec(spec map[string]any) (any, error) {
	raw, _ := spec["rows"].([]any)
	if len(raw) < MinRows || len(raw) > MaxRows {
		return nil, input.Invalid("answer_spec.rows", "Add from 2 to 5 rows.")
	}
	rows := make([]string, len(raw))
	for i, row := range raw {
		text, _ := row.(string)
		rows[i] = strings.TrimSpace(text)
		if rows[i] == "" {
			return nil, input.Invalid("answer_spec.rows", "Every row needs text.")
		}
		if utf8.RuneCountInString(rows[i]) > maxOptionLength {
			return nil, input.Invalid("answer_spec.rows", "A row is too long.")
		}
	}

	options, err := optionsOf(spec)
	if err != nil {
		return nil, err
	}

	marked, _ := spec["correct"].([]any)
	if len(marked) != len(rows) {
		return nil, input.Invalid("answer_spec.correct", "Mark the correct option for every row.")
	}
	correct := make([]int, len(rows))
	for i, value := range marked {
		index, ok := indexOf(value, options)
		if !ok {
			return nil, input.Invalid("answer_spec.correct", "Mark the correct option for every row.")
		}
		correct[i] = index
	}

	return map[string]any{"rows": rows, "options": options, "correct": correct}, nil
}

func textSpec(spec map[string]any) (any, error) {
	sample, isString := spec["sample"].(string)
	sample = strings.TrimSpace(sample)

	if isString && utf8.RuneCountInString(sample) > maxSampleLength {
		return nil, input.Invalid("answer_spec.sample", "The sample answer is too long.")
	}
	if sample == "" {
		return map[string]any{"sample": nil}, nil
	}

	return map[string]any{"sample": sample}, nil
}

// optionsOf — варіанти непорожні й різні: два однакові варіанти учень не розрізнить.
// Регістр важливий: у формулах $S$ і $s$ — різні варіанти.
func optionsOf(spec map[string]any) ([]string, error) {
	raw, isList := spec["options"].([]any)
	if !isList || len(raw) < MinOptions || len(raw) > MaxOptions {
		return nil, input.Invalid("answer_spec.options", "Add from 2 to 8 options.")
	}

	options := make([]string, len(raw))
	for i, option := range raw {
		text, _ := option.(string)
		options[i] = strings.TrimSpace(text)
	}

	for _, option := range options {
		if option == "" {
			return nil, input.Invalid("answer_spec.options", "Every option needs text.")
		}
		if utf8.RuneCountInString(option) > maxOptionLength {
			return nil, input.Invalid("answer_spec.options", "An option is too long.")
		}
	}

	seen := make(map[string]bool, len(options))
	for _, option := range options {
		if seen[option] {
			return nil, input.Invalid("answer_spec.options", "Options must be different.")
		}
		seen[option] = true
	}

	return options, nil
}

func indexOf(raw any, options []string) (int, bool) {
	value, isNumber := raw.(float64)
	if !isNumber || value != math.Trunc(value) || value < 0 || value >= float64(len(options)) {
		return 0, false
	}

	return int(value), true
}

// sameAnswer — чи та сама відповідь: тип і нормалізований answer_spec, порівняні як
// значення JSON (порядок ключів і запис чисел не важать).
func sameAnswer(problem *models.Problem, answerType models.AnswerType, spec json.RawMessage) bool {
	if problem.AnswerType != answerType {
		return false
	}

	var stored, next any
	if json.Unmarshal(problem.AnswerSpec.V, &stored) != nil || json.Unmarshal(spec, &next) != nil {
		return false
	}

	return equalJSON(stored, next)
}

func equalJSON(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for key, value := range x {
			other, exists := y[key]
			if !exists || !equalJSON(value, other) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !equalJSON(x[i], y[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

// PublicSpec — що з answer_spec можна показати тому, хто розвʼязує: варіанти й рядки
// відповідності, без правильних відповідей. nil — для цього типу їх немає.
func PublicSpec(answerType models.AnswerType, spec json.RawMessage) (options, rows *[]json.RawMessage) {
	if answerType != models.AnswerChoice && answerType != models.AnswerMultiChoice && answerType != models.AnswerMatching {
		return nil, nil
	}

	var fields struct {
		Options []json.RawMessage `json:"options"`
		Rows    []json.RawMessage `json:"rows"`
	}
	_ = json.Unmarshal(spec, &fields)
	if fields.Options == nil {
		fields.Options = []json.RawMessage{}
	}
	if answerType == models.AnswerMatching {
		if fields.Rows == nil {
			fields.Rows = []json.RawMessage{}
		}
		rows = &fields.Rows
	}

	return &fields.Options, rows
}
