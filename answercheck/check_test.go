package answercheck_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/web"

	"app/answercheck"
	"app/models"
)

func raw(s string) json.RawMessage {
	if s == "" {
		return nil
	}
	return json.RawMessage(s)
}

// test_choice_and_multi_choice.
func TestChoiceAndMultiChoice(t *testing.T) {
	choice := raw(`{"options":["1","2","3"],"correct":1}`)
	multi := raw(`{"options":["a","b","c"],"correct":[0,2]}`)

	cases := []struct {
		name     string
		kind     models.AnswerType
		spec     json.RawMessage
		value    string
		expected answercheck.Result
	}{
		{"правильний варіант", models.AnswerChoice, choice, `1`, answercheck.Correct},
		{"інший варіант", models.AnswerChoice, choice, `2`, answercheck.Incorrect},
		// `===` у PHP: рядок і дробове число — не той самий int.
		{"рядок замість індексу", models.AnswerChoice, choice, `"1"`, answercheck.Incorrect},
		{"дробове замість індексу", models.AnswerChoice, choice, `1.0`, answercheck.Incorrect},
		{"той самий набір в іншому порядку", models.AnswerMultiChoice, multi, `[2,0]`, answercheck.Correct},
		{"неповний набір", models.AnswerMultiChoice, multi, `[0]`, answercheck.Incorrect},
		{"зайвий варіант", models.AnswerMultiChoice, multi, `[0,1,2]`, answercheck.Incorrect},
		{"повтори не важать", models.AnswerMultiChoice, multi, `[0,2,2]`, answercheck.Correct},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := answercheck.Check(c.kind, c.spec, raw(c.value), false); got != c.expected {
				t.Errorf("Check(%s, %s) = %s, want %s", c.kind, c.value, got, c.expected)
			}
		})
	}
}

// test_empty_answer_is_zero_and_open_answers_go_to_the_teacher.
func TestEmptyAnswerAndOpenAnswers(t *testing.T) {
	cases := []struct {
		name      string
		kind      models.AnswerType
		spec      string
		value     string
		hasPhotos bool
		expected  answercheck.Result
	}{
		{"число без відповіді", models.AnswerNumber, `{"value":"1"}`, ``, false, answercheck.Incorrect},
		{"вираз із пробілів", models.AnswerExpression, `{"value":"x"}`, `"  "`, false, answercheck.Incorrect},
		{"порожній набір", models.AnswerMultiChoice, `{"options":["a","b"],"correct":[0]}`, `[]`, false, answercheck.Incorrect},
		{"текст без відповіді", models.AnswerText, `{}`, ``, false, answercheck.Incorrect},
		{"файл без фото", models.AnswerFile, `{}`, ``, false, answercheck.Incorrect},
		{"текст", models.AnswerText, `{}`, `"Бо кути при основі рівні."`, false, answercheck.NeedsReview},
		{"текст лише з фото", models.AnswerText, `{}`, ``, true, answercheck.NeedsReview},
		{"файл із фото", models.AnswerFile, `{}`, ``, true, answercheck.NeedsReview},
		{"число через Check", models.AnswerNumber, `{"value":"3/4","tolerance":0}`, `"0,75"`, false, answercheck.Correct},
		{"вираз через Check", models.AnswerExpression, `{"value":"2x+2"}`, `"2\\left(x+1\\right)"`, false, answercheck.Correct},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := answercheck.Check(c.kind, raw(c.spec), raw(c.value), c.hasPhotos); got != c.expected {
				t.Errorf("Check(%s, %q, photos=%v) = %s, want %s", c.kind, c.value, c.hasPhotos, got, c.expected)
			}
		})
	}
}

func TestNormalizeAnswerValue(t *testing.T) {
	choice := raw(`{"options":["½","⅓"],"correct":0}`)
	multi := raw(`{"options":["a","b","c"],"correct":[0,2]}`)
	number := raw(`{"value":"3/4","tolerance":0}`)
	matching := raw(`{"rows":["1","2","3"],"options":["a","b","c","d","e"],"correct":[2,1,0]}`)

	cases := []struct {
		name  string
		kind  models.AnswerType
		spec  json.RawMessage
		value string
		want  string // нормалізований JSON; "" — NULL
		err   string // текст помилки під value
	}{
		{"рядок обрізається", models.AnswerNumber, number, `" 0,75 "`, `"0,75"`, ""},
		{"null очищує", models.AnswerNumber, number, `null`, ``, ""},
		{"порожній рядок — null", models.AnswerExpression, number, `""`, ``, ""},
		{"пробіли — null", models.AnswerText, nil, `"   "`, ``, ""},
		{"порожній масив — null", models.AnswerNumber, number, `[]`, ``, ""},
		{"ціле число стає рядком", models.AnswerNumber, number, `5`, `"5"`, ""},
		{"дробове як у PHP (string)", models.AnswerNumber, number, `0.75`, `"0.75"`, ""},
		{"1.0 як у PHP (string)", models.AnswerNumber, number, `1.0`, `"1"`, ""},
		{"0.1+0.2 як у PHP (string)", models.AnswerNumber, number, `0.30000000000000004`, `"0.3"`, ""},
		{"мале число з експонентою", models.AnswerNumber, number, `0.00001`, `"1.0E-5"`, ""},
		{"масив замість тексту", models.AnswerNumber, number, `["1"]`, ``, "The answer must be text."},
		{"булеве замість тексту", models.AnswerText, nil, `true`, ``, "The answer must be text."},
		{"задовгий вираз", models.AnswerExpression, number, `"` + strings.Repeat("x", 501) + `"`, ``, "The answer is too long."},
		{"500 символів — можна", models.AnswerExpression, number, `"` + strings.Repeat("ї", 500) + `"`, `"` + strings.Repeat("ї", 500) + `"`, ""},
		{"задовгий текст", models.AnswerText, nil, `"` + strings.Repeat("x", 5001) + `"`, ``, "The answer is too long."},
		{"варіант", models.AnswerChoice, choice, `1`, `1`, ""},
		{"нульовий варіант", models.AnswerChoice, choice, `0`, `0`, ""},
		{"неіснуючий варіант", models.AnswerChoice, choice, `5`, ``, "Choose one of the options."},
		{"відʼємний варіант", models.AnswerChoice, choice, `-1`, ``, "Choose one of the options."},
		{"рядок замість варіанта", models.AnswerChoice, choice, `"0"`, ``, "Choose one of the options."},
		{"дробове замість варіанта", models.AnswerChoice, choice, `1.0`, ``, "Choose one of the options."},
		{"набір сортується без повторів", models.AnswerMultiChoice, multi, `[2,0,2]`, `[0,2]`, ""},
		{"набір з чужим варіантом", models.AnswerMultiChoice, multi, `[0,3]`, ``, "Choose one of the options."},
		{"не список", models.AnswerMultiChoice, multi, `1`, ``, "Choose one of the options."},
		{"обʼєкт замість списку", models.AnswerMultiChoice, multi, `{"a":1}`, ``, "Choose one of the options."},
		{"відповідність", models.AnswerMatching, matching, `[2,null,0]`, `[2,null,0]`, ""},
		{"відповідність без вибору — null", models.AnswerMatching, matching, `[null,null,null]`, ``, ""},
		{"відповідність: не всі рядки", models.AnswerMatching, matching, `[2,1]`, ``, "Choose one of the options."},
		{"відповідність: чужий варіант", models.AnswerMatching, matching, `[2,1,5]`, ``, "Choose one of the options."},
		{"відповідність: не список", models.AnswerMatching, matching, `1`, ``, "Choose one of the options."},
		{"файл відповідають фото", models.AnswerFile, nil, `"x"`, ``, "This problem is answered with photos."},
		{"файл: null можна", models.AnswerFile, nil, `null`, ``, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := answercheck.NormalizeAnswerValue(c.kind, c.spec, raw(c.value))
			if c.err != "" {
				var invalid *web.InputError
				if !errors.As(err, &invalid) || strings.Join(invalid.Fields.Messages("value"), "|") != c.err {
					t.Fatalf("err = %v, want %q under value", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if string(got) != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

// Відповідність: бал ділиться між рядками, решта типів — повний бал або нуль.
func TestScore(t *testing.T) {
	matching := raw(`{"rows":["1","2","3"],"options":["a","b","c","d","e"],"correct":[2,1,0]}`)
	choice := raw(`{"options":["a","b"],"correct":1}`)

	cases := []struct {
		name   string
		kind   models.AnswerType
		spec   json.RawMessage
		value  string
		points int64
		want   answercheck.Result
		score  string // "" — бал поставить людина
	}{
		{"усі рядки", models.AnswerMatching, matching, `[2,1,0]`, 3, answercheck.Correct, "3"},
		{"два рядки з трьох", models.AnswerMatching, matching, `[2,1,4]`, 3, answercheck.Partial, "2.00"},
		{"рядок без відповіді", models.AnswerMatching, matching, `[2,null,null]`, 3, answercheck.Partial, "1.00"},
		{"бал не ділиться націло", models.AnswerMatching, matching, `[2,null,null]`, 1, answercheck.Partial, "0.33"},
		{"жодного рядка", models.AnswerMatching, matching, `[0,0,1]`, 3, answercheck.Incorrect, "0"},
		{"порожньо", models.AnswerMatching, matching, ``, 3, answercheck.Incorrect, "0"},
		{"вибір", models.AnswerChoice, choice, `1`, 2, answercheck.Correct, "2"},
		{"хибний вибір", models.AnswerChoice, choice, `0`, 2, answercheck.Incorrect, "0"},
		{"текст", models.AnswerText, raw(`{}`), `"Доведення"`, 5, answercheck.NeedsReview, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, score := answercheck.Score(c.kind, c.spec, raw(c.value), false, c.points)
			got := ""
			if score != nil {
				got = score.String()
			}
			if result != c.want || got != c.score {
				t.Errorf("Score = %s %q, want %s %q", result, got, c.want, c.score)
			}
		})
	}
}
