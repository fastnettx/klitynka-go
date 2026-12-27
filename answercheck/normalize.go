package answercheck

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"app/input"
	"app/models"
)

// Межі довжини відповіді — NormalizeAnswerValueService.
const (
	MaxShortLength = 500
	MaxTextLength  = 5000
)

// NormalizeAnswerValue — NormalizeAnswerValueService::run. Чернетку зберігаємо як
// є (навіть «неправильне» число — учень ще пише), але форму перевіряємо: рядок,
// індекс варіанта, список індексів. Порожнє значення — nil (SQL NULL).
//
// Спершу — те, що в PHP робили глобальні middleware TrimStrings і
// ConvertEmptyStringsToNull (і для JSON, рекурсивно): обрізати пробіли й
// перетворити порожній рядок на null.
func NormalizeAnswerValue(answerType models.AnswerType, spec, raw json.RawMessage) (json.RawMessage, error) {
	decoded, ok := decode(raw)
	if !ok {
		return nil, fail("The answer must be text.")
	}
	value := cleanInput(decoded)

	if value == nil || isEmptyArray(value) {
		return nil, nil
	}

	switch answerType {
	case models.AnswerNumber, models.AnswerExpression:
		return normalizeString(value, MaxShortLength)
	case models.AnswerText:
		return normalizeString(value, MaxTextLength)
	case models.AnswerChoice:
		index, err := optionIndex(value, optionsCount(spec))
		if err != nil {
			return nil, err
		}
		return encode(index), nil
	case models.AnswerMultiChoice:
		return optionIndexes(value, optionsCount(spec))
	case models.AnswerMatching:
		return matchingRows(value, listLength(spec, "rows"), optionsCount(spec))
	}

	return nil, fail("This problem is answered with photos.")
}

func fail(message string) error {
	return input.Invalid("value", message)
}

// cleanInput — TrimStrings (`\s` ASCII, BOM, zero-width space, LRM) і
// ConvertEmptyStringsToNull Laravel, рекурсивно в масиви.
func cleanInput(value any) any {
	switch v := value.(type) {
	case string:
		v = strings.TrimFunc(v, func(r rune) bool {
			switch r {
			case ' ', '\t', '\n', '\v', '\f', '\r', '\uFEFF', '\u200B', '\u200E':
				return true
			}
			return false
		})
		if v == "" {
			return nil
		}
		return v
	case []any:
		cleaned := make([]any, len(v))
		for i, item := range v {
			cleaned[i] = cleanInput(item)
		}
		return cleaned
	case map[string]any:
		cleaned := make(map[string]any, len(v))
		for key, item := range v {
			cleaned[key] = cleanInput(item)
		}
		return cleaned
	}

	return value
}

func normalizeString(value any, maxLength int) (json.RawMessage, error) {
	switch value.(type) {
	case string, json.Number:
	default:
		return nil, fail("The answer must be text.")
	}

	text := trimPHP(phpString(value))
	if utf8.RuneCountInString(text) > maxLength {
		return nil, fail("The answer is too long.")
	}
	if text == "" {
		return nil, nil
	}

	return encode(text), nil
}

// optionsCount — скільки варіантів у `answer_spec.options` (список).
func optionsCount(spec json.RawMessage) int {
	return listLength(spec, "options")
}

func listLength(spec json.RawMessage, key string) int {
	decoded, _ := decode(spec)
	fields, _ := decoded.(map[string]any)
	items, _ := fields[key].([]any)

	return len(items)
}

// matchingRows — індекс варіанта для кожного рядка; null — рядок ще без відповіді.
// Жодного вибору — порожня відповідь.
func matchingRows(value any, rows, options int) (json.RawMessage, error) {
	items, ok := value.([]any)
	if !ok || len(items) != rows {
		return nil, fail("Choose one of the options.")
	}

	chosen := false
	indexes := make([]*int64, rows)
	for i, item := range items {
		if item == nil {
			continue
		}
		index, err := optionIndex(item, options)
		if err != nil {
			return nil, err
		}
		indexes[i], chosen = &index, true
	}
	if !chosen {
		return nil, nil
	}

	return encode(indexes), nil
}

// optionIndex — лише PHP int (не `"0"`, не `1.0`), що є індексом варіанта.
func optionIndex(value any, options int) (int64, error) {
	index, ok := phpInt(value)
	if !ok || index < 0 || index >= int64(options) {
		return 0, fail("Choose one of the options.")
	}

	return index, nil
}

// optionIndexes — список індексів без повторів, за зростанням.
func optionIndexes(value any, options int) (json.RawMessage, error) {
	// array_is_list: обʼєкт JSON (крім порожнього, його відсіяли раніше) — не список.
	items, ok := value.([]any)
	if !ok {
		return nil, fail("Choose one of the options.")
	}

	indexes := make([]int64, 0, len(items))
	for _, item := range items {
		index, err := optionIndex(item, options)
		if err != nil {
			return nil, err
		}
		indexes = append(indexes, index)
	}
	slices.Sort(indexes)
	indexes = slices.Compact(indexes)

	return encode(indexes), nil
}
