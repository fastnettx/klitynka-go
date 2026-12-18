// Порт рядок у рядок tests/Unit/CheckAnswerTest.php (Laravel-версія «Клітинки»):
// усі випадки для чисел і виразів, межі довжини й глибини, порожня відповідь.
// Плюс перевірка порту PHP Mt19937 / Randomizer::getFloat(0, 1).
package answercheck_test

import (
	"math"
	"strings"
	"testing"

	"app/answercheck"
)

func TestNumber(t *testing.T) {
	cases := []struct {
		name      string
		correct   string
		given     string
		tolerance float64
		expected  answercheck.Result
	}{
		{"кома", "0.75", "0,75", 0, answercheck.Correct},
		{"крапка", "0.75", "0.75", 0, answercheck.Correct},
		{"дріб", "0.75", "3/4", 0, answercheck.Correct},
		{"дріб у відповіді, десяткове в учня", "3/4", "0,75", 0, answercheck.Correct},
		{"не той дріб", "3/4", "0,7", 0, answercheck.Incorrect},
		{"мінус і пробіли", "-3/4", " − 3 / 4 ", 0, answercheck.Correct},
		{"знак має значення", "-2", "2", 0, answercheck.Incorrect},
		{"ціле як десяткове", "5", "5,0", 0, answercheck.Correct},
		{"похибка — на межі", "3.14", "3.1", 0.04, answercheck.Correct},
		{"похибка — за межею", "3.14", "3.09", 0.04, answercheck.Incorrect},
		{"округлення float", "0.3", "0.30000000000000004", 0, answercheck.Correct},
		{"нескінченний дріб без похибки", "1/3", "0.333", 0, answercheck.Incorrect},
		{"текст замість числа", "5", "пʼять", 0, answercheck.Incorrect},
		{"ділення на нуль", "5", "1/0", 0, answercheck.Incorrect},
		{"рівність замість числа", "3", "x=3", 0, answercheck.Incorrect},
		{"мішане число", "1.5", "1 1/2", 0, answercheck.Correct},
		{"мішане число з мінусом", "-2.75", "− 2 3/4", 0, answercheck.Correct},
		{"мішане число — не склеєний дріб", "11/2", "1 1/2", 0, answercheck.Incorrect},
		{"мішане число в правильній відповіді", "2 3/4", "2,75", 0, answercheck.Correct},
		{"розряди через пробіл", "12500", "12 500", 0, answercheck.Correct},
		{"два числа через пробіл — не одне", "25", "2 5", 0, answercheck.Incorrect},
		{"розряди в чисельнику — не мішане число", "1", "1 000/4", 0, answercheck.Incorrect},
		{"неправильний дріб після цілого — не мішане", "2", "1 3/2", 0, answercheck.Incorrect},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := answercheck.Number(answercheck.NumberSpec{Value: c.correct, Tolerance: c.tolerance}, c.given)
			if got != c.expected {
				t.Errorf("Number(%q, %q, %v) = %s, want %s", c.correct, c.given, c.tolerance, got, c.expected)
			}
		})
	}
}

func TestExpression(t *testing.T) {
	cases := []struct {
		name     string
		correct  string
		given    string
		expected answercheck.Result
	}{
		{"дужки розкрито", `2x+2`, `2(x+1)`, answercheck.Correct},
		{`MathLive з \left`, `2x+2`, `2\left(x+1\right)`, answercheck.Correct},
		{"дріб і десяткове", `\frac{x+1}{2}`, `0,5x+0,5`, answercheck.Correct},
		{"різниця квадратів", `x^{2}-1`, `(x-1)\cdot(x+1)`, answercheck.Correct},
		{"інший вираз", `2x+2`, `2x+1`, answercheck.Incorrect},
		{"інша змінна", `2x`, `2y`, answercheck.Incorrect},
		{"корінь і модуль", `|x|`, `\sqrt{x^{2}}`, answercheck.Correct},
		{"тригонометрична тотожність", `1`, `\sin^{2}x+\cos^{2}x`, answercheck.Correct},
		{"логарифм за основою", `3`, `\log_{2}8`, answercheck.Correct},
		{"рівність — інший запис", `y=2x+1`, `2x-y+1=0`, answercheck.Correct},
		{"рівність — помножена", `x=2`, `2x=4`, answercheck.Correct},
		{"рівність — інша", `x=2`, `x=3`, answercheck.Incorrect},
		{"вираз проти рівності", `2x`, `x=2`, answercheck.NeedsReview},
		{"незнайома команда", `2x`, `2x^\circ`, answercheck.NeedsReview},
		{"незакрита дужка", `2x`, `2(x`, answercheck.NeedsReview},
		{"порожнє місце MathLive", `2x`, `\placeholder{}`, answercheck.NeedsReview},
		// Збігаються лише там, де визначені обидва, — автоматично не зараховуємо.
		{"загублений модуль під логарифмом", `\ln(x^{2})`, `2\ln x`, answercheck.NeedsReview},
		{"хитрість із коренем", `x`, `|x|+\sqrt{x}-\sqrt{x}`, answercheck.NeedsReview},
		{"усувна точка розриву — не завада", `x+1`, `\frac{x^{2}-1}{x-1}`, answercheck.Correct},
		{"аргумент функції без дужок", `\sin(2x)`, `\sin 2x`, answercheck.Correct},
		{"степінь функції й аргумент без дужок", `\cos^{2}(2x)`, `\cos^22x`, answercheck.Correct},
		{"добуток двох функцій", `\frac{1}{2}\sin(2x)`, `\sin x\cos x`, answercheck.Correct},
		{"e — це число", `\exponentialE^{x}`, `e^{x}`, answercheck.Correct},
		{"натуральний логарифм e", `1`, `\ln e`, answercheck.Correct},
		{"вузька область визначення", `\sqrt{x-3}`, `\sqrt{x-3}`, answercheck.Correct},
		{"дві змінні під коренями", `\sqrt{a}+\sqrt{b}`, `\sqrt{b}+\sqrt{a}`, answercheck.Correct},
		{"рівність, помножена на мале число", `x=2`, `10^{-8}x=2\cdot10^{-8}`, answercheck.Correct},
		{"рівність — наслідок, а не те саме", `x=2`, `x^{2}=4`, answercheck.Incorrect},
		{`дужки MathLive \lbrack і \lvert`, `2|x+1|`, `2\lvert x+1\rvert`, answercheck.Correct},
		{"непарні дужки", `x+1`, `(x+1]`, answercheck.NeedsReview},
		{"дві десяткові крапки", `1.2x`, `1.2.3x`, answercheck.NeedsReview},
		{`\cdots — не множення`, `2x`, `2\cdots x`, answercheck.NeedsReview},
		{"кубічний корінь з відʼємного", `-2`, `\sqrt[3]{-8}`, answercheck.Correct},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := answercheck.Expressions(c.correct, c.given); got != c.expected {
				t.Errorf("Expressions(%q, %q) = %s, want %s", c.correct, c.given, got, c.expected)
			}
		})
	}
}

func TestExpressionTextIsBounded(t *testing.T) {
	deep := strings.Repeat("(", 80) + "x" + strings.Repeat(")", 80)
	long := strings.Repeat("x+", 300) + "x"

	for name, given := range map[string]string{"deep": deep, "long": long} {
		if got := answercheck.Expressions("x", given); got != answercheck.NeedsReview {
			t.Errorf("%s: Expressions = %s, want %s", name, got, answercheck.NeedsReview)
		}
	}
}

// Частина test_empty_answer_is_zero_and_open_answers_go_to_the_teacher про
// число й вираз. PHP null для числа — тут порожній рядок.
func TestEmptyAnswerIsZero(t *testing.T) {
	if got := answercheck.Number(answercheck.NumberSpec{Value: "1"}, ""); got != answercheck.Incorrect {
		t.Errorf("Number(empty) = %s, want %s", got, answercheck.Incorrect)
	}
	if got := answercheck.Expressions("x", "  "); got != answercheck.Incorrect {
		t.Errorf("Expressions(blank) = %s, want %s", got, answercheck.Incorrect)
	}
}

// Еталон — CPython random (C-реалізація genrand_int32) зі станом після
// init_genrand(seed); 5489 — стандартне зерно MT19937 з відомим виходом.
func TestMt19937MatchesReference(t *testing.T) {
	m := answercheck.NewMt19937ForTest(5489)
	for i, want := range []uint32{3499211612, 581869302, 3890346734} {
		if got := m.Generate(); got != want {
			t.Fatalf("seed 5489 output %d = %d, want %d", i, got, want)
		}
	}

	m = answercheck.NewMt19937ForTest(20261206)
	raw := make([]uint32, 1250)
	for i := range raw {
		raw[i] = m.Generate()
	}
	for i, want := range map[int]uint32{0: 350740711, 1: 471976732, 2: 3094313253, 3: 2524837765, 1248: 607206331, 1249: 3026877564} {
		if raw[i] != want {
			t.Errorf("seed 20261206 output %d = %d, want %d", i, raw[i], want)
		}
	}

	m = answercheck.NewMt19937ForTest(20261206)
	for i, want := range []float64{0x1.e34e3eb181f18p-1, 0x1.043d23c8436d0p-4, 0x1.4baaefd292f90p-1, 0x1.9468a159e3a9cp-2} {
		got := m.Float01()
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Errorf("getFloat(0, 1) #%d = %x, want %x", i, got, want)
		}
	}
}
